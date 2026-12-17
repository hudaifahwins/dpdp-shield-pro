package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (s *Store) seedDefaults(ctx context.Context, tenantID string) error {
	now := time.Now().UTC()
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO tenants (id, name, gstin, region, kms_key_arn, created_at)
			VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO NOTHING`,
			tenantID, "FinHealth Diagnostics & Lending Pvt Ltd", "27AABCF1234M1Z5", "ap-south-1", "arn:aws:kms:ap-south-1:123456789012:key/rakshak-cmk", now)
		if err != nil {
			return err
		}
	} else {
		_, err := s.sqlite.ExecContext(ctx, `INSERT OR IGNORE INTO tenants (id, name, gstin, region, kms_key_arn, created_at)
			VALUES (?,?,?,?,?,?)`,
			tenantID, "FinHealth Diagnostics & Lending Pvt Ltd", "27AABCF1234M1Z5", "ap-south-1", "arn:aws:kms:ap-south-1:123456789012:key/rakshak-cmk", now.Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
	}

	policies, err := s.ListPolicies(ctx, tenantID)
	if err == nil && len(policies) == 0 {
		_ = s.UpsertPolicy(ctx, ProxyPolicy{
			ID:           uuid.NewString(),
			TenantID:     tenantID,
			Version:      1,
			Name:         "BFSI Lending Underwriting (Essential)",
			RoutePattern: "/v1/chat/completions",
			Mode:         "essential",
			Action:       "tokenize",
			FailMode:     "closed",
			Entities:     []string{"IN_AADHAAR", "IN_VID", "IN_PAN", "IN_GSTIN", "IN_IFSC", "IN_UPI", "IN_MOBILE", "CREDIT_CARD", "SECRET"},
			Active:       true,
			CreatedAt:    now,
		})
		_ = s.UpsertPolicy(ctx, ProxyPolicy{
			ID:           uuid.NewString(),
			TenantID:     tenantID,
			Version:      1,
			Name:         "Clinical & Diagnostic LLM (Strict)",
			RoutePattern: "/v1/messages",
			Mode:         "strict",
			Action:       "tokenize",
			FailMode:     "closed",
			Entities:     []string{"IN_AADHAAR", "IN_ABHA", "IN_MOBILE", "PERSON", "EMAIL", "SECRET"},
			Active:       true,
			CreatedAt:    now,
		})
	}

	notices, err := s.ListNotices(ctx, tenantID)
	if err == nil && len(notices) == 0 {
		_ = s.CreateNotice(ctx, ConsentNotice{
			ID:             uuid.NewString(),
			TenantID:       tenantID,
			PurposeCode:    "DIAGNOSTIC_LAB_REPORT",
			Version:        1,
			Title:          "Diagnostic Lab Report & AI Summary Consent",
			ItemizedFields: []string{"ABHA Health ID", "Patient Name", "Mobile Number", "Lab Test Values"},
			Translations:   defaultDiagnosticTranslations(),
			Active:         true,
			CreatedAt:      now,
		})
		_ = s.CreateNotice(ctx, ConsentNotice{
			ID:             uuid.NewString(),
			TenantID:       tenantID,
			PurposeCode:    "NBFC_CREDIT_ASSESSMENT",
			Version:        1,
			Title:          "NBFC Credit Underwriting & AI Risk Scoring Consent",
			ItemizedFields: []string{"PAN", "Masked Aadhaar (Last 4)", "Mobile Number", "Bank IFSC / UPI"},
			Translations:   defaultNBFCTranslations(),
			Active:         true,
			CreatedAt:      now,
		})
	}

	ledger, err := s.ListConsentLedger(ctx, tenantID, 5)
	if err == nil && len(ledger) == 0 {
		_, _ = s.AppendConsent(ctx, ConsentLedgerEntry{
			TenantID: tenantID, PrincipalID: "PAT-001", Action: "GRANT",
			PurposeCode: "DIAGNOSTIC_LAB_REPORT", NoticeVersion: 1, LanguageCode: "en",
			ItemizedFields: []string{"ABHA Health ID", "Lab Test Values"}, Channel: "widget",
			ABDMArtefactID: "abdm-fhir-8821", ClientIPMasked: "103.21.44.x", CreatedAt: now.Add(-2 * time.Hour),
		})
		_, _ = s.AppendConsent(ctx, ConsentLedgerEntry{
			TenantID: tenantID, PrincipalID: "BOR-409", Action: "GRANT",
			PurposeCode: "NBFC_CREDIT_ASSESSMENT", NoticeVersion: 1, LanguageCode: "hi",
			ItemizedFields: []string{"PAN", "Mobile Number"}, Channel: "los-web",
			ClientIPMasked: "49.36.112.x", CreatedAt: now.Add(-90 * time.Minute),
		})
		_, _ = s.AppendConsent(ctx, ConsentLedgerEntry{
			TenantID: tenantID, PrincipalID: "PAT-002", Action: "WITHDRAW",
			PurposeCode: "DIAGNOSTIC_LAB_REPORT", NoticeVersion: 1, LanguageCode: "ta",
			ItemizedFields: []string{"Lab Test Values"}, Channel: "privacy-portal",
			ClientIPMasked: "122.164.80.x", CreatedAt: now.Add(-30 * time.Minute),
		})
	}

	logs, err := s.ListAuditLogs(ctx, tenantID, 5)
	if err == nil && len(logs) == 0 {
		seedLogs := []ProcessingAuditLog{
			{
				ID: uuid.NewString(), TenantID: tenantID, RequestID: "req_nbfc_01", PrincipalID: "BOR-409",
				Route: "/v1/chat/completions", Provider: "openai", Model: "gpt-4o-mini", PolicyVersion: 1,
				ActionTaken: "tokenize", PIICounts: map[string]int{"IN_PAN": 1, "IN_AADHAAR": 1, "IN_MOBILE": 1},
				ProxyLatencyMs: 1.42, NERLatencyMs: 0, UpstreamLatencyMs: 312.5,
				SanitizedPreview: "Evaluate loan eligibility for PAN [IN_PAN:tok_8f31a2] and Aadhaar [IN_AADHAAR:tok_c419b0].",
				RetainUntil:      now.Add(365 * 24 * time.Hour), CreatedAt: now.Add(-55 * time.Minute),
			},
			{
				ID: uuid.NewString(), TenantID: tenantID, RequestID: "req_abdm_02", PrincipalID: "PAT-001",
				Route: "/v1/messages", Provider: "anthropic", Model: "claude-3-5-sonnet", PolicyVersion: 1,
				ActionTaken: "tokenize", PIICounts: map[string]int{"IN_ABHA": 1, "IN_MOBILE": 1, "PERSON": 1},
				ProxyLatencyMs: 1.85, NERLatencyMs: 18.4, UpstreamLatencyMs: 420.1,
				SanitizedPreview: "Summarize CBC report for ABHA [IN_ABHA:tok_91e2d4], contact [IN_MOBILE:tok_55a7c1].",
				LegalHold: true, RetainUntil: now.Add(365 * 24 * time.Hour), CreatedAt: now.Add(-42 * time.Minute),
			},
			{
				ID: uuid.NewString(), TenantID: tenantID, RequestID: "req_kyc_03", PrincipalID: "BOR-512",
				Route: "/v1/chat/completions", Provider: "openai", Model: "gpt-4o", PolicyVersion: 1,
				ActionTaken: "tokenize", PIICounts: map[string]int{"IN_GSTIN": 1, "IN_IFSC": 1, "IN_UPI": 1},
				ProxyLatencyMs: 1.18, NERLatencyMs: 0, UpstreamLatencyMs: 285.0,
				SanitizedPreview: "Verify SME GSTIN [IN_GSTIN:tok_3a91c4] and settlement IFSC [IN_IFSC:tok_7b12e8].",
				RetainUntil:      now.Add(365 * 24 * time.Hour), CreatedAt: now.Add(-31 * time.Minute),
			},
			{
				ID: uuid.NewString(), TenantID: tenantID, RequestID: "req_lab_04", PrincipalID: "PAT-088",
				Route: "/v1beta/models/gemini", Provider: "gemini", Model: "gemini-2.5-flash", PolicyVersion: 1,
				ActionTaken: "tokenize", PIICounts: map[string]int{"IN_ABHA": 1, "IN_AADHAAR": 1},
				ProxyLatencyMs: 1.64, NERLatencyMs: 14.2, UpstreamLatencyMs: 245.8,
				SanitizedPreview: "Extract HbA1c trend for [IN_ABHA:tok_4d88f1] linked to masked [IN_AADHAAR:tok_9c01a3].",
				RetainUntil:      now.Add(365 * 24 * time.Hour), CreatedAt: now.Add(-19 * time.Minute),
			},
			{
				ID: uuid.NewString(), TenantID: tenantID, RequestID: "req_sec_05", PrincipalID: "ENG-014",
				Route: "/v1/chat/completions", Provider: "openai", Model: "gpt-4o-mini", PolicyVersion: 1,
				ActionTaken: "redact", PIICounts: map[string]int{"SECRET": 2, "IN_PAN": 1},
				ProxyLatencyMs: 0.94, NERLatencyMs: 0, UpstreamLatencyMs: 198.4,
				SanitizedPreview: "Debug LOS webhook [REDACTED_SECRET] for borrower [REDACTED_IN_PAN].",
				RetainUntil:      now.Add(365 * 24 * time.Hour), CreatedAt: now.Add(-11 * time.Minute),
			},
			{
				ID: uuid.NewString(), TenantID: tenantID, RequestID: "req_nbfc_06", PrincipalID: "BOR-601",
				Route: "/v1/messages", Provider: "anthropic", Model: "claude-3-5-sonnet", PolicyVersion: 1,
				ActionTaken: "tokenize", PIICounts: map[string]int{"IN_AADHAAR": 1, "IN_PAN": 1, "CREDIT_CARD": 1},
				ProxyLatencyMs: 1.52, NERLatencyMs: 12.1, UpstreamLatencyMs: 390.0,
				SanitizedPreview: "Underwrite bureau pull for [IN_PAN:tok_2e71b9] and card [CREDIT_CARD:tok_6f09d2].",
				RetainUntil:      now.Add(365 * 24 * time.Hour), CreatedAt: now.Add(-4 * time.Minute),
			},
		}
		for _, sl := range seedLogs {
			_ = s.InsertAuditLog(ctx, sl)
		}
	}

	procs, err := s.ListProcessors(ctx, tenantID)
	if err == nil && len(procs) == 0 {
		_ = s.UpsertProcessor(ctx, DownstreamProcessor{
			ID: uuid.NewString(), TenantID: tenantID, Name: "LeadSquared LOS CRM",
			Category: "CRM / Underwriting", WebhookURL: "https://crm.internal.example/webhooks/dpdp",
			DPASigned: true, Active: true, LastPingStatus: "200 OK", LastPingAt: &now, CreatedAt: now,
		})
		_ = s.UpsertProcessor(ctx, DownstreamProcessor{
			ID: uuid.NewString(), TenantID: tenantID, Name: "Interakt WhatsApp BSP",
			Category: "Messaging", WebhookURL: "https://wa.internal.example/hooks/erasure",
			DPASigned: true, Active: true, LastPingStatus: "200 OK", LastPingAt: &now, CreatedAt: now,
		})
	}

	dsars, err := s.ListDSARRequests(ctx, tenantID)
	if err == nil && len(dsars) == 0 {
		_ = s.CreateDSARRequest(ctx, DSARRequest{
			ID: uuid.NewString(), TenantID: tenantID, PrincipalID: "PAT-002", RequestType: "ERASURE",
			PurposeCode: "DIAGNOSTIC_LAB_REPORT", Details: "Erase non-clinical marketing & analytics profile.",
			Status: "OPEN", SLADueAt: now.Add(88 * 24 * time.Hour), CreatedAt: now.Add(-2 * 24 * time.Hour),
		})
		_ = s.CreateDSARRequest(ctx, DSARRequest{
			ID: uuid.NewString(), TenantID: tenantID, PrincipalID: "BOR-409", RequestType: "ACCESS",
			PurposeCode: "NBFC_CREDIT_ASSESSMENT", Details: "Section 11 summary of KYC & underwriting AI calls.",
			Status: "LEGAL_HOLD", LegalHold: true, SLADueAt: now.Add(89 * 24 * time.Hour), CreatedAt: now.Add(-24 * time.Hour),
		})
	}

	incs, err := s.ListBreachIncidents(ctx, tenantID)
	if err == nil && len(incs) == 0 {
		_ = s.CreateBreachIncident(ctx, BreachIncident{
			ID: uuid.NewString(), TenantID: tenantID, Title: "Staging Diagnostic S3 Bucket ACL Drill",
			Severity: "MEDIUM", DetectedAt: now.Add(-2 * time.Hour),
			CertInRBIDueAt: now.Add(4 * time.Hour), DPDPBoardDueAt: now.Add(70 * time.Hour),
			AffectedPrincipalsCount: 14, ExposedPIITypes: []string{"IN_ABHA", "IN_MOBILE"},
			Status: "CONTAINED", MitigationNotes: "Bucket policy locked; KMS rotation verified; readiness drill active.",
			CreatedAt: now.Add(-2 * time.Hour),
		})
	}
	return nil
}

func defaultDiagnosticTranslations() map[string]NoticeTranslation {
	return map[string]NoticeTranslation{
		"en": {LanguageName: "English", Title: "Diagnostic Lab Report & AI Summary", Body: "We process your ABHA ID, lab values, and mobile number solely to generate your diagnostic report and clinician summary.", WithdrawText: "Withdraw Consent"},
		"hi": {LanguageName: "हिन्दी (Hindi)", Title: "डायग्नोस्टिक लैब रिपोर्ट और AI सारांश", Body: "हम आपकी लैब रिपोर्ट और डॉक्टर सारांश तैयार करने के लिए केवल आपकी ABHA आईडी, जांच मान और मोबाइल नंबर का उपयोग करते हैं।", WithdrawText: "सहमति वापस लें"},
		"ta": {LanguageName: "தமிழ் (Tamil)", Title: "ஆய்வக அறிக்கை மற்றும் AI சுருக்கம்", Body: "உங்கள் ஆய்வக அறிக்கையை உருவாக்க மட்டுமே உங்கள் ABHA ஐடி மற்றும் பரிசோதனை விவரங்கள் பயன்படுத்தப்படும்.", WithdrawText: "ஒப்புதலை திரும்பப் பெறுக"},
		"kn": {LanguageName: "ಕನ್ನಡ (Kannada)", Title: "ಲ್ಯಾಬ್ ವರದಿ ಮತ್ತು AI ಸಾರಾಂಶ", Body: "ನಿಮ್ಮ ರೋಗನಿರ್ಣಯ ವರದಿಯನ್ನು ತಯಾರಿಸಲು ಮಾತ್ರ ನಿಮ್ಮ ABHA ಐಡಿ ಮತ್ತು ಪರೀಕ್ಷಾ ವಿವರಗಳನ್ನು ಬಳಸಲಾಗುತ್ತದೆ.", WithdrawText: "ಸಮ್ಮತಿ ಹಿಂಪಡೆಯಿರಿ"},
		"te": {LanguageName: "తెలుగు (Telugu)", Title: "ల్యాబ్ రిపోర్ట్ మరియు AI సారాంశం", Body: "మీ డయాగ్నొస్టిక్ రిపోర్ట్ రూపొందించడానికి మాత్రమే మీ ABHA ID మరియు పరీక్ష వివరాలు ఉపయోగించబడతాయి.", WithdrawText: "సమ్మతిని ఉపసంహరించుకోండి"},
		"mr": {LanguageName: "मराठी (Marathi)", Title: "निदान लॅब अहवाल आणि AI सारांश", Body: "तुमचा निदान अहवाल तयार करण्यासाठीच तुमचा ABHA आयडी आणि चाचणी माहिती वापरली जाते.", WithdrawText: "संमती मागे घ्या"},
		"bn": {LanguageName: "বাংলা (Bengali)", Title: "ল্যাব রিপোর্ট ও AI সারাংশ", Body: "আপনার ডায়াগনস্টিক রিপোর্ট তৈরির জন্য শুধুমাত্র আপনার ABHA আইডি এবং পরীক্ষার তথ্য ব্যবহার করা হয়।", WithdrawText: "সম্মতি প্রত্যাহার করুন"},
		"gu": {LanguageName: "ગુજરાતી (Gujarati)", Title: "લેબ રિપોર્ટ અને AI સારાંશ", Body: "તમારો ડાયગ્નોસ્ટિક રિપોર્ટ તૈયાર કરવા માટે જ તમારું ABHA ID અને ટેસ્ટ વિગતો વપરાય છે.", WithdrawText: "સંમતિ પાછી ખેંચો"},
	}
}

func defaultNBFCTranslations() map[string]NoticeTranslation {
	return map[string]NoticeTranslation{
		"en": {LanguageName: "English", Title: "NBFC Credit Underwriting & AI Risk Scoring", Body: "Separate from statutory KYC, we process your PAN, masked Aadhaar, and bank IFSC for AI-assisted credit eligibility.", WithdrawText: "Withdraw Consent"},
		"hi": {LanguageName: "हिन्दी (Hindi)", Title: "NBFC क्रेडिट मूल्यांकन और AI जोखिम स्कोरिंग", Body: "वैधानिक KYC से अलग, हम ऋण पात्रता के लिए आपके PAN, मास्क्ड आधार और IFSC का उपयोग करते हैं।", WithdrawText: "सहमति वापस लें"},
		"ta": {LanguageName: "தமிழ் (Tamil)", Title: "NBFC கடன் மதிப்பீடு", Body: "சட்டபூர்வ KYC-க்கு அப்பாற்பட்டு கடன் தகுதி மதிப்பீட்டிற்கு உங்கள் PAN பயன்படுத்தப்படுகிறது.", WithdrawText: "ஒப்புதலை திரும்பப் பெறுக"},
		"kn": {LanguageName: "ಕನ್ನಡ (Kannada)", Title: "NBFC ಸಾಲದ ಮೌಲ್ಯಮಾಪನ", Body: "ಕಾನೂನುಬದ್ಧ KYC ಹೊರತುಪಡಿಸಿ ಸಾಲದ ಅರ್ಹತೆಗಾಗಿ ನಿಮ್ಮ PAN ಬಳಸಲಾಗುತ್ತದೆ.", WithdrawText: "ಸಮ್ಮತಿ ಹಿಂಪಡೆಯಿರಿ"},
		"te": {LanguageName: "తెలుగు (Telugu)", Title: "NBFC క్రెడిట్ అంచనా", Body: "చట్టబద్ధమైన KYC కాకుండా రుణ అర్హత కోసం మీ PAN ఉపయోగించబడుతుంది.", WithdrawText: "సమ్మతిని ఉపసంహరించుకోండి"},
		"mr": {LanguageName: "मराठी (Marathi)", Title: "NBFC कर्ज मूल्यांकन", Body: "वैधानिक KYC व्यतिरिक्त कर्ज पात्रतेसाठी तुमचा PAN वापरला जातो.", WithdrawText: "संमती मागे घ्या"},
		"bn": {LanguageName: "বাংলা (Bengali)", Title: "NBFC ক্রেডিট মূল্যায়ন", Body: "আইনি KYC ছাড়াও ঋণের যোগ্যতার জন্য আপনার PAN ব্যবহার করা হয়।", WithdrawText: "সম্মতি প্রত্যাহার করুন"},
		"gu": {LanguageName: "ગુજરાતી (Gujarati)", Title: "NBFC ક્રેડિટ મૂલ્યાંકન", Body: "કાયદેસર KYC ઉપરાંત લોન પાત્રતા માટે તમારો PAN વપરાય છે.", WithdrawText: "સંમતિ પાછી ખેંચો"},
	}
}

func roleFromScopes(scopes []string) string {
	for _, sc := range scopes {
		if len(sc) > 5 && sc[:5] == "role:" {
			return sc[5:]
		}
	}
	return "engineer"
}

func (s *Store) Ping(ctx context.Context) error {
	if s.isPG {
		return s.pg.Ping(ctx)
	}
	return s.sqlite.PingContext(ctx)
}

func (s *Store) LookupAPIKey(keyHash string) (string, string, int, bool) {
	var tenantID string
	var rpm int
	if s.isPG {
		var sb []byte
		err := s.pg.QueryRow(context.Background(), `SELECT tenant_id, scopes, rate_limit_rpm FROM api_keys WHERE key_hash=$1 AND revoked_at IS NULL`, keyHash).Scan(&tenantID, &sb, &rpm)
		if err != nil {
			return "", "", 0, false
		}
		var scopes []string
		_ = json.Unmarshal(sb, &scopes)
		return tenantID, roleFromScopes(scopes), rpm, true
	}
	var sb string
	err := s.sqlite.QueryRow(`SELECT tenant_id, scopes, rate_limit_rpm FROM api_keys WHERE key_hash=? AND revoked_at IS NULL`, keyHash).Scan(&tenantID, &sb, &rpm)
	if err != nil {
		return "", "", 0, false
	}
	var scopes []string
	_ = json.Unmarshal([]byte(sb), &scopes)
	return tenantID, roleFromScopes(scopes), rpm, true
}

func (s *Store) CreateAPIKey(ctx context.Context, tenantID, name, rawKey string, rpm int) (APIKey, error) {
	return s.CreateScopedAPIKey(ctx, tenantID, name, rawKey, "engineer", rpm)
}

func (s *Store) CreateScopedAPIKey(ctx context.Context, tenantID, name, rawKey, role string, rpm int) (APIKey, error) {
	if role == "" {
		role = "engineer"
	}
	if rpm <= 0 {
		rpm = 600
	}
	sum := sha256.Sum256([]byte(rawKey))
	kh := hex.EncodeToString(sum[:])
	prefix := rawKey
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	k := APIKey{
		ID: uuid.NewString(), TenantID: tenantID, Name: name, KeyPrefix: prefix,
		KeyHash: kh, Scopes: []string{"role:" + role, "proxy:write", "compliance:read"}, RateLimitRPM: rpm, CreatedAt: time.Now().UTC(),
	}
	sc, _ := json.Marshal(k.Scopes)
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO api_keys (id,tenant_id,name,key_prefix,key_hash,scopes,rate_limit_rpm,created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			k.ID, k.TenantID, k.Name, k.KeyPrefix, k.KeyHash, sc, k.RateLimitRPM, k.CreatedAt)
		return k, err
	}
	_, err := s.sqlite.ExecContext(ctx, `INSERT INTO api_keys (id,tenant_id,name,key_prefix,key_hash,scopes,rate_limit_rpm,created_at) VALUES (?,?,?,?,?,?,?,?)`,
		k.ID, k.TenantID, k.Name, k.KeyPrefix, k.KeyHash, string(sc), k.RateLimitRPM, k.CreatedAt.Format(time.RFC3339Nano))
	return k, err
}

func (s *Store) ListAPIKeys(ctx context.Context, tenantID string) ([]APIKey, error) {
	out := make([]APIKey, 0)
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id,tenant_id,name,key_prefix,scopes,rate_limit_rpm,revoked_at,created_at FROM api_keys WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var k APIKey
			var sb []byte
			if err := rows.Scan(&k.ID, &k.TenantID, &k.Name, &k.KeyPrefix, &sb, &k.RateLimitRPM, &k.RevokedAt, &k.CreatedAt); err != nil {
				return nil, err
			}
			_ = json.Unmarshal(sb, &k.Scopes)
			out = append(out, k)
		}
		return out, nil
	}
	rows, err := s.sqlite.QueryContext(ctx, `SELECT id,tenant_id,name,key_prefix,scopes,rate_limit_rpm,revoked_at,created_at FROM api_keys WHERE tenant_id=? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k APIKey
		var sb, ts string
		var rev sql.NullString
		if err := rows.Scan(&k.ID, &k.TenantID, &k.Name, &k.KeyPrefix, &sb, &k.RateLimitRPM, &rev, &ts); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(sb), &k.Scopes)
		k.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
		if rev.Valid && rev.String != "" {
			if t, err := time.Parse(time.RFC3339Nano, rev.String); err == nil {
				k.RevokedAt = &t
			}
		}
		out = append(out, k)
	}
	return out, nil
}

