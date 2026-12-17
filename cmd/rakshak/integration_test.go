package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/rakshak-ai/rakshak-dpdp/internal/compliance"
	"github.com/rakshak-ai/rakshak-dpdp/internal/config"
	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
	"github.com/rakshak-ai/rakshak-dpdp/internal/nerclient"
	"github.com/rakshak-ai/rakshak-dpdp/internal/vault"
)

func newTestEnv(t *testing.T, nerURL string, requireProxyKey bool) (http.Handler, *db.Store, *config.Config) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.SQLitePath = ":memory:"
	store, err := db.Open(context.Background(), true, "", ":memory:", cfg.HMACSecret, cfg.DefaultTenantID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.Close)

	v, err := vault.New(cfg.MasterKEKHex, "", 30*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = v.Close() })

	ner := nerclient.New(nerURL, 500*time.Millisecond)
	return BuildServer(cfg, store, v, ner, requireProxyKey), store, cfg
}

func Test50GoroutineLedgerConcurrencyAndTamper(t *testing.T) {
	h, store, cfg := newTestEnv(t, "", false)

	var wg sync.WaitGroup
	errs := make(chan error, 50)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := store.AppendConsent(context.Background(), db.ConsentLedgerEntry{
				TenantID:      cfg.DefaultTenantID,
				PrincipalID:   "CONC-USER",
				Action:        "GRANT",
				PurposeCode:   "NBFC_CREDIT_ASSESSMENT",
				NoticeVersion: 1,
				LanguageCode:  "en",
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent consent write failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ledger/verify-chain", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var res map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res["valid"] != true {
		t.Fatalf("expected verify-chain == true, got %+v", res)
	}

	// Mutate 1 DB row directly and assert verify-chain == false
	if err := store.TamperConsentRowForTest(context.Background(), cfg.DefaultTenantID, 1, "TAMPERED_PURPOSE"); err != nil {
		t.Fatal(err)
	}
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req)
	var res2 map[string]any
	_ = json.Unmarshal(rec2.Body.Bytes(), &res2)
	if res2["valid"] != false {
		t.Fatalf("expected verify-chain == false after tamper, got %+v", res2)
	}
}

func TestSecurityPolicyAndRetentionGates(t *testing.T) {
	h, store, cfg := newTestEnv(t, "http://127.0.0.1:59999", true)

	// 1. 401 Invalid Key
	req401 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(`{"messages":[{"role":"user","content":"hi"}]}`))
	req401.Header.Set("Authorization", "Bearer invalid-key")
	rec401 := httptest.NewRecorder()
	h.ServeHTTP(rec401, req401)
	if rec401.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid key, got %d", rec401.Code)
	}

	// 2. 429 Rate Limit
	_, err := store.CreateAPIKey(context.Background(), cfg.DefaultTenantID, "tight-key", "rsk_tight_1234567890", 2)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(`{"messages":[{"role":"user","content":"hello"}]}`))
		r.Header.Set("Authorization", "Bearer rsk_tight_1234567890")
		r.Header.Set("X-Rakshak-Mode", "staging-echo")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if i < 2 && w.Code != http.StatusOK {
			t.Fatalf("expected 200 on request %d, got %d", i, w.Code)
		}
		if i == 2 && w.Code != http.StatusTooManyRequests {
			t.Fatalf("expected 429 on 3rd request, got %d", w.Code)
		}
	}

	// 3. fail_closed 503 on strict NER failure
	r503 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(`{"messages":[{"role":"user","content":"strict clinical note"}]}`))
	r503.Header.Set("Authorization", "Bearer "+cfg.AdminBootstrapKey)
	r503.Header.Set("X-Rakshak-Policy-Mode", "strict")
	r503.Header.Set("X-Rakshak-Fail-Mode", "closed")
	w503 := httptest.NewRecorder()
	h.ServeHTTP(w503, r503)
	if w503.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 fail_closed on strict NER failure, got %d", w503.Code)
	}

	// 4. HMAC webhook signature check
	payload := []byte(`{"event":"CONSENT_WITHDRAWN","principal_id":"PAT-001"}`)
	sig := compliance.SignWebhookPayload([]byte(cfg.HMACSecret), payload)
	if !compliance.VerifyWebhookSignature([]byte(cfg.HMACSecret), payload, sig) {
		t.Fatal("HMAC webhook signature verification failed")
	}

	// 5. Rule 8 legal_hold preservation during sweep
	past := time.Now().UTC().Add(-48 * time.Hour)
	_ = store.InsertAuditLog(context.Background(), db.ProcessingAuditLog{
		TenantID: cfg.DefaultTenantID, RequestID: "hold_keep", Route: "/v1/messages", Provider: "anthropic", Model: "claude",
		ActionTaken: "tokenize", SanitizedPreview: "MUST_SURVIVE", LegalHold: true, RetainUntil: past, CreatedAt: past,
	})
	_ = store.InsertAuditLog(context.Background(), db.ProcessingAuditLog{
		TenantID: cfg.DefaultTenantID, RequestID: "expired_purge", Route: "/v1/chat/completions", Provider: "openai", Model: "gpt-4o",
		ActionTaken: "tokenize", SanitizedPreview: "MUST_PURGE", LegalHold: false, RetainUntil: past, CreatedAt: past,
	})
	_, purged, err := store.RunRetentionSweep(context.Background(), cfg.DefaultTenantID, 15)
	if err != nil || purged != 1 {
		t.Fatalf("expected 1 purged record, got purged=%d err=%v", purged, err)
	}
	logs, _ := store.ListAuditLogs(context.Background(), cfg.DefaultTenantID, 50)
	for _, l := range logs {
		if l.RequestID == "hold_keep" && l.SanitizedPreview != "MUST_SURVIVE" {
			t.Fatalf("legal_hold record was altered: %s", l.SanitizedPreview)
		}
		if l.RequestID == "expired_purge" && l.SanitizedPreview != "[PURGED_UNDER_DPDP_RULE_8]" {
			t.Fatalf("expired non-hold record was not purged: %s", l.SanitizedPreview)
		}
	}
}

