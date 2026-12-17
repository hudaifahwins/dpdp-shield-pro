package compliance

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rakshak-ai/rakshak-dpdp/internal/auth"
	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
	"github.com/rakshak-ai/rakshak-dpdp/internal/detector"
)

// AuthLogin exchanges a valid API key for an HttpOnly SameSite=Strict HMAC-signed session cookie.
func (h *Handler) AuthLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		APIKey string `json:"api_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.APIKey) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "api_key is required"})
		return
	}
	reqCopy := r.Clone(r.Context())
	reqCopy.Header = r.Header.Clone()
	reqCopy.Header.Set("Authorization", "Bearer "+strings.TrimSpace(body.APIKey))

	p, code, msg := h.Auth.AuthenticateRequest(reqCopy, true)
	if code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}

	tok := h.Auth.SignSession(p, 12*time.Hour)
	isSecure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   12 * 3600,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"tenant_id":     p.TenantID,
		"role":          p.Role,
		"key_id":        p.KeyID,
	})
}

// AuthLogout clears the console session cookie.
func (h *Handler) AuthLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"logged_out": true})
}

// AuthMe reports the authenticated principal and whether strict auth is active.
func (h *Handler) AuthMe(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	strict := !strings.EqualFold(h.Cfg.Env, "development") || !h.Cfg.DevEmbedded
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"strict_auth":   strict,
		"env":           h.Cfg.Env,
		"tenant_id":     p.TenantID,
		"role":          p.Role,
		"subject":       p.Subject,
		"key_id":        p.KeyID,
	})
}

// ListAPIKeys returns metadata (never hashes/plaintext) for tenant API keys.
func (h *Handler) ListAPIKeys(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	keys, err := h.Store.ListAPIKeys(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"api_keys": keys})
}

// CreateAPIKey mints a new scoped API key and returns the plaintext secret exactly once.
func (h *Handler) CreateAPIKey(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var body struct {
		Name         string `json:"name"`
		Role         string `json:"role"`
		RateLimitRPM int    `json:"rate_limit_rpm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}
	role := strings.ToLower(strings.TrimSpace(body.Role))
	switch auth.Role(role) {
	case auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer, auth.RoleAuditor:
	default:
		role = string(auth.RoleEngineer)
	}
	buf := make([]byte, 20)
	_, _ = rand.Read(buf)
	rawKey := "rsk_live_" + hex.EncodeToString(buf)

	rec, err := h.Store.CreateScopedAPIKey(r.Context(), p.TenantID, strings.TrimSpace(body.Name), rawKey, role, body.RateLimitRPM)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"api_key":    rec,
		"secret_key": rawKey,
		"warning":    "Store this key securely now; it will never be shown again.",
	})
}