func (s *Store) RevokeAPIKey(ctx context.Context, tenantID, id string) error {
	now := time.Now().UTC()
	if s.isPG {
		_, err := s.pg.Exec(ctx, `UPDATE api_keys SET revoked_at=$1 WHERE tenant_id=$2 AND id=$3`, now, tenantID, id)
		return err
	}
	_, err := s.sqlite.ExecContext(ctx, `UPDATE api_keys SET revoked_at=? WHERE tenant_id=? AND id=?`, now.Format(time.RFC3339Nano), tenantID, id)
	return err
}

func (s *Store) DeleteProcessor(ctx context.Context, tenantID, id string) error {
	if s.isPG {
		_, err := s.pg.Exec(ctx, `DELETE FROM downstream_processors WHERE tenant_id=$1 AND id=$2`, tenantID, id)
		return err
	}
	_, err := s.sqlite.ExecContext(ctx, `DELETE FROM downstream_processors WHERE tenant_id=? AND id=?`, tenantID, id)
	return err
}

func (s *Store) ListPolicies(ctx context.Context, tenantID string) ([]ProxyPolicy, error) {
	var out []ProxyPolicy
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id,tenant_id,version,name,route_pattern,mode,action,fail_mode,entities,allowlist_regexes,active,created_at FROM proxy_policies WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var p ProxyPolicy
			var eb, ab []byte
			if err := rows.Scan(&p.ID, &p.TenantID, &p.Version, &p.Name, &p.RoutePattern, &p.Mode, &p.Action, &p.FailMode, &eb, &ab, &p.Active, &p.CreatedAt); err != nil {
				return nil, err
			}
			_ = json.Unmarshal(eb, &p.Entities)
			_ = json.Unmarshal(ab, &p.AllowlistRegexes)
			out = append(out, p)
		}
		return out, nil
	}
	rows, err := s.sqlite.QueryContext(ctx, `SELECT id,tenant_id,version,name,route_pattern,mode,action,fail_mode,entities,allowlist_regexes,active,created_at FROM proxy_policies WHERE tenant_id=? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p ProxyPolicy
		var eb, ab, ts string
		var act int
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Version, &p.Name, &p.RoutePattern, &p.Mode, &p.Action, &p.FailMode, &eb, &ab, &act, &ts); err != nil {
			return nil, err
		}
		p.Active = act == 1
		p.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
		_ = json.Unmarshal([]byte(eb), &p.Entities)
		_ = json.Unmarshal([]byte(ab), &p.AllowlistRegexes)
		out = append(out, p)
	}
	return out, nil
}

func (s *Store) UpsertPolicy(ctx context.Context, p ProxyPolicy) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	if p.Version <= 0 {
		p.Version = 1
	}
	eb, _ := json.Marshal(p.Entities)
	ab, _ := json.Marshal(p.AllowlistRegexes)
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO proxy_policies (id,tenant_id,version,name,route_pattern,mode,action,fail_mode,entities,allowlist_regexes,active,created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			ON CONFLICT (id) DO UPDATE SET version=EXCLUDED.version,name=EXCLUDED.name,route_pattern=EXCLUDED.route_pattern,mode=EXCLUDED.mode,action=EXCLUDED.action,fail_mode=EXCLUDED.fail_mode,entities=EXCLUDED.entities,allowlist_regexes=EXCLUDED.allowlist_regexes,active=EXCLUDED.active`,
			p.ID, p.TenantID, p.Version, p.Name, p.RoutePattern, p.Mode, p.Action, p.FailMode, eb, ab, p.Active, p.CreatedAt)
		return err
	}
	act := 0
	if p.Active {
		act = 1
	}
	_, err := s.sqlite.ExecContext(ctx, `INSERT INTO proxy_policies (id,tenant_id,version,name,route_pattern,mode,action,fail_mode,entities,allowlist_regexes,active,created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET version=excluded.version,name=excluded.name,route_pattern=excluded.route_pattern,mode=excluded.mode,action=excluded.action,fail_mode=excluded.fail_mode,entities=excluded.entities,allowlist_regexes=excluded.allowlist_regexes,active=excluded.active`,
		p.ID, p.TenantID, p.Version, p.Name, p.RoutePattern, p.Mode, p.Action, p.FailMode, string(eb), string(ab), act, p.CreatedAt.Format(time.RFC3339Nano))
	return err
}

