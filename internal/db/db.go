package db

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "modernc.org/sqlite"
)

//go:embed migrations/001_init.sql
var pgInitSQL string

// Store provides unified compliance & ledger persistence across PostgreSQL 16 and embedded SQLite.
type Store struct {
	isPG       bool
	pg         *pgxpool.Pool
	sqlite     *sql.DB
	hmacSecret []byte
	ledgerMu   sync.Mutex
}

// Open initializes either PostgreSQL 16 (production) or embedded SQLite (local dev/tests).
func Open(ctx context.Context, devEmbedded bool, databaseURL, sqlitePath, hmacSecret, defaultTenantID string) (*Store, error) {
	s := &Store{
		isPG:       !devEmbedded,
		hmacSecret: []byte(hmacSecret),
	}
	if devEmbedded {
		dsn := sqlitePath
		if dsn == "" {
			dsn = ":memory:"
		}
		sq, err := sql.Open("sqlite", dsn+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
		if err != nil {
			return nil, fmt.Errorf("open sqlite: %w", err)
		}
		sq.SetMaxOpenConns(1)
		s.sqlite = sq
		if err := s.initSQLiteSchema(ctx); err != nil {
			return nil, err
		}
	} else {
		pool, err := pgxpool.New(ctx, databaseURL)
		if err != nil {
			return nil, fmt.Errorf("connect postgres: %w", err)
		}
		s.pg = pool
		if _, err := pool.Exec(ctx, pgInitSQL); err != nil {
			return nil, fmt.Errorf("migrate postgres: %w", err)
		}
	}

	if err := s.seedDefaults(ctx, defaultTenantID); err != nil {
		return nil, fmt.Errorf("seed defaults: %w", err)
	}
	return s, nil
}

func (s *Store) Close() {
	if s.pg != nil {
		s.pg.Close()
	}
	if s.sqlite != nil {
		_ = s.sqlite.Close()
	}
}

func (s *Store) initSQLiteSchema(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS tenants (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, gstin TEXT NOT NULL DEFAULT '',
			region TEXT NOT NULL DEFAULT 'ap-south-1', kms_key_arn TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS api_keys (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, name TEXT NOT NULL,
			key_prefix TEXT NOT NULL, key_hash TEXT NOT NULL UNIQUE,
			scopes TEXT NOT NULL, rate_limit_rpm INTEGER NOT NULL DEFAULT 600,
			revoked_at TEXT, created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS proxy_policies (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, version INTEGER NOT NULL,
			name TEXT NOT NULL, route_pattern TEXT NOT NULL, mode TEXT NOT NULL,
			action TEXT NOT NULL, fail_mode TEXT NOT NULL, entities TEXT NOT NULL,
			allowlist_regexes TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS consent_notices (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, purpose_code TEXT NOT NULL,
			version INTEGER NOT NULL, title TEXT NOT NULL, itemized_fields TEXT NOT NULL,
			translations TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL, UNIQUE(tenant_id, purpose_code, version)
		);`,
		`CREATE TABLE IF NOT EXISTS consent_ledger (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, seq_no INTEGER NOT NULL,
			principal_id TEXT NOT NULL, action TEXT NOT NULL, purpose_code TEXT NOT NULL,
			notice_version INTEGER NOT NULL, language_code TEXT NOT NULL,
			itemized_fields TEXT NOT NULL, channel TEXT NOT NULL,
			abdm_artefact_id TEXT NOT NULL, guardian_verified INTEGER NOT NULL,
			nominee_ref TEXT NOT NULL, client_ip_masked TEXT NOT NULL,
			prev_hash TEXT NOT NULL, record_hash TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL, UNIQUE(tenant_id, seq_no)
		);`,
		`CREATE TABLE IF NOT EXISTS processing_audit_logs (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, request_id TEXT NOT NULL,
			principal_id TEXT NOT NULL, route TEXT NOT NULL, provider TEXT NOT NULL,
			model TEXT NOT NULL, policy_version INTEGER NOT NULL, action_taken TEXT NOT NULL,
			pii_counts TEXT NOT NULL, proxy_latency_ms REAL NOT NULL,
			ner_latency_ms REAL NOT NULL, upstream_latency_ms REAL NOT NULL,
			sanitized_preview TEXT NOT NULL, legal_hold INTEGER NOT NULL DEFAULT 0,
			retain_until TEXT NOT NULL, warning_sent_at TEXT, purged_at TEXT,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS dsar_requests (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, principal_id TEXT NOT NULL,
			request_type TEXT NOT NULL, purpose_code TEXT NOT NULL, details TEXT NOT NULL,
			status TEXT NOT NULL, legal_hold INTEGER NOT NULL DEFAULT 0,
			sla_due_at TEXT NOT NULL, created_at TEXT NOT NULL, resolved_at TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS downstream_processors (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, name TEXT NOT NULL,
			category TEXT NOT NULL, webhook_url TEXT NOT NULL, dpa_signed INTEGER NOT NULL,
			active INTEGER NOT NULL, last_ping_status TEXT NOT NULL,
			last_ping_at TEXT, created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS breach_incidents (
			id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, title TEXT NOT NULL,
			severity TEXT NOT NULL, detected_at TEXT NOT NULL,
			cert_in_rbi_due_at TEXT NOT NULL, dpdp_board_due_at TEXT NOT NULL,
			affected_principals_count INTEGER NOT NULL, exposed_pii_types TEXT NOT NULL,
			status TEXT NOT NULL, cert_in_submitted_at TEXT, dpdp_submitted_at TEXT,
			mitigation_notes TEXT NOT NULL, created_at TEXT NOT NULL
		);`,
	}
	for _, st := range stmts {
		if _, err := s.sqlite.ExecContext(ctx, st); err != nil {
			return fmt.Errorf("sqlite init: %w", err)
		}
	}
	return nil
}

func (s *Store) ComputeRecordHash(tenantID string, seqNo int64, principalID, action, purposeCode string, noticeVersion int, lang, prevHash string, createdAt time.Time) string {
	// Use UnixMicro (not UnixNano) because PostgreSQL TIMESTAMPTZ stores microsecond precision.
	mac := hmac.New(sha256.New, s.hmacSecret)
	payload := fmt.Sprintf("%s|%d|%s|%s|%s|%d|%s|%s|%d",
		tenantID, seqNo, principalID, action, purposeCode, noticeVersion, lang, prevHash, createdAt.UTC().Truncate(time.Microsecond).UnixMicro())
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Store) AppendConsent(ctx context.Context, entry ConsentLedgerEntry) (ConsentLedgerEntry, error) {
	if entry.Action != "GRANT" && entry.Action != "WITHDRAW" {
		return ConsentLedgerEntry{}, errors.New("invalid consent action")
	}
	if entry.ID == "" {
		entry.ID = uuid.NewString()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC().Truncate(time.Microsecond)
	} else {
		entry.CreatedAt = entry.CreatedAt.UTC().Truncate(time.Microsecond)
	}
	if entry.LanguageCode == "" {
		entry.LanguageCode = "en"
	}
	if entry.Channel == "" {
		entry.Channel = "web"
	}
	fieldsJSON, _ := json.Marshal(entry.ItemizedFields)

	if s.isPG {
		tx, err := s.pg.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return ConsentLedgerEntry{}, err
		}
		defer func() { _ = tx.Rollback(ctx) }()

		if _, err := tx.Exec(ctx, "SELECT set_config('app.current_tenant_id', $1, true)", entry.TenantID); err != nil {
			return ConsentLedgerEntry{}, err
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", entry.TenantID); err != nil {
			return ConsentLedgerEntry{}, err
		}

		var seq int64
		var prevHash string
		err = tx.QueryRow(ctx, `SELECT seq_no, record_hash FROM consent_ledger WHERE tenant_id = $1 ORDER BY seq_no DESC LIMIT 1`, entry.TenantID).Scan(&seq, &prevHash)
		if errors.Is(err, pgx.ErrNoRows) {
			seq = 0
			prevHash = "GENESIS_000000000000000000000000000000000000000000000000000000000000"
		} else if err != nil {
			return ConsentLedgerEntry{}, err
		}
		entry.SeqNo = seq + 1
		entry.PrevHash = prevHash
		entry.RecordHash = s.ComputeRecordHash(entry.TenantID, entry.SeqNo, entry.PrincipalID, entry.Action, entry.PurposeCode, entry.NoticeVersion, entry.LanguageCode, entry.PrevHash, entry.CreatedAt)

		_, err = tx.Exec(ctx, `INSERT INTO consent_ledger
			(id, tenant_id, seq_no, principal_id, action, purpose_code, notice_version, language_code, itemized_fields, channel, abdm_artefact_id, guardian_verified, nominee_ref, client_ip_masked, prev_hash, record_hash, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
			entry.ID, entry.TenantID, entry.SeqNo, entry.PrincipalID, entry.Action, entry.PurposeCode,
			entry.NoticeVersion, entry.LanguageCode, fieldsJSON, entry.Channel, entry.ABDMArtefactID,
			entry.GuardianVerified, entry.NomineeRef, entry.ClientIPMasked, entry.PrevHash, entry.RecordHash, entry.CreatedAt)
		if err != nil {
			return ConsentLedgerEntry{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return ConsentLedgerEntry{}, err
		}
		return entry, nil
	}

	s.ledgerMu.Lock()
	defer s.ledgerMu.Unlock()

	tx, err := s.sqlite.BeginTx(ctx, nil)
	if err != nil {
		return ConsentLedgerEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var seq int64
	var prevHash string
	err = tx.QueryRowContext(ctx, `SELECT seq_no, record_hash FROM consent_ledger WHERE tenant_id = ? ORDER BY seq_no DESC LIMIT 1`, entry.TenantID).Scan(&seq, &prevHash)
	if errors.Is(err, sql.ErrNoRows) {
		seq = 0
		prevHash = "GENESIS_000000000000000000000000000000000000000000000000000000000000"
	} else if err != nil {
		return ConsentLedgerEntry{}, err
	}
	entry.SeqNo = seq + 1
	entry.PrevHash = prevHash
	entry.RecordHash = s.ComputeRecordHash(entry.TenantID, entry.SeqNo, entry.PrincipalID, entry.Action, entry.PurposeCode, entry.NoticeVersion, entry.LanguageCode, entry.PrevHash, entry.CreatedAt)

	gv := 0
	if entry.GuardianVerified {
		gv = 1
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO consent_ledger
		(id, tenant_id, seq_no, principal_id, action, purpose_code, notice_version, language_code, itemized_fields, channel, abdm_artefact_id, guardian_verified, nominee_ref, client_ip_masked, prev_hash, record_hash, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		entry.ID, entry.TenantID, entry.SeqNo, entry.PrincipalID, entry.Action, entry.PurposeCode,
		entry.NoticeVersion, entry.LanguageCode, string(fieldsJSON), entry.Channel, entry.ABDMArtefactID,
		gv, entry.NomineeRef, entry.ClientIPMasked, entry.PrevHash, entry.RecordHash, entry.CreatedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return ConsentLedgerEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return ConsentLedgerEntry{}, err
	}
	return entry, nil
}

// VerifyLedgerChain checks every consent_ledger row for a tenant in seq_no order.
func (s *Store) VerifyLedgerChain(ctx context.Context, tenantID string) (bool, int64, string, error) {
	entries, err := s.ListConsentLedger(ctx, tenantID, 100000)
	if err != nil {
		return false, 0, "", err
	}
	// entries returned newest-first; reverse to check seq 1..N
	n := len(entries)
	expectedPrev := "GENESIS_000000000000000000000000000000000000000000000000000000000000"
	for i := n - 1; i >= 0; i-- {
		e := entries[i]
		if e.PrevHash != expectedPrev {
			return false, int64(n), fmt.Sprintf("prev_hash mismatch at seq %d", e.SeqNo), nil
		}
		expected := s.ComputeRecordHash(e.TenantID, e.SeqNo, e.PrincipalID, e.Action, e.PurposeCode, e.NoticeVersion, e.LanguageCode, e.PrevHash, e.CreatedAt)
		if e.RecordHash != expected {
			return false, int64(n), fmt.Sprintf("record_hash tampered at seq %d", e.SeqNo), nil
		}
		expectedPrev = e.RecordHash
	}
	return true, int64(n), "HMAC-SHA256 chain intact", nil
}

// TamperConsentRowForTest directly mutates a row in SQLite/Postgres for Phase 7 tamper verification.
func (s *Store) TamperConsentRowForTest(ctx context.Context, tenantID string, seqNo int64, newPurpose string) error {
	if s.isPG {
		_, err := s.pg.Exec(ctx, `UPDATE consent_ledger SET purpose_code = $1 WHERE tenant_id = $2 AND seq_no = $3`, newPurpose, tenantID, seqNo)
		return err
	}
	_, err := s.sqlite.ExecContext(ctx, `UPDATE consent_ledger SET purpose_code = ? WHERE tenant_id = ? AND seq_no = ?`, newPurpose, tenantID, seqNo)
	return err
}

func (s *Store) ListConsentLedger(ctx context.Context, tenantID string, limit int) ([]ConsentLedgerEntry, error) {
	if limit <= 0 {
		limit = 200
	}
	var out []ConsentLedgerEntry
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id, tenant_id, seq_no, principal_id, action, purpose_code, notice_version, language_code, itemized_fields, channel, abdm_artefact_id, guardian_verified, nominee_ref, client_ip_masked, prev_hash, record_hash, created_at FROM consent_ledger WHERE tenant_id = $1 ORDER BY seq_no DESC LIMIT $2`, tenantID, limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var e ConsentLedgerEntry
			var rawFields []byte
			if err := rows.Scan(&e.ID, &e.TenantID, &e.SeqNo, &e.PrincipalID, &e.Action, &e.PurposeCode, &e.NoticeVersion, &e.LanguageCode, &rawFields, &e.Channel, &e.ABDMArtefactID, &e.GuardianVerified, &e.NomineeRef, &e.ClientIPMasked, &e.PrevHash, &e.RecordHash, &e.CreatedAt); err != nil {
				return nil, err
			}
			_ = json.Unmarshal(rawFields, &e.ItemizedFields)
			out = append(out, e)
		}
		return out, nil
	}

	rows, err := s.sqlite.QueryContext(ctx, `SELECT id, tenant_id, seq_no, principal_id, action, purpose_code, notice_version, language_code, itemized_fields, channel, abdm_artefact_id, guardian_verified, nominee_ref, client_ip_masked, prev_hash, record_hash, created_at FROM consent_ledger WHERE tenant_id = ? ORDER BY seq_no DESC LIMIT ?`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e ConsentLedgerEntry
		var rawFields, ts string
		var gv int
		if err := rows.Scan(&e.ID, &e.TenantID, &e.SeqNo, &e.PrincipalID, &e.Action, &e.PurposeCode, &e.NoticeVersion, &e.LanguageCode, &rawFields, &e.Channel, &e.ABDMArtefactID, &gv, &e.NomineeRef, &e.ClientIPMasked, &e.PrevHash, &e.RecordHash, &ts); err != nil {
			return nil, err
		}
		e.GuardianVerified = gv == 1
		e.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
		_ = json.Unmarshal([]byte(rawFields), &e.ItemizedFields)
		out = append(out, e)
	}
	return out, nil
}