// RevokeAPIKey revokes an active API key immediately.
func (h *Handler) RevokeAPIKey(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := chi.URLParam(r, "id")
	if err := h.Store.RevokeAPIKey(r.Context(), p.TenantID, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}

// CreateProcessor registers a downstream erasure webhook after strict SSRF validation.
func (h *Handler) CreateProcessor(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var req db.DownstreamProcessor
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.WebhookURL = strings.TrimSpace(req.WebhookURL)
	if req.Name == "" || req.WebhookURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name and webhook_url are required"})
		return
	}
	if !IsSafeWebhookURL(req.WebhookURL) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "webhook_url blocked by SSRF policy (public http/https required)"})
		return
	}
	if req.Category == "" {
		req.Category = "CRM / Downstream Store"
	}
	req.ID = uuid.NewString()
	req.TenantID = p.TenantID
	req.Active = true
	req.LastPingStatus = "PENDING"
	req.CreatedAt = time.Now().UTC()
	if err := h.Store.UpsertProcessor(r.Context(), req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

// DeleteProcessor removes a downstream erasure webhook.
func (h *Handler) DeleteProcessor(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := chi.URLParam(r, "id")
	if err := h.Store.DeleteProcessor(r.Context(), p.TenantID, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

// ExportCertInReport returns a structured CERT-In 6-Hour / DPDP 72-Hour statutory incident filing JSON.
func (h *Handler) ExportCertInReport(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := chi.URLParam(r, "id")
	incs, err := h.Store.ListBreachIncidents(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var target *db.BreachIncident
	for i := range incs {
		if incs[i].ID == id {
			target = &incs[i]
			break
		}
	}
	if target == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "incident not found"})
		return
	}
	valid, count, _, _ := h.Store.VerifyLedgerChain(r.Context(), p.TenantID)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="certin_incident_%s.json"`, id[:8]))
	writeJSON(w, http.StatusOK, map[string]any{
		"schema":                    "CERT-IN-2022-6H-DPDP-2025-72H",
		"generated_at_utc":          time.Now().UTC().Format(time.RFC3339),
		"tenant_id":                 p.TenantID,
		"incident_id":               target.ID,
		"title":                     target.Title,
		"severity":                  target.Severity,
		"status":                    target.Status,
		"detected_at_utc":           target.DetectedAt.UTC().Format(time.RFC3339),
		"cert_in_6h_deadline_utc":   target.CertInRBIDueAt.UTC().Format(time.RFC3339),
		"dpdp_board_72h_deadline":   target.DPDPBoardDueAt.UTC().Format(time.RFC3339),
		"affected_principals_count": target.AffectedPrincipalsCount,
		"exposed_pii_types":         target.ExposedPIITypes,
		"mitigation_notes":          target.MitigationNotes,
		"consent_ledger_integrity":  map[string]any{"valid": valid, "entries": count},
	})
}

type LeakAuditSample struct {
	Index      int            `json:"index"`
	LeaksFound int            `json:"leaks_found"`
	Entities   map[string]int `json:"entities"`
	Redacted   string         `json:"redacted"`
}

type LeakAuditReport struct {
	CompanyName        string            `json:"company_name"`
	SamplesAnalyzed    int               `json:"samples_analyzed"`
	SamplesWithLeaks   int               `json:"samples_with_leaks"`
	TotalEntitiesFound int               `json:"total_entities_found"`
	EntityBreakdown    map[string]int    `json:"entity_breakdown"`
	RiskScore          int               `json:"risk_score"`
	Severity           string            `json:"severity"`
	StatutoryExposure  string            `json:"statutory_exposure"`
	RecommendedDSL     string            `json:"recommended_dsl"`
	Samples            []LeakAuditSample `json:"samples"`
	GeneratedAt        string            `json:"generated_at"`
}

// RunLeakAudit scans real sample prompts/logs and produces a DPDP Act 2023 statutory exposure assessment.
func (h *Handler) RunLeakAudit(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var body struct {
		CompanyName string   `json:"company_name"`
		Samples     []string `json:"samples"`
		RawText     string   `json:"raw_text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json payload"})
		return
	}
	inputs := body.Samples
	if len(inputs) == 0 && strings.TrimSpace(body.RawText) != "" {
		for _, ln := range strings.Split(body.RawText, "\n") {
			if t := strings.TrimSpace(ln); t != "" {
				inputs = append(inputs, t)
			}
		}
	}
	if len(inputs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "provide samples[] or raw_text"})
		return
	}
	if len(inputs) > 250 {
		inputs = inputs[:250]
	}
	company := strings.TrimSpace(body.CompanyName)
	if company == "" {
		company = "Prospective Enterprise Tenant"
	}

	breakdown := map[string]int{}
	samplesOut := make([]LeakAuditSample, 0, len(inputs))
	samplesWithLeaks := 0
	totalEntities := 0
	weightedScore := 0

	for i, s := range inputs {
		spans := detector.DetectDeterministic(s, nil)
		perSample := map[string]int{}
		var b strings.Builder
		cursor := 0
		for _, sp := range spans {
			if sp.Start < cursor || sp.End > len(s) {
				continue
			}
			b.WriteString(s[cursor:sp.Start])
			b.WriteString("[REDACTED_" + sp.EntityType + "]")
			cursor = sp.End
			perSample[sp.EntityType]++
			breakdown[sp.EntityType]++
			totalEntities++
			switch sp.EntityType {
			case "IN_AADHAAR", "IN_VID", "SECRET", "CREDIT_CARD":
				weightedScore += 25
			case "IN_PAN", "IN_ABHA", "IN_PASSPORT":
				weightedScore += 18
			default:
				weightedScore += 10
			}
		}
		b.WriteString(s[cursor:])
		if len(spans) > 0 {
			samplesWithLeaks++
		}
		samplesOut = append(samplesOut, LeakAuditSample{
			Index:      i + 1,
			LeaksFound: len(spans),
			Entities:   perSample,
			Redacted:   b.String(),
		})
	}

	if weightedScore > 100 {
		weightedScore = 100
	}
	severity := "LOW"
	exposure := "Up to ₹10 Crore (DPDP Schedule 1 procedural non-compliance)"
	if weightedScore >= 70 {
		severity = "CRITICAL"
		exposure = "Up to ₹250 Crore (DPDP Act 2023 Sec. 8(5) failure to prevent personal data breach + RBI/CERT-In penalties)"
	} else if weightedScore >= 35 {
		severity = "HIGH"
		exposure = "Up to ₹150–250 Crore (Unmasked Indian PII egress to third-party LLM processors)"
	} else if weightedScore > 0 {
		severity = "MODERATE"
		exposure = "Up to ₹50 Crore (Unconsented/unlogged cross-border PII transfer)"
	}

	entityList := make([]string, 0, len(breakdown))
	for k := range breakdown {
		entityList = append(entityList, k)
	}
	sort.Strings(entityList)
	if len(entityList) == 0 {
		entityList = []string{"IN_AADHAAR", "IN_PAN", "IN_MOBILE", "SECRET"}
	}
	recDSL, _ := json.MarshalIndent([]map[string]any{{
		"name":          company + " Auto-Generated DPDP Guardrail",
		"route_pattern": "/v1/chat/completions",
		"mode":          "essential",
		"action":        "tokenize",
		"fail_mode":     "closed",
		"entities":      entityList,
	}}, "", "  ")

	rep := LeakAuditReport{
		CompanyName:        company,
		SamplesAnalyzed:    len(inputs),
		SamplesWithLeaks:   samplesWithLeaks,
		TotalEntitiesFound: totalEntities,
		EntityBreakdown:    breakdown,
		RiskScore:          weightedScore,
		Severity:           severity,
		StatutoryExposure:  exposure,
		RecommendedDSL:     string(recDSL),
		Samples:            samplesOut,
		GeneratedAt:        time.Now().UTC().Format(time.RFC3339),
	}

	if strings.EqualFold(r.URL.Query().Get("format"), "html") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(renderLeakAuditHTML(rep)))
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func renderLeakAuditHTML(rep LeakAuditReport) string {
	var rows strings.Builder
	for k, v := range rep.EntityBreakdown {
		rows.WriteString(fmt.Sprintf("<tr><td><code>%s</code></td><td><strong>%d</strong></td><td>Unmasked Egress Blocked by Rakshak AI</td></tr>", html.EscapeString(k), v))
	}
	return fmt.Sprintf(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Rakshak AI — Executive PII Leak Exposure Audit</title>
<style>body{font-family:Inter,system-ui,sans-serif;max-width:860px;margin:32px auto;color:#0a0a0a;line-height:1.5}
.banner{border:3px solid #0a0a0a;background:#ffe500;padding:16px 20px;margin-bottom:20px;box-shadow:4px 4px 0 #0a0a0a}
.risk{color:#e0002b;font-weight:800}table{width:100%%;border-collapse:collapse;margin:16px 0}
th,td{border:2px solid #0a0a0a;padding:8px 10px;text-align:left}th{background:#f0ecdc}pre{background:#f0ecdc;border:2px solid #0a0a0a;padding:12px;overflow:auto}</style></head>
<body>
<div class="banner"><strong>EXECUTIVE PII LEAK EXPOSURE AUDIT</strong> — %s<br/>Generated: %s</div>
<h1>Risk Score: <span class="risk">%d / 100 (%s)</span></h1>
<p><strong>Statutory Exposure:</strong> %s</p>
<p>Analyzed <strong>%d</strong> sample payloads; <strong>%d</strong> contained raw Indian PII or secrets (<strong>%d</strong> total entities exposed).</p>
<h2>Detected Entity Breakdown</h2>
<table><thead><tr><th>Entity Type</th><th>Count</th><th>Remediation</th></tr></thead><tbody>%s</tbody></table>
<h2>Recommended 1-Line VPC Policy DSL</h2>
<pre>%s</pre>
</body></html>`,
		html.EscapeString(rep.CompanyName), html.EscapeString(rep.GeneratedAt),
		rep.RiskScore, html.EscapeString(rep.Severity), html.EscapeString(rep.StatutoryExposure),
		rep.SamplesAnalyzed, rep.SamplesWithLeaks, rep.TotalEntitiesFound,
		rows.String(), html.EscapeString(rep.RecommendedDSL))
}