func (s *Store) ListNotices(ctx context.Context, tenantID string) ([]ConsentNotice, error) {
	var out []ConsentNotice
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id,tenant_id,purpose_code,version,title,itemized_fields,translations,active,created_at FROM consent_notices WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var n ConsentNotice
			var fb, tb []byte
			if err := rows.Scan(&n.ID, &n.TenantID, &n.PurposeCode, &n.Version, &n.Title, &fb, &tb, &n.Active, &n.CreatedAt); err != nil {
				return nil, err
			}
			_ = json.Unmarshal(fb, &n.ItemizedFields)
			_ = json.Unmarshal(tb, &n.Translations)
			out = append(out, n)
		}
		return out, nil
	}
	rows, err := s.sqlite.QueryContext(ctx, `SELECT id,tenant_id,purpose_code,version,title,itemized_fields,translations,active,created_at FROM consent_notices WHERE tenant_id=? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n ConsentNotice
		var fb, tb, ts string
		var act int
		if err := rows.Scan(&n.ID, &n.TenantID, &n.PurposeCode, &n.Version, &n.Title, &fb, &tb, &act, &ts); err != nil {
			return nil, err
		}
		n.Active = act == 1
		n.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
		_ = json.Unmarshal([]byte(fb), &n.ItemizedFields)
		_ = json.Unmarshal([]byte(tb), &n.Translations)
		out = append(out, n)
	}
	return out, nil
}

func (s *Store) CreateNotice(ctx context.Context, n ConsentNotice) error {
	if n.ID == "" {
		n.ID = uuid.NewString()
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}
	if n.Version <= 0 {
		n.Version = 1
	}
	fb, _ := json.Marshal(n.ItemizedFields)
	tb, _ := json.Marshal(n.Translations)
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO consent_notices (id,tenant_id,purpose_code,version,title,itemized_fields,translations,active,created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			n.ID, n.TenantID, n.PurposeCode, n.Version, n.Title, fb, tb, n.Active, n.CreatedAt)
		return err
	}
	act := 0
	if n.Active {
		act = 1
	}
	_, err := s.sqlite.ExecContext(ctx, `INSERT INTO consent_notices (id,tenant_id,purpose_code,version,title,itemized_fields,translations,active,created_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		n.ID, n.TenantID, n.PurposeCode, n.Version, n.Title, string(fb), string(tb), act, n.CreatedAt.Format(time.RFC3339Nano))
	return err
}

