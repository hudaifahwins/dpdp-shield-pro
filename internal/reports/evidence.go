package reports

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
)

// RenderEvidencePackHTML generates a print-ready A4 Bank InfoSec & Auditor Evidence Pack dossier.
func RenderEvidencePackHTML(
	tenantID string,
	stats db.DashboardStats,
	policies []db.ProxyPolicy,
	notices []db.ConsentNotice,
	processors []db.DownstreamProcessor,
	incidents []db.BreachIncident,
) string {
	var polRows strings.Builder
	for _, p := range policies {
		polRows.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>v%d</td></tr>",
			html.EscapeString(p.Name), html.EscapeString(p.RoutePattern), html.EscapeString(p.Mode), html.EscapeString(p.Action), p.Version))
	}

	var procRows strings.Builder
	for _, pr := range processors {
		procRows.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%v</td><td>%s</td></tr>",
			html.EscapeString(pr.Name), html.EscapeString(pr.Category), pr.DPASigned, html.EscapeString(pr.LastPingStatus)))
	}

	chainStatus := "VERIFIED (HMAC-SHA256)"
	if !stats.LedgerChainValid {
		chainStatus = "TAMPER_ALERT"
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8" />
<title>Rakshak AI — Bank InfoSec &amp; DPDP Rules 2025 Evidence Pack</title>
<style>
  body { font-family: Archivo, Inter, system-ui, sans-serif; color: #0a0a0a; background: #fffdf6; margin: 32px auto; max-width: 900px; line-height: 1.5; padding: 0 20px; }
  h1, h2 { color: #0a0a0a; text-transform: uppercase; letter-spacing: 0.02em; margin-bottom: 6px; }
  h1 { border-bottom: 4px solid #0a0a0a; padding-bottom: 10px; }
  .meta { color: #55524a; font-family: "Space Mono", ui-monospace, monospace; font-size: 12px; margin-bottom: 24px; }
  .grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; margin-bottom: 24px; }
  .card { border: 3px solid #0a0a0a; border-radius: 0; padding: 12px; background: #ffffff; box-shadow: 4px 4px 0 #0a0a0a; }
  .label { font-family: "Space Mono", ui-monospace, monospace; font-size: 11px; font-weight: 700; text-transform: uppercase; color: #55524a; }
  .val { font-size: 20px; font-weight: 800; margin-top: 6px; }
  table { width: 100%%; border-collapse: collapse; margin: 12px 0 24px; font-size: 13px; border: 3px solid #0a0a0a; }
  th, td { border: 2px solid #0a0a0a; padding: 8px 10px; text-align: left; }
  th { background: #f0ecdc; font-family: "Space Mono", ui-monospace, monospace; text-transform: uppercase; font-size: 11px; }
  .badge { display: inline-block; padding: 2px 8px; border: 2px solid #0a0a0a; font-family: "Space Mono", ui-monospace, monospace; font-size: 11px; font-weight: 700; background: #ffe500; color: #0a0a0a; }
  @media print { body { margin: 12px; background: #ffffff; } }
</style>
</head>
<body>
  <h1>Rakshak AI — CTO &amp; Bank InfoSec Evidence Pack</h1>
  <div class="meta">Tenant: <code>%s</code> &middot; Generated: %s &middot; Statutory Target: India DPDP Rules 2025 (13 May 2027) &amp; RBI RAAI/MRM 2026</div>

  <div class="grid">
    <div class="card"><div class="label">HMAC Ledger Chain</div><div class="val"><span class="badge">%s</span></div></div>
    <div class="card"><div class="label">Ledger Entries</div><div class="val">%d</div></div>
    <div class="card"><div class="label">Proxied AI Requests</div><div class="val">%d</div></div>
    <div class="card"><div class="label">PII Entities Masked</div><div class="val">%d</div></div>
  </div>

  <h2>1. Active AI PII Reverse-Proxy Policies (DPDP Rule 6 &amp; RBI RAAI)</h2>
  <table><thead><tr><th>Policy</th><th>Route</th><th>Mode</th><th>Action</th><th>Version</th></tr></thead><tbody>%s</tbody></table>

  <h2>2. Rule 3 Multilingual Consent Notices</h2>
  <p>%d active purpose-bound notice templates registered with English + 8 Indian Eighth Schedule languages pre-seeded.</p>

  <h2>3. Downstream Data Processors &amp; Erasure Webhooks (DPDP Rule 8)</h2>
  <table><thead><tr><th>Processor</th><th>Category</th><th>DPA Signed</th><th>Last Ping</th></tr></thead><tbody>%s</tbody></table>

  <h2>4. Breach Readiness (6h CERT-In/RBI &amp; 72h DPDP Board)</h2>
  <p>Tracked incidents: %d. Dual-clock escalation runbooks and 365-day immutable Rule 6 audit retention active.</p>
</body>
</html>`,
		html.EscapeString(tenantID),
		time.Now().UTC().Format(time.RFC3339),
		chainStatus,
		stats.LedgerEntriesCount,
		stats.TotalProxiedRequests,
		stats.TotalPIIEntitiesMasked,
		polRows.String(),
		len(notices),
		procRows.String(),
		len(incidents),
	)
}
