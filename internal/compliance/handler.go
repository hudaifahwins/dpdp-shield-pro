package compliance

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rakshak-ai/rakshak-dpdp/internal/auth"
	"github.com/rakshak-ai/rakshak-dpdp/internal/config"
	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
	"github.com/rakshak-ai/rakshak-dpdp/internal/nerclient"
	"github.com/rakshak-ai/rakshak-dpdp/internal/policy"
	"github.com/rakshak-ai/rakshak-dpdp/internal/reports"
)

type Handler struct {
	Cfg   *config.Config
	Store *db.Store
	Auth  *auth.Authenticator
	NER   *nerclient.Client
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	stats, err := h.Store.GetDashboardStats(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *Handler) ListNotices(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	notices, err := h.Store.ListNotices(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notices": notices})
}

func (h *Handler) CreateNotice(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var req db.ConsentNotice
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	req.ID = uuid.NewString()
	req.TenantID = p.TenantID
	req.Active = true
	if req.Version <= 0 {
		req.Version = 1
	}
	if err := h.Store.CreateNotice(r.Context(), req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (h *Handler) RecordConsent(w http.ResponseWriter, r *http.Request, p auth.Principal, action string) {
	var req db.ConsentLedgerEntry
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if req.PrincipalID == "" || req.PurposeCode == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "principal_id and purpose_code are required"})
		return
	}
	req.TenantID = p.TenantID
	req.Action = action
	if req.NoticeVersion <= 0 {
		req.NoticeVersion = 1
	}
	entry, err := h.Store.AppendConsent(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if action == "WITHDRAW" {
		DispatchProcessorWebhooks(r.Context(), h.Store, []byte(h.Cfg.HMACSecret), p.TenantID, "CONSENT_WITHDRAWN", req.PrincipalID, req.PurposeCode)
	}
	writeJSON(w, http.StatusCreated, entry)
}

func (h *Handler) ListLedger(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	entries, err := h.Store.ListConsentLedger(r.Context(), p.TenantID, 200)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func (h *Handler) VerifyChain(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	valid, count, msg, err := h.Store.VerifyLedgerChain(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"valid":   valid,
		"count":   count,
		"message": msg,
	})
}

func (h *Handler) PrincipalSummary(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := chi.URLParam(r, "id")
	sum, err := h.Store.GetPrincipalSummary(r.Context(), p.TenantID, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (h *Handler) ListPolicies(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	pols, err := h.Store.ListPolicies(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"policies": pols})
}

func (h *Handler) SavePolicy(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	pols, err := policy.ParseDSL(string(body))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	for i := range pols {
		pols[i].TenantID = p.TenantID
		pols[i].Active = true
		if err := h.Store.UpsertPolicy(r.Context(), pols[i]); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": len(pols), "policies": pols})
}

func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	logs, err := h.Store.ListAuditLogs(r.Context(), p.TenantID, 200)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"logs": logs})
}

func sanitizeCSVCell(s string) string {
	if len(s) > 0 {
		switch s[0] {
		case '=', '+', '-', '@', '\t', '\r':
			return "'" + s
		}
	}
	return s
}

func (h *Handler) ExportAuditCSV(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	logs, err := h.Store.ListAuditLogs(r.Context(), p.TenantID, 1000)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="rakshak_rule6_audit_logs.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"request_id", "principal_id", "route", "provider", "model", "action_taken", "proxy_latency_ms", "legal_hold", "retain_until", "created_at"})
	for _, l := range logs {
		_ = cw.Write([]string{
			sanitizeCSVCell(l.RequestID), sanitizeCSVCell(l.PrincipalID), sanitizeCSVCell(l.Route),
			sanitizeCSVCell(l.Provider), sanitizeCSVCell(l.Model), sanitizeCSVCell(l.ActionTaken),
			fmt.Sprintf("%.2f", l.ProxyLatencyMs), fmt.Sprintf("%v", l.LegalHold),
			l.RetainUntil.Format(time.RFC3339), l.CreatedAt.Format(time.RFC3339),
		})
	}
	cw.Flush()
}

func (h *Handler) RunRetentionSweep(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	warned, purged, err := h.Store.RunRetentionSweep(r.Context(), p.TenantID, h.Cfg.RetentionNoticeDays)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"warnings_marked": warned,
		"records_purged":  purged,
		"legal_hold_kept": true,
	})
}