func (s *Store) InsertAuditLog(ctx context.Context, l ProcessingAuditLog) error {
	if l.ID == "" {
		l.ID = uuid.NewString()
	}
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now().UTC()
	}
	if l.RetainUntil.IsZero() {
		l.RetainUntil = l.CreatedAt.Add(365 * 24 * time.Hour)
	}
	pb, _ := json.Marshal(l.PIICounts)
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO processing_audit_logs (id,tenant_id,request_id,principal_id,route,provider,model,policy_version,action_taken,pii_counts,proxy_latency_ms,ner_latency_ms,upstream_latency_ms,sanitized_preview,legal_hold,retain_until,created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
			l.ID, l.TenantID, l.RequestID, l.PrincipalID, l.Route, l.Provider, l.Model, l.PolicyVersion,
			l.ActionTaken, pb, l.ProxyLatencyMs, l.NERLatencyMs, l.UpstreamLatencyMs, l.SanitizedPreview, l.LegalHold, l.RetainUntil, l.CreatedAt)
		return err
	}
	lh := 0
	if l.LegalHold {
		lh = 1
	}
	_, err := s.sqlite.ExecContext(ctx, `INSERT INTO processing_audit_logs (id,tenant_id,request_id,principal_id,route,provider,model,policy_version,action_taken,pii_counts,proxy_latency_ms,ner_latency_ms,upstream_latency_ms,sanitized_preview,legal_hold,retain_until,created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		l.ID, l.TenantID, l.RequestID, l.PrincipalID, l.Route, l.Provider, l.Model, l.PolicyVersion,
		l.ActionTaken, string(pb), l.ProxyLatencyMs, l.NERLatencyMs, l.UpstreamLatencyMs, l.SanitizedPreview, lh,
		l.RetainUntil.Format(time.RFC3339Nano), l.CreatedAt.Format(time.RFC3339Nano))
	return err
}

func (s *Store) ListAuditLogs(ctx context.Context, tenantID string, limit int) ([]ProcessingAuditLog, error) {
	if limit <= 0 {
		limit = 200
	}
	var out []ProcessingAuditLog
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id,tenant_id,request_id,principal_id,route,provider,model,policy_version,action_taken,pii_counts,proxy_latency_ms,ner_latency_ms,upstream_latency_ms,sanitized_preview,legal_hold,retain_until,warning_sent_at,purged_at,created_at FROM processing_audit_logs WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2`, tenantID, limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var l ProcessingAuditLog
			var pb []byte
			if err := rows.Scan(&l.ID, &l.TenantID, &l.RequestID, &l.PrincipalID, &l.Route, &l.Provider, &l.Model, &l.PolicyVersion, &l.ActionTaken, &pb, &l.ProxyLatencyMs, &l.NERLatencyMs, &l.UpstreamLatencyMs, &l.SanitizedPreview, &l.LegalHold, &l.RetainUntil, &l.WarningSentAt, &l.PurgedAt, &l.CreatedAt); err != nil {
				return nil, err
			}
			_ = json.Unmarshal(pb, &l.PIICounts)
			out = append(out, l)
		}
		return out, nil
	}
	rows, err := s.sqlite.QueryContext(ctx, `SELECT id,tenant_id,request_id,principal_id,route,provider,model,policy_version,action_taken,pii_counts,proxy_latency_ms,ner_latency_ms,upstream_latency_ms,sanitized_preview,legal_hold,retain_until,warning_sent_at,purged_at,created_at FROM processing_audit_logs WHERE tenant_id=? ORDER BY created_at DESC LIMIT ?`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var l ProcessingAuditLog
		var pb, rt, ct string
		var ws, pa sql.NullString
		var lh int
		if err := rows.Scan(&l.ID, &l.TenantID, &l.RequestID, &l.PrincipalID, &l.Route, &l.Provider, &l.Model, &l.PolicyVersion, &l.ActionTaken, &pb, &l.ProxyLatencyMs, &l.NERLatencyMs, &l.UpstreamLatencyMs, &l.SanitizedPreview, &lh, &rt, &ws, &pa, &ct); err != nil {
			return nil, err
		}
		l.LegalHold = lh == 1
		l.RetainUntil, _ = time.Parse(time.RFC3339Nano, rt)
		l.CreatedAt, _ = time.Parse(time.RFC3339Nano, ct)
		if ws.Valid {
			t, _ := time.Parse(time.RFC3339Nano, ws.String)
			l.WarningSentAt = &t
		}
		if pa.Valid {
			t, _ := time.Parse(time.RFC3339Nano, pa.String)
			l.PurgedAt = &t
		}
		_ = json.Unmarshal([]byte(pb), &l.PIICounts)
		out = append(out, l)
	}
	return out, nil
}