func TestLatencyGate1000EssentialInterceptions(t *testing.T) {
	h, _, cfg := newTestEnv(t, "", false)
	body := []byte(`{"model":"gpt-4o-mini","stream":false,"messages":[{"role":"user","content":"PAN ABCPD1234F mobile +91 9876543210"}]}`)

	latencies := make([]float64, 0, 1000)
	for i := 0; i < 1000; i++ {
		t0 := time.Now()
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+cfg.AdminBootstrapKey)
		req.Header.Set("X-Rakshak-Mode", "staging-echo")
		req.Header.Set("X-Rakshak-Policy-Mode", "essential")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status %d", rec.Code)
		}
		latencies = append(latencies, float64(time.Since(t0).Microseconds())/1000.0)
	}

	sort.Float64s(latencies)
	p99 := latencies[989]
	t.Logf("1,000 Essential proxy interceptions p99=%.3f ms (p50=%.3f ms)", p99, latencies[499])
	if p99 >= 5.0 {
		t.Fatalf("p99 proxy overhead %.3f ms exceeded 5.0 ms gate", p99)
	}
}

func TestProductionModeRequiresAuthAndBlocksPolicyBypass(t *testing.T) {
	h, store, cfg := newTestEnv(t, "", true)
	cfg.Env = "production"
	cfg.DevEmbedded = false
	v, err := vault.New(cfg.MasterKEKHex, "", 30*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = v.Close() }()
	prodH := BuildServer(cfg, store, v, nil, true)

	// 1. Control plane must reject unauthenticated requests in production
	reqStats := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	recStats := httptest.NewRecorder()
	prodH.ServeHTTP(recStats, reqStats)
	if recStats.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /api/v1/dashboard/stats in production, got %d", recStats.Code)
	}

	// 2. X-Rakshak-Action: shadow_audit must NOT disable PII redaction in production
	body := []byte(`{"model":"gpt-4o-mini","messages":[{"role":"user","content":"PAN ABCPD1234F"}]}`)
	reqProxy := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	reqProxy.Header.Set("Authorization", "Bearer "+cfg.AdminBootstrapKey)
	reqProxy.Header.Set("X-Rakshak-Action", "shadow_audit")
	recProxy := httptest.NewRecorder()
	prodH.ServeHTTP(recProxy, reqProxy)
	if recProxy.Code != http.StatusOK {
		t.Fatalf("expected 200 on authenticated proxy call, got %d", recProxy.Code)
	}
	if bytes.Contains(recProxy.Body.Bytes(), []byte("ABCPD1234F")) {
		t.Fatalf("shadow_audit override bypassed PII redaction in production: %s", recProxy.Body.String())
	}

	// 3. Exchange API key for HttpOnly signed session cookie and access /api/v1/dashboard/stats
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"api_key":"`+cfg.AdminBootstrapKey+`"}`))
	loginRec := httptest.NewRecorder()
	prodH.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK || len(loginRec.Result().Cookies()) == 0 {
		t.Fatalf("expected 200 + session cookie on login, got %d cookies=%d", loginRec.Code, len(loginRec.Result().Cookies()))
	}
	sessCookie := loginRec.Result().Cookies()[0]
	authedStats := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	authedStats.AddCookie(sessCookie)
	authedRec := httptest.NewRecorder()
	prodH.ServeHTTP(authedRec, authedStats)
	if authedRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with signed session cookie, got %d", authedRec.Code)
	}

	// 4. Mint scoped auditor API key -> verify 403 on write -> revoke -> verify 401
	mintReq := httptest.NewRequest(http.MethodPost, "/api/v1/api-keys", bytes.NewBufferString(`{"name":"bank-auditor","role":"auditor","rate_limit_rpm":120}`))
	mintReq.AddCookie(sessCookie)
	mintRec := httptest.NewRecorder()
	prodH.ServeHTTP(mintRec, mintReq)
	if mintRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 minting API key, got %d: %s", mintRec.Code, mintRec.Body.String())
	}
	var minted struct {
		APIKey    struct{ ID string `json:"id"` } `json:"api_key"`
		SecretKey string                          `json:"secret_key"`
	}
	_ = json.Unmarshal(mintRec.Body.Bytes(), &minted)

	auditorWrite := httptest.NewRequest(http.MethodPost, "/api/v1/notices", bytes.NewBufferString(`{"purpose_code":"TEST","title":"Test"}`))
	auditorWrite.Header.Set("Authorization", "Bearer "+minted.SecretKey)
	auditorRec := httptest.NewRecorder()
	prodH.ServeHTTP(auditorRec, auditorWrite)
	if auditorRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for auditor calling POST /notices, got %d", auditorRec.Code)
	}

	revokeReq := httptest.NewRequest(http.MethodDelete, "/api/v1/api-keys/"+minted.APIKey.ID, nil)
	revokeReq.AddCookie(sessCookie)
	revokeRec := httptest.NewRecorder()
	prodH.ServeHTTP(revokeRec, revokeReq)
	if revokeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 revoking API key, got %d", revokeRec.Code)
	}
	revokedCall := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	revokedCall.Header.Set("Authorization", "Bearer "+minted.SecretKey)
	revokedRec := httptest.NewRecorder()
	prodH.ServeHTTP(revokedRec, revokedCall)
	if revokedRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after API key revocation, got %d", revokedRec.Code)
	}

	// 5. PII Leak Exposure Scanner (JSON + HTML)
	scanReq := httptest.NewRequest(http.MethodPost, "/api/v1/scanner/audit", bytes.NewBufferString(`{"company_name":"Test NBFC","raw_text":"PAN ABCPD1234F mobile +91 9876543210"}`))
	scanReq.AddCookie(sessCookie)
	scanRec := httptest.NewRecorder()
	prodH.ServeHTTP(scanRec, scanReq)
	if scanRec.Code != http.StatusOK || !bytes.Contains(scanRec.Body.Bytes(), []byte("IN_PAN")) {
		t.Fatalf("expected 200 with IN_PAN detection in leak audit, got %d: %s", scanRec.Code, scanRec.Body.String())
	}

	// 6. Processor SSRF block on registration
	ssrfReq := httptest.NewRequest(http.MethodPost, "/api/v1/processors", bytes.NewBufferString(`{"name":"evil","webhook_url":"http://169.254.169.254/latest/meta-data/"}`))
	ssrfReq.AddCookie(sessCookie)
	ssrfRec := httptest.NewRecorder()
	prodH.ServeHTTP(ssrfRec, ssrfReq)
	if ssrfRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 blocking SSRF processor URL, got %d", ssrfRec.Code)
	}

	// 7. /readyz and /metrics
	readyRec := httptest.NewRecorder()
	prodH.ServeHTTP(readyRec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if readyRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /readyz, got %d", readyRec.Code)
	}
	metricsRec := httptest.NewRecorder()
	prodH.ServeHTTP(metricsRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsRec.Code != http.StatusOK || !bytes.Contains(metricsRec.Body.Bytes(), []byte("rakshak_proxy_requests_total")) {
		t.Fatalf("expected Prometheus metrics on /metrics, got %d", metricsRec.Code)
	}

	// 8. Public widget CORS preflight & public /api/v1/notices in production mode
	optReq := httptest.NewRequest(http.MethodOptions, "/api/v1/consent", nil)
	optReq.Header.Set("Origin", "https://customer-app.in")
	optRec := httptest.NewRecorder()
	prodH.ServeHTTP(optRec, optReq)
	if optRec.Code != http.StatusNoContent || optRec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected 204 + CORS * on public widget preflight, got %d hdr=%q", optRec.Code, optRec.Header().Get("Access-Control-Allow-Origin"))
	}
	pubNoticesRec := httptest.NewRecorder()
	prodH.ServeHTTP(pubNoticesRec, httptest.NewRequest(http.MethodGet, "/api/v1/notices", nil))
	if pubNoticesRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on public GET /api/v1/notices in production, got %d", pubNoticesRec.Code)
	}

	// 9. CERT-In 6h breach incident JSON export
	incReq := httptest.NewRequest(http.MethodPost, "/api/v1/incidents", bytes.NewBufferString(`{"title":"Test Exposure","severity":"HIGH","affected_principals_count":42,"exposed_pii_types":["IN_PAN"]}`))
	incReq.AddCookie(sessCookie)
	incRec := httptest.NewRecorder()
	prodH.ServeHTTP(incRec, incReq)
	var createdInc struct{ ID string `json:"id"` }
	_ = json.Unmarshal(incRec.Body.Bytes(), &createdInc)
	certReq := httptest.NewRequest(http.MethodGet, "/api/v1/incidents/"+createdInc.ID+"/certin-report", nil)
	certReq.AddCookie(sessCookie)
	certRec := httptest.NewRecorder()
	prodH.ServeHTTP(certRec, certReq)
	if certRec.Code != http.StatusOK || !bytes.Contains(certRec.Body.Bytes(), []byte("CERT-IN-2022-6H-DPDP-2025-72H")) {
		t.Fatalf("expected 200 CERT-In report JSON, got %d: %s", certRec.Code, certRec.Body.String())
	}
	_ = h
}
