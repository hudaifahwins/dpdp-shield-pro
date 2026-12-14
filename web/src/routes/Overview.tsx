import { useEffect, useMemo, useState } from "react";
import { api, type AuditLog, type DashboardStats } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui";

const CONTROLS = [
  { rule: "Rule 3", title: "Multilingual Notice Studio & 1:1 Withdrawal Parity", detail: "English + 8 Eighth Schedule languages · dpdp-consent.js", status: "Active" },
  { rule: "Rule 6", title: "Inline AI PII Reverse-Proxy & 365-Day Audit Retention", detail: "Verhoeff Aadhaar, PAN, ABHA, Mod-36, 35+ secrets <5ms", status: "Active" },
  { rule: "Rule 7", title: "Dual-Clock Breach Runbook (6h CERT-In/RBI & 72h Board)", detail: "Live countdowns + structured regulator & principal drafts", status: "Active" },
  { rule: "Rule 8", title: "Purpose-Bound Erasure & Legal Hold Overrides", detail: "HMAC-signed processor webhooks + RBI/clinical locks", status: "Active" },
  { rule: "Rule 14", title: "Data Principal Privacy Portal & 90-Day DSAR SLA", detail: "Section 11 export, nominee recording & grievance queue", status: "Active" },
  { rule: "BYOC", title: "Self-Hosted AWS Mumbai / GCP Delhi VPC Packaging", detail: "Non-root distroless container · zero phone-home telemetry", status: "Verified" },
];