// RunRetentionSweep purges expired non-legal-hold previews while preserving 365-day Rule 6 metadata and legal_hold=true records.
func (s *Store) RunRetentionSweep(ctx context.Context, tenantID string, noticeDays int) (int64, int64, error) {
	now := time.Now().UTC()
	warnBefore := now.Add(time.Duration(noticeDays) * 24 * time.Hour)
	if s.isPG {
		wRes, err := s.pg.Exec(ctx, `UPDATE processing_audit_logs SET warning_sent_at=$1 WHERE tenant_id=$2 AND legal_hold=FALSE AND purged_at IS NULL AND warning_sent_at IS NULL AND retain_until <= $3`, now, tenantID, warnBefore)
		if err != nil {
			return 0, 0, err
		}
		pRes, err := s.pg.Exec(ctx, `UPDATE processing_audit_logs SET sanitized_preview='[PURGED_UNDER_DPDP_RULE_8]', purged_at=$1 WHERE tenant_id=$2 AND legal_hold=FALSE AND purged_at IS NULL AND retain_until <= $1`, now, tenantID)
		if err != nil {
			return 0, 0, err
		}
		return wRes.RowsAffected(), pRes.RowsAffected(), nil
	}
	wRes, err := s.sqlite.ExecContext(ctx, `UPDATE processing_audit_logs SET warning_sent_at=? WHERE tenant_id=? AND legal_hold=0 AND purged_at IS NULL AND warning_sent_at IS NULL AND retain_until <= ?`,
		now.Format(time.RFC3339Nano), tenantID, warnBefore.Format(time.RFC3339Nano))
	if err != nil {
		return 0, 0, err
	}
	pRes, err := s.sqlite.ExecContext(ctx, `UPDATE processing_audit_logs SET sanitized_preview='[PURGED_UNDER_DPDP_RULE_8]', purged_at=? WHERE tenant_id=? AND legal_hold=0 AND purged_at IS NULL AND retain_until <= ?`,
		now.Format(time.RFC3339Nano), tenantID, now.Format(time.RFC3339Nano))
	if err != nil {
		return 0, 0, err
	}
	wc, _ := wRes.RowsAffected()
	pc, _ := pRes.RowsAffected()
	return wc, pc, nil
}