func (h *Handler) CreateDSAR(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var req db.DSARRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if req.PrincipalID == "" || req.RequestType == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "principal_id and request_type required"})
		return
	}
	req.ID = uuid.NewString()
	req.TenantID = p.TenantID
	req.Status = "OPEN"
	if err := h.Store.CreateDSARRequest(r.Context(), req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (h *Handler) ListDSAR(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	reqs, err := h.Store.ListDSARRequests(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": reqs})
}

func (h *Handler) PatchDSAR(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := chi.URLParam(r, "id")
	var body struct {
		Status    string `json:"status"`
		LegalHold *bool  `json:"legal_hold"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if body.Status == "" {
		body.Status = "IN_PROGRESS"
	}
	if err := h.Store.UpdateDSARRequest(r.Context(), p.TenantID, id, body.Status, body.LegalHold); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if body.Status == "WEBHOOKS_DISPATCHED" || body.Status == "RESOLVED" {
		DispatchProcessorWebhooks(r.Context(), h.Store, []byte(h.Cfg.HMACSecret), p.TenantID, "DSAR_ERASURE_APPROVED", id, "")
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": body.Status, "legal_hold": body.LegalHold})
}

func (h *Handler) ListProcessors(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	procs, err := h.Store.ListProcessors(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"processors": procs})
}

func (h *Handler) TestPingProcessor(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := chi.URLParam(r, "id")
	procs, err := h.Store.ListProcessors(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	for _, proc := range procs {
		if proc.ID == id {
			payload, _ := json.Marshal(map[string]any{
				"event":     "RAKSHAK_TEST_PING",
				"tenant_id": p.TenantID,
				"processor": proc.Name,
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			})
			status, _, err := SendSignedWebhook(r.Context(), proc.WebhookURL, []byte(h.Cfg.HMACSecret), payload)
			now := time.Now().UTC()
			proc.LastPingStatus = status
			proc.LastPingAt = &now
			_ = h.Store.UpsertProcessor(r.Context(), proc)
			if err != nil && !IsSafeWebhookURL(proc.WebhookURL) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "processor": proc})
				return
			}
			writeJSON(w, http.StatusOK, proc)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "processor not found"})
}

func (h *Handler) ListIncidents(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	incs, err := h.Store.ListBreachIncidents(r.Context(), p.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"incidents": incs})
}

func (h *Handler) CreateIncident(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var req db.BreachIncident
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if req.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title required"})
		return
	}
	if req.Severity == "" {
		req.Severity = "HIGH"
	}
	req.ID = uuid.NewString()
	req.TenantID = p.TenantID
	if err := h.Store.CreateBreachIncident(r.Context(), req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (h *Handler) PatchIncident(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := chi.URLParam(r, "id")
	var body struct {
		Status          string `json:"status"`
		MitigationNotes string `json:"mitigation_notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if err := h.Store.UpdateBreachIncident(r.Context(), p.TenantID, id, body.Status, body.MitigationNotes); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": body.Status})
}

func (h *Handler) EvidencePack(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	stats, _ := h.Store.GetDashboardStats(r.Context(), p.TenantID)
	pols, _ := h.Store.ListPolicies(r.Context(), p.TenantID)
	notices, _ := h.Store.ListNotices(r.Context(), p.TenantID)
	procs, _ := h.Store.ListProcessors(r.Context(), p.TenantID)
	incs, _ := h.Store.ListBreachIncidents(r.Context(), p.TenantID)

	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "json" {
		w.Header().Set("Content-Disposition", `attachment; filename="rakshak_evidence_pack.json"`)
		writeJSON(w, http.StatusOK, map[string]any{
			"generated_at": time.Now().UTC().Format(time.RFC3339),
			"tenant_id":    p.TenantID,
			"stats":        stats,
			"policies":     pols,
			"notices":      notices,
			"processors":   procs,
			"incidents":    incs,
		})
		return
	}

	html := reports.RenderEvidencePackHTML(p.TenantID, stats, pols, notices, procs, incs)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(html))
}

func (h *Handler) RedactDocument(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	r.Body = http.MaxBytesReader(w, r.Body, 15<<20)
	resp, err := h.NER.ForwardRaw(r.Context(), "/v1/documents/redact", r.Header.Get("Content-Type"), r.Body)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "Python ML/OCR sidecar unreachable: " + err.Error(),
		})
		return
	}
	defer resp.Body.Close()
	for k, vals := range resp.Header {
		for _, val := range vals {
			w.Header().Add(k, val)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