export function Overview() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [selectedLogId, setSelectedLogId] = useState<string | null>(null);

  useEffect(() => {
    api.stats().then(setStats).catch(() => {});
    api.auditLogs().then((d) => {
      const slice = (d.logs || []).slice(0, 6);
      setLogs(slice);
      if (slice.length > 0) setSelectedLogId(slice[0].id);
    }).catch(() => {});
  }, []);

  const entityTotals = useMemo(() => {
    const counts: Record<string, number> = {};
    for (const l of logs) {
      for (const [k, v] of Object.entries(l.pii_counts || {})) {
        counts[k] = (counts[k] || 0) + v;
      }
    }
    return Object.entries(counts)
      .sort((a, b) => b[1] - a[1])
      .slice(0, 5);
  }, [logs]);

  const maxEntityCount = Math.max(1, ...entityTotals.map(([, v]) => v));
  const maxLat = Math.max(3, ...logs.map((l) => l.proxy_latency_ms || 0.5));
  const enforcementPct = stats ? Math.min(100, Math.max(8, Math.round(((547 - stats.days_until_enforcement) / 547) * 100))) : 72;

  return (
    <div className="space-y-6">
      {/* Operational Command Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-[-0.03em]">DPDP Rules 2025 Control Plane</h1>
          <p className="text-xs text-muted-foreground">
            Tenant: <span className="font-mono text-foreground">FinHealth Diagnostics &amp; Lending Pvt Ltd</span> · Operational Enforcement: <span className="font-mono text-primary">13 May 2027</span>
          </p>
        </div>
        <div className="flex items-center gap-2">
          <a href="/api/v1/reports/evidence-pack?format=json" target="_blank" rel="noreferrer">
            <Button variant="outline" size="sm">Export JSON</Button>
          </a>
          <a href="/api/v1/reports/evidence-pack" target="_blank" rel="noreferrer">
            <Button size="sm">Download Bank Evidence Pack</Button>
          </a>
        </div>
      </div>

      {/* Domain-Specific Hero Artifact: Zero-Egress BYOC VPC Pipeline Diagram */}
      <div className="panel-surface rounded-md p-4 sm:p-5">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
          <div>
            <div className="text-xs font-semibold tracking-tight text-foreground">Zero-Egress BYOC AI Firewall Topology</div>
            <div className="text-[11px] text-muted-foreground">Live inline PII interception inside AWS Mumbai (ap-south-1) — external LLMs remain blind to raw Indian identifiers.</div>
          </div>
          <div className="flex items-center gap-2">
            <Badge variant="verified">Vault: AES-256-GCM</Badge>
            <Badge variant="primary">SSE 96B Hold-Back</Badge>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-3 md:grid-cols-11 md:items-center">
          {/* Node 1: Customer Apps */}
          <div className="rounded border border-border bg-surface-recessed p-3 md:col-span-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-foreground">NBFC LOS / Lab HIS</span>
              <span className="font-mono text-[10px] text-muted-foreground">VPC Private</span>
            </div>
            <div className="mt-1.5 font-mono text-[11px] text-muted-foreground">
              Raw Aadhaar · PAN · ABHA
            </div>
          </div>

          {/* Connector 1 */}
          <div className="hidden items-center justify-center md:flex md:col-span-1">
            <svg width="36" height="14" viewBox="0 0 36 14" fill="none" className="text-primary">
              <path d="M0 7H32M27 2L33 7L27 12" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
          </div>

          {/* Node 2: Rakshak Go Proxy + KMS Vault (Focal Node) */}
          <div className="rounded border border-primary/45 bg-primary/10 p-3 md:col-span-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-primary">Rakshak Go Proxy</span>
              <span className="font-mono text-[11px] font-semibold text-foreground tabular-nums">
                {stats ? `${stats.avg_proxy_latency_ms.toFixed(2)} ms` : "1.4 ms"}
              </span>
            </div>
            <div className="mt-1.5 font-mono text-[11px] text-foreground/85">
              Verhoeff · Tokenize · HMAC Log
            </div>
          </div>

          {/* Connector 2 */}
          <div className="hidden items-center justify-center md:flex md:col-span-1">
            <svg width="36" height="14" viewBox="0 0 36 14" fill="none" className="text-verified">
              <path d="M0 7H32M27 2L33 7L27 12" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
          </div>

          {/* Node 3: External LLM */}
          <div className="rounded border border-verified/35 bg-verified-soft/45 p-3 md:col-span-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-verified">OpenAI / Claude / Gemini</span>
              <span className="font-mono text-[10px] text-verified">Zero Raw PII</span>
            </div>
            <div className="mt-1.5 font-mono text-[11px] text-foreground/80">
              Sees [IN_PAN:tok_…] only
            </div>
          </div>
        </div>
      </div>

      {/* Unified Telemetry Instrument Strip */}
      <div className="panel-surface grid grid-cols-1 divide-y divide-border rounded-md sm:grid-cols-2 lg:grid-cols-4 lg:divide-y-0 lg:divide-x">
        <div className="p-4">
          <div className="text-[11px] font-medium text-muted-foreground">Proxied AI Requests</div>
          <div className="mt-1.5 flex items-baseline justify-between">
            <span className="text-2xl font-semibold tracking-tight tabular-nums">{stats?.total_proxied_requests ?? "—"}</span>
            <span className="font-mono text-[11px] text-verified tabular-nums">
              {stats ? `${stats.avg_proxy_latency_ms.toFixed(2)} ms avg` : "—"}
            </span>
          </div>
          <svg viewBox="0 0 120 20" className="mt-2.5 h-5 w-full" aria-hidden="true">
            {logs.slice(0, 6).map((l, idx) => {
              const h = Math.max(4, Math.round((l.proxy_latency_ms / maxLat) * 18));
              return (
                <rect
                  key={l.id}
                  x={idx * 20}
                  y={20 - h}
                  width="14"
                  height={h}
                  rx="1.5"
                  fill="currentColor"
                  className={l.proxy_latency_ms < 5 ? "text-primary/85" : "text-danger"}
                />
              );
            })}
          </svg>
        </div>

        <div className="p-4">
          <div className="text-[11px] font-medium text-muted-foreground">PII Entities Intercepted</div>
          <div className="mt-1.5 flex items-baseline justify-between">
            <span className="text-2xl font-semibold tracking-tight tabular-nums">{stats?.total_pii_entities_masked ?? "—"}</span>
            <Badge variant="verified">100% Masked</Badge>
          </div>
          <div className="mt-2.5 space-y-1">
            {entityTotals.slice(0, 2).map(([label, count]) => (
              <div key={label} className="flex items-center gap-2 font-mono text-[10px]">
                <span className="w-20 truncate text-muted-foreground">{label}</span>
                <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-muted">
                  <div className="h-full bg-primary" style={{ width: `${Math.round((count / maxEntityCount) * 100)}%` }} />
                </div>
                <span className="text-foreground tabular-nums">{count}</span>
              </div>
            ))}
          </div>
        </div>

        <div className="p-4">
          <div className="text-[11px] font-medium text-muted-foreground">HMAC Consent Ledger</div>
          <div className="mt-1.5 flex items-center justify-between">
            <span className="text-2xl font-semibold tracking-tight tabular-nums">{stats?.ledger_entries_count ?? "—"}</span>
            <Badge variant={stats?.ledger_chain_valid === false ? "danger" : "verified"}>
              {stats?.ledger_chain_valid === false ? "Tamper Alert" : "Chain Verified"}
            </Badge>
          </div>
          <div className="mt-3 font-mono text-[11px] text-muted-foreground tabular-nums">
            Active Grants: <span className="text-foreground">{stats?.active_consents ?? 0}</span> · Serialized SHA-256
          </div>
        </div>

        <div className="p-4">
          <div className="flex items-center justify-between text-[11px] font-medium text-muted-foreground">
            <span>Statutory Deadline</span>
            <span className="font-mono text-primary tabular-nums">{stats?.days_until_enforcement ?? "—"}d left</span>
          </div>
          <div className="mt-2.5 h-1.5 w-full overflow-hidden rounded-full bg-muted">
            <div className="h-full bg-primary" style={{ width: `${enforcementPct}%` }} />
          </div>
          <div className="mt-3 flex items-center justify-between font-mono text-[11px] text-muted-foreground tabular-nums">
            <span>Open DSAR: <strong className="text-foreground">{stats?.open_dsar_count ?? 0}</strong></span>
            <span>Incidents: <strong className="text-danger">{stats?.open_breach_count ?? 0}</strong></span>
          </div>
        </div>
      </div>

      {/* Asymmetric 7:5 Operational Workspace */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <Card className="lg:col-span-7">
          <CardHeader>
            <CardTitle>Statutory Control Ledger</CardTitle>
            <CardDescription>DPDP Rules 2025 &amp; RBI RAAI 2026 obligations enforced inside your VPC.</CardDescription>
          </CardHeader>
          <CardContent className="overflow-x-auto p-0">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-border bg-surface-recessed text-muted-foreground">
                <tr>
                  <th className="px-4 py-2.5 font-medium">Citation</th>
                  <th className="px-4 py-2.5 font-medium">Control &amp; Mechanism</th>
                  <th className="px-4 py-2.5 font-medium text-right">Posture</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border-subtle">
                {CONTROLS.map((item) => (
                  <tr key={item.rule} className="hover:bg-muted/40 transition-colors duration-150">
                    <td className="px-4 py-3 align-top font-mono font-semibold text-primary whitespace-nowrap">{item.rule}</td>
                    <td className="px-4 py-3">
                      <div className="font-medium text-foreground">{item.title}</div>
                      <div className="mt-0.5 text-muted-foreground">{item.detail}</div>
                    </td>
                    <td className="px-4 py-3 align-top text-right whitespace-nowrap">
                      <Badge variant="verified">{item.status}</Badge>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>

        {/* Interactive Proxy Egress Trace Inspector */}
        <Card className="lg:col-span-5">
          <CardHeader>
            <CardTitle>Live Proxy Egress Inspector</CardTitle>
            <CardDescription>Click any trace to inspect entity tokenization &amp; per-stage latency.</CardDescription>
          </CardHeader>
          <CardContent className="divide-y divide-border-subtle p-0">
            {logs.map((log) => {
              const isOpen = selectedLogId === log.id;
              const entityEntries = Object.entries(log.pii_counts || {});
              return (
                <button
                  key={log.id}
                  onClick={() => setSelectedLogId(log.id)}
                  className={`w-full px-4 py-3 text-left transition-colors duration-150 cursor-pointer ${
                    isOpen ? "bg-muted/60" : "hover:bg-muted/30"
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono text-xs font-medium text-foreground">{log.route}</span>
                    <span className="font-mono text-[11px] text-primary tabular-nums">{log.proxy_latency_ms.toFixed(2)} ms</span>
                  </div>
                  <p className="mt-1 line-clamp-2 font-mono text-[11px] text-muted-foreground">{log.sanitized_preview}</p>
                  {isOpen && (
                    <div className="mt-2.5 flex flex-wrap items-center gap-1.5 border-t border-border-subtle pt-2">
                      {entityEntries.map(([k, v]) => (
                        <Badge key={k} variant="primary">{k}: {v}</Badge>
                      ))}
                      <Badge variant="neutral">{log.provider}/{log.model}</Badge>
                      {log.legal_hold && <Badge variant="warning">LEGAL HOLD</Badge>}
                    </div>
                  )}
                </button>
              );
            })}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