func (s *Store) CreateDSARRequest(ctx context.Context, r DSARRequest) error {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now().UTC()
	}
	if r.SLADueAt.IsZero() {
		r.SLADueAt = r.CreatedAt.Add(90 * 24 * time.Hour)
	}
	if r.Status == "" {
		r.Status = "OPEN"
	}
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO dsar_requests (id,tenant_id,principal_id,request_type,purpose_code,details,status,legal_hold,sla_due_at,created_at,resolved_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			r.ID, r.TenantID, r.PrincipalID, r.RequestType, r.PurposeCode, r.Details, r.Status, r.LegalHold, r.SLADueAt, r.CreatedAt, r.ResolvedAt)
		return err
	}
	lh := 0
	if r.LegalHold {
		lh = 1
	}
	_, err := s.sqlite.ExecContext(ctx, `INSERT INTO dsar_requests (id,tenant_id,principal_id,request_type,purpose_code,details,status,legal_hold,sla_due_at,created_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.TenantID, r.PrincipalID, r.RequestType, r.PurposeCode, r.Details, r.Status, lh, r.SLADueAt.Format(time.RFC3339Nano), r.CreatedAt.Format(time.RFC3339Nano))
	return err
}

func (s *Store) ListDSARRequests(ctx context.Context, tenantID string) ([]DSARRequest, error) {
	var out []DSARRequest
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id,tenant_id,principal_id,request_type,purpose_code,details,status,legal_hold,sla_due_at,created_at,resolved_at FROM dsar_requests WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var r DSARRequest
			if err := rows.Scan(&r.ID, &r.TenantID, &r.PrincipalID, &r.RequestType, &r.PurposeCode, &r.Details, &r.Status, &r.LegalHold, &r.SLADueAt, &r.CreatedAt, &r.ResolvedAt); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
		return out, nil
	}
	rows, err := s.sqlite.QueryContext(ctx, `SELECT id,tenant_id,principal_id,request_type,purpose_code,details,status,legal_hold,sla_due_at,created_at,resolved_at FROM dsar_requests WHERE tenant_id=? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r DSARRequest
		var sla, ct string
		var res sql.NullString
		var lh int
		if err := rows.Scan(&r.ID, &r.TenantID, &r.PrincipalID, &r.RequestType, &r.PurposeCode, &r.Details, &r.Status, &lh, &sla, &ct, &res); err != nil {
			return nil, err
		}
		r.LegalHold = lh == 1
		r.SLADueAt, _ = time.Parse(time.RFC3339Nano, sla)
		r.CreatedAt, _ = time.Parse(time.RFC3339Nano, ct)
		if res.Valid {
			t, _ := time.Parse(time.RFC3339Nano, res.String)
			r.ResolvedAt = &t
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *Store) UpdateDSARRequest(ctx context.Context, tenantID, id, status string, legalHold *bool) error {
	now := time.Now().UTC()
	var resolvedAt any
	if status == "RESOLVED" {
		if s.isPG {
			resolvedAt = now
		} else {
			resolvedAt = now.Format(time.RFC3339Nano)
		}
	}
	if s.isPG {
		if legalHold != nil {
			_, err := s.pg.Exec(ctx, `UPDATE dsar_requests SET status=$1, legal_hold=$2, resolved_at=COALESCE($3,resolved_at) WHERE tenant_id=$4 AND id=$5`, status, *legalHold, resolvedAt, tenantID, id)
			return err
		}
		_, err := s.pg.Exec(ctx, `UPDATE dsar_requests SET status=$1, resolved_at=COALESCE($2,resolved_at) WHERE tenant_id=$3 AND id=$4`, status, resolvedAt, tenantID, id)
		return err
	}
	if legalHold != nil {
		lh := 0
		if *legalHold {
			lh = 1
		}
		_, err := s.sqlite.ExecContext(ctx, `UPDATE dsar_requests SET status=?, legal_hold=?, resolved_at=COALESCE(?,resolved_at) WHERE tenant_id=? AND id=?`, status, lh, resolvedAt, tenantID, id)
		return err
	}
	_, err := s.sqlite.ExecContext(ctx, `UPDATE dsar_requests SET status=?, resolved_at=COALESCE(?,resolved_at) WHERE tenant_id=? AND id=?`, status, resolvedAt, tenantID, id)
	return err
}

func (s *Store) UpsertProcessor(ctx context.Context, p DownstreamProcessor) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO downstream_processors (id,tenant_id,name,category,webhook_url,dpa_signed,active,last_ping_status,last_ping_at,created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (id) DO UPDATE SET last_ping_status=EXCLUDED.last_ping_status, last_ping_at=EXCLUDED.last_ping_at`,
			p.ID, p.TenantID, p.Name, p.Category, p.WebhookURL, p.DPASigned, p.Active, p.LastPingStatus, p.LastPingAt, p.CreatedAt)
		return err
	}
	dpa, act := 0, 0
	if p.DPASigned {
		dpa = 1
	}
	if p.Active {
		act = 1
	}
	var lpa any
	if p.LastPingAt != nil {
		lpa = p.LastPingAt.Format(time.RFC3339Nano)
	}
	_, err := s.sqlite.ExecContext(ctx, `INSERT INTO downstream_processors (id,tenant_id,name,category,webhook_url,dpa_signed,active,last_ping_status,last_ping_at,created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET last_ping_status=excluded.last_ping_status, last_ping_at=excluded.last_ping_at`,
		p.ID, p.TenantID, p.Name, p.Category, p.WebhookURL, dpa, act, p.LastPingStatus, lpa, p.CreatedAt.Format(time.RFC3339Nano))
	return err
}

func (s *Store) ListProcessors(ctx context.Context, tenantID string) ([]DownstreamProcessor, error) {
	var out []DownstreamProcessor
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id,tenant_id,name,category,webhook_url,dpa_signed,active,last_ping_status,last_ping_at,created_at FROM downstream_processors WHERE tenant_id=$1 ORDER BY created_at ASC`, tenantID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var p DownstreamProcessor
			if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Category, &p.WebhookURL, &p.DPASigned, &p.Active, &p.LastPingStatus, &p.LastPingAt, &p.CreatedAt); err != nil {
				return nil, err
			}
			out = append(out, p)
		}
		return out, nil
	}
	rows, err := s.sqlite.QueryContext(ctx, `SELECT id,tenant_id,name,category,webhook_url,dpa_signed,active,last_ping_status,last_ping_at,created_at FROM downstream_processors WHERE tenant_id=? ORDER BY created_at ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p DownstreamProcessor
		var dpa, act int
		var lpa sql.NullString
		var ct string
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Category, &p.WebhookURL, &dpa, &act, &p.LastPingStatus, &lpa, &ct); err != nil {
			return nil, err
		}
		p.DPASigned = dpa == 1
		p.Active = act == 1
		p.CreatedAt, _ = time.Parse(time.RFC3339Nano, ct)
		if lpa.Valid {
			t, _ := time.Parse(time.RFC3339Nano, lpa.String)
			p.LastPingAt = &t
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *Store) CreateBreachIncident(ctx context.Context, b BreachIncident) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	if b.DetectedAt.IsZero() {
		b.DetectedAt = time.Now().UTC()
	}
	if b.CreatedAt.IsZero() {
		b.CreatedAt = b.DetectedAt
	}
	b.CertInRBIDueAt = b.DetectedAt.Add(6 * time.Hour)
	b.DPDPBoardDueAt = b.DetectedAt.Add(72 * time.Hour)
	if b.Status == "" {
		b.Status = "INVESTIGATING"
	}
	eb, _ := json.Marshal(b.ExposedPIITypes)
	if s.isPG {
		_, err := s.pg.Exec(ctx, `INSERT INTO breach_incidents (id,tenant_id,title,severity,detected_at,cert_in_rbi_due_at,dpdp_board_due_at,affected_principals_count,exposed_pii_types,status,mitigation_notes,created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
			b.ID, b.TenantID, b.Title, b.Severity, b.DetectedAt, b.CertInRBIDueAt, b.DPDPBoardDueAt, b.AffectedPrincipalsCount, eb, b.Status, b.MitigationNotes, b.CreatedAt)
		return err
	}
	_, err := s.sqlite.ExecContext(ctx, `INSERT INTO breach_incidents (id,tenant_id,title,severity,detected_at,cert_in_rbi_due_at,dpdp_board_due_at,affected_principals_count,exposed_pii_types,status,mitigation_notes,created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		b.ID, b.TenantID, b.Title, b.Severity, b.DetectedAt.Format(time.RFC3339Nano), b.CertInRBIDueAt.Format(time.RFC3339Nano), b.DPDPBoardDueAt.Format(time.RFC3339Nano), b.AffectedPrincipalsCount, string(eb), b.Status, b.MitigationNotes, b.CreatedAt.Format(time.RFC3339Nano))
	return err
}

func (s *Store) ListBreachIncidents(ctx context.Context, tenantID string) ([]BreachIncident, error) {
	var out []BreachIncident
	if s.isPG {
		rows, err := s.pg.Query(ctx, `SELECT id,tenant_id,title,severity,detected_at,cert_in_rbi_due_at,dpdp_board_due_at,affected_principals_count,exposed_pii_types,status,cert_in_submitted_at,dpdp_submitted_at,mitigation_notes,created_at FROM breach_incidents WHERE tenant_id=$1 ORDER BY detected_at DESC`, tenantID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var b BreachIncident
			var eb []byte
			if err := rows.Scan(&b.ID, &b.TenantID, &b.Title, &b.Severity, &b.DetectedAt, &b.CertInRBIDueAt, &b.DPDPBoardDueAt, &b.AffectedPrincipalsCount, &eb, &b.Status, &b.CertInSubmittedAt, &b.DPDPSubmittedAt, &b.MitigationNotes, &b.CreatedAt); err != nil {
				return nil, err
			}
			_ = json.Unmarshal(eb, &b.ExposedPIITypes)
			out = append(out, b)
		}
		return out, nil
	}
	rows, err := s.sqlite.QueryContext(ctx, `SELECT id,tenant_id,title,severity,detected_at,cert_in_rbi_due_at,dpdp_board_due_at,affected_principals_count,exposed_pii_types,status,cert_in_submitted_at,dpdp_submitted_at,mitigation_notes,created_at FROM breach_incidents WHERE tenant_id=? ORDER BY detected_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var b BreachIncident
		var eb, da, cdue, ddue, ct string
		var cs, ds sql.NullString
		if err := rows.Scan(&b.ID, &b.TenantID, &b.Title, &b.Severity, &da, &cdue, &ddue, &b.AffectedPrincipalsCount, &eb, &b.Status, &cs, &ds, &b.MitigationNotes, &ct); err != nil {
			return nil, err
		}
		b.DetectedAt, _ = time.Parse(time.RFC3339Nano, da)
		b.CertInRBIDueAt, _ = time.Parse(time.RFC3339Nano, cdue)
		b.DPDPBoardDueAt, _ = time.Parse(time.RFC3339Nano, ddue)
		b.CreatedAt, _ = time.Parse(time.RFC3339Nano, ct)
		if cs.Valid {
			t, _ := time.Parse(time.RFC3339Nano, cs.String)
			b.CertInSubmittedAt = &t
		}
		if ds.Valid {
			t, _ := time.Parse(time.RFC3339Nano, ds.String)
			b.DPDPSubmittedAt = &t
		}
		_ = json.Unmarshal([]byte(eb), &b.ExposedPIITypes)
		out = append(out, b)
	}
	return out, nil
}

