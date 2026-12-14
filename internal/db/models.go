package db

import "time"

type Tenant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	GSTIN     string    `json:"gstin"`
	Region    string    `json:"region"`
	KMSKeyARN string    `json:"kms_key_arn"`
	CreatedAt time.Time `json:"created_at"`
}

type APIKey struct {
	ID           string     `json:"id"`
	TenantID     string     `json:"tenant_id"`
	Name         string     `json:"name"`
	KeyPrefix    string     `json:"key_prefix"`
	KeyHash      string     `json:"-"`
	Scopes       []string   `json:"scopes"`
	RateLimitRPM int        `json:"rate_limit_rpm"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type ProxyPolicy struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	Version          int       `json:"version"`
	Name             string    `json:"name"`
	RoutePattern     string    `json:"route_pattern"`
	Mode             string    `json:"mode"`      // essential | strict
	Action           string    `json:"action"`    // tokenize | redact | block | shadow_audit
	FailMode         string    `json:"fail_mode"` // closed | open
	Entities         []string  `json:"entities"`
	AllowlistRegexes []string  `json:"allowlist_regexes"`
	Active           bool      `json:"active"`
	CreatedAt        time.Time `json:"created_at"`
}

type NoticeTranslation struct {
	LanguageName string `json:"language_name"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	WithdrawText string `json:"withdraw_text"`
}

type ConsentNotice struct {
	ID             string                       `json:"id"`
	TenantID       string                       `json:"tenant_id"`
	PurposeCode    string                       `json:"purpose_code"`
	Version        int                          `json:"version"`
	Title          string                       `json:"title"`
	ItemizedFields []string                     `json:"itemized_fields"`
	Translations   map[string]NoticeTranslation `json:"translations"`
	Active         bool                         `json:"active"`
	CreatedAt      time.Time                    `json:"created_at"`
}

type ConsentLedgerEntry struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	SeqNo            int64     `json:"seq_no"`
	PrincipalID      string    `json:"principal_id"`
	Action           string    `json:"action"` // GRANT | WITHDRAW
	PurposeCode      string    `json:"purpose_code"`
	NoticeVersion    int       `json:"notice_version"`
	LanguageCode     string    `json:"language_code"`
	ItemizedFields   []string  `json:"itemized_fields"`
	Channel          string    `json:"channel"`
	ABDMArtefactID   string    `json:"abdm_artefact_id"`
	GuardianVerified bool      `json:"guardian_verified"`
	NomineeRef       string    `json:"nominee_ref"`
	ClientIPMasked   string    `json:"client_ip_masked"`
	PrevHash         string    `json:"prev_hash"`
	RecordHash       string    `json:"record_hash"`
	CreatedAt        time.Time `json:"created_at"`
}

type ProcessingAuditLog struct {
	ID                string         `json:"id"`
	TenantID          string         `json:"tenant_id"`
	RequestID         string         `json:"request_id"`
	PrincipalID       string         `json:"principal_id"`
	Route             string         `json:"route"`
	Provider          string         `json:"provider"`
	Model             string         `json:"model"`
	PolicyVersion     int            `json:"policy_version"`
	ActionTaken       string         `json:"action_taken"`
	PIICounts         map[string]int `json:"pii_counts"`
	ProxyLatencyMs    float64        `json:"proxy_latency_ms"`
	NERLatencyMs      float64        `json:"ner_latency_ms"`
	UpstreamLatencyMs float64        `json:"upstream_latency_ms"`
	SanitizedPreview  string         `json:"sanitized_preview"`
	LegalHold         bool           `json:"legal_hold"`
	RetainUntil       time.Time      `json:"retain_until"`
	WarningSentAt     *time.Time     `json:"warning_sent_at,omitempty"`
	PurgedAt          *time.Time     `json:"purged_at,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
}

type DSARRequest struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	PrincipalID string     `json:"principal_id"`
	RequestType string     `json:"request_type"` // ACCESS | CORRECTION | ERASURE | GRIEVANCE | NOMINATION
	PurposeCode string     `json:"purpose_code"`
	Details     string     `json:"details"`
	Status      string     `json:"status"` // OPEN | IN_PROGRESS | WEBHOOKS_DISPATCHED | LEGAL_HOLD | RESOLVED
	LegalHold   bool       `json:"legal_hold"`
	SLADueAt    time.Time  `json:"sla_due_at"`
	CreatedAt   time.Time  `json:"created_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

type DownstreamProcessor struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	Name           string     `json:"name"`
	Category       string     `json:"category"`
	WebhookURL     string     `json:"webhook_url"`
	DPASigned      bool       `json:"dpa_signed"`
	Active         bool       `json:"active"`
	LastPingStatus string     `json:"last_ping_status"`
	LastPingAt     *time.Time `json:"last_ping_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type BreachIncident struct {
	ID                      string     `json:"id"`
	TenantID                string     `json:"tenant_id"`
	Title                   string     `json:"title"`
	Severity                string     `json:"severity"` // LOW | MEDIUM | HIGH | CRITICAL
	DetectedAt              time.Time  `json:"detected_at"`
	CertInRBIDueAt          time.Time  `json:"cert_in_rbi_due_at"`
	DPDPBoardDueAt          time.Time  `json:"dpdp_board_due_at"`
	AffectedPrincipalsCount int        `json:"affected_principals_count"`
	ExposedPIITypes         []string   `json:"exposed_pii_types"`
	Status                  string     `json:"status"` // INVESTIGATING | CONTAINED | CERT_IN_FILED | BOARD_FILED | CLOSED
	CertInSubmittedAt       *time.Time `json:"cert_in_submitted_at,omitempty"`
	DPDPSubmittedAt         *time.Time `json:"dpdp_submitted_at,omitempty"`
	MitigationNotes         string     `json:"mitigation_notes"`
	CreatedAt               time.Time  `json:"created_at"`
}

type DashboardStats struct {
	TotalProxiedRequests int64   `json:"total_proxied_requests"`
	TotalPIIEntitiesMasked int64 `json:"total_pii_entities_masked"`
	AvgProxyLatencyMs    float64 `json:"avg_proxy_latency_ms"`
	ActiveConsents       int64   `json:"active_consents"`
	OpenDSARCount        int64   `json:"open_dsar_count"`
	OpenBreachCount      int64   `json:"open_breach_count"`
	LedgerChainValid     bool    `json:"ledger_chain_valid"`
	LedgerEntriesCount   int64   `json:"ledger_entries_count"`
	DaysUntilEnforcement int     `json:"days_until_enforcement"`
}