func (s *Store) UpdateBreachIncident(ctx context.Context, tenantID, id, status, notes string) error {
	now := time.Now().UTC()
	if s.isPG {
		_, err := s.pg.Exec(ctx, `UPDATE breach_incidents SET status=$1, mitigation_notes=CASE WHEN $2='' THEN mitigation_notes ELSE $2 END,
			cert_in_submitted_at=CASE WHEN $1='CERT_IN_FILED' AND cert_in_submitted_at IS NULL THEN $3 ELSE cert_in_submitted_at END,
			dpdp_submitted_at=CASE WHEN $1='BOARD_FILED' AND dpdp_submitted_at IS NULL THEN $3 ELSE dpdp_submitted_at END
			WHERE tenant_id=$4 AND id=$5`, status, notes, now, tenantID, id)
		return err
	}
	nowStr := now.Format(time.RFC3339Nano)
	_, err := s.sqlite.ExecContext(ctx, `UPDATE breach_incidents SET status=?, mitigation_notes=CASE WHEN ?='' THEN mitigation_notes ELSE ? END,
		cert_in_submitted_at=CASE WHEN ?='CERT_IN_FILED' AND cert_in_submitted_at IS NULL THEN ? ELSE cert_in_submitted_at END,
		dpdp_submitted_at=CASE WHEN ?='BOARD_FILED' AND dpdp_submitted_at IS NULL THEN ? ELSE dpdp_submitted_at END
		WHERE tenant_id=? AND id=?`, status, notes, notes, status, nowStr, status, nowStr, tenantID, id)
	return err
}

func (s *Store) GetDashboardStats(ctx context.Context, tenantID string) (DashboardStats, error) {
	logs, err := s.ListAuditLogs(ctx, tenantID, 500)
	if err != nil {
		return DashboardStats{}, err
	}
	var totalPII int64
	var sumLat float64
	for _, l := range logs {
		for _, c := range l.PIICounts {
			totalPII += int64(c)
		}
		sumLat += l.ProxyLatencyMs
	}
	avgLat := 0.0
	if len(logs) > 0 {
		avgLat = sumLat / float64(len(logs))
	}
	valid, count, _, _ := s.VerifyLedgerChain(ctx, tenantID)
	ledger, _ := s.ListConsentLedger(ctx, tenantID, 1000)
	latestByPrincipalPurpose := map[string]string{}
	for i := len(ledger) - 1; i >= 0; i-- {
		e := ledger[i]
		latestByPrincipalPurpose[e.PrincipalID+"|"+e.PurposeCode] = e.Action
	}
	var activeConsents int64
	for _, act := range latestByPrincipalPurpose {
		if act == "GRANT" {
			activeConsents++
		}
	}
	dsars, _ := s.ListDSARRequests(ctx, tenantID)
	var openDSAR int64
	for _, d := range dsars {
		if d.Status != "RESOLVED" {
			openDSAR++
		}
	}
	incs, _ := s.ListBreachIncidents(ctx, tenantID)
	var openBreach int64
	for _, inc := range incs {
		if inc.Status != "CLOSED" {
			openBreach++
		}
	}
	enforcementDate := time.Date(2027, 5, 13, 0, 0, 0, 0, time.UTC)
	days := int(time.Until(enforcementDate).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return DashboardStats{
		TotalProxiedRequests:   int64(len(logs)),
		TotalPIIEntitiesMasked: totalPII,
		AvgProxyLatencyMs:      avgLat,
		ActiveConsents:         activeConsents,
		OpenDSARCount:          openDSAR,
		OpenBreachCount:        openBreach,
		LedgerChainValid:       valid,
		LedgerEntriesCount:     count,
		DaysUntilEnforcement:   days,
	}, nil
}

func (s *Store) GetPrincipalSummary(ctx context.Context, tenantID, principalID string) (map[string]any, error) {
	ledger, err := s.ListConsentLedger(ctx, tenantID, 500)
	if err != nil {
		return nil, err
	}
	var events []ConsentLedgerEntry
	for _, e := range ledger {
		if e.PrincipalID == principalID {
			events = append(events, e)
		}
	}
	dsars, _ := s.ListDSARRequests(ctx, tenantID)
	var reqs []DSARRequest
	for _, r := range dsars {
		if r.PrincipalID == principalID {
			reqs = append(reqs, r)
		}
	}
	return map[string]any{
		"principal_id":    principalID,
		"consent_history": events,
		"dsar_requests":   reqs,
		"generated_at":    time.Now().UTC().Format(time.RFC3339),
		"section_ref":     "DPDP Act 2023 Section 11 Data Summary",
	}, nil
}

// Unused fmt import guard
var _ = fmt.Sprintf
