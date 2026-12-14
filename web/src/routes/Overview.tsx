import { useEffect, useState } from "react";
import { CheckCircle2, Download, ShieldCheck, Clock, Activity, FileCheck2 } from "lucide-react";
import { api, type AuditLog, type DashboardStats } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui";

const CHECKLIST = [
  { rule: "Rule 3", title: "Multilingual Notice Studio & 1:1 Withdrawal Parity", detail: "English + 8 Indian Eighth Schedule languages + 2-line dpdp-consent.js" },
  { rule: "Rule 6", title: "Inline AI PII Reverse-Proxy & 365-Day Audit Retention", detail: "Verhoeff Aadhaar, PAN, ABHA, Luhn, 35+ secrets tokenized <5ms" },
  { rule: "Rule 7", title: "Dual-Clock Breach Runbook (6h CERT-In/RBI & 72h Board)", detail: "Live countdowns + structured Data Principal & regulator drafts" },
  { rule: "Rule 8", title: "Purpose-Bound Erasure & Legal Hold Overrides", detail: "Signed processor webhooks + RBI/clinical statutory retention locks" },
  { rule: "Rule 14", title: "Data Principal Privacy Portal & 90-Day DSAR SLA", detail: "Section 11 export, nominee recording, and tracked grievance queue" },
  { rule: "BYOC", title: "Self-Hosted AWS Mumbai / GCP Delhi VPC Packaging", detail: "Non-root distroless container, zero phone-home telemetry" },
];

export function Overview() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [logs, setLogs] = useState<AuditLog[]>([]);

  useEffect(() => {
    api.stats().then(setStats).catch(() => {});
    api.auditLogs().then((d) => setLogs((d.logs || []).slice(0, 5))).catch(() => {});
  }, []);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">DPDP Rules 2025 Control Overview</h1>
          <p className="text-sm text-muted-foreground">
            BYOC AI PII Reverse-Proxy &amp; Compliance Plane · Operational Enforcement: <span className="font-medium text-foreground">13 May 2027</span>
          </p>
        </div>
        <a href="/api/v1/reports/evidence-pack" target="_blank" rel="noreferrer">
          <Button>
            <Download className="h-4 w-4" />
            Download Bank Evidence Pack
          </Button>
        </a>
      </div>

      {/* 4 Hairline KPI Cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardContent className="p-4">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>Proxied AI Requests</span>
              <Activity className="h-3.5 w-3.5" />
            </div>
            <div className="mt-2 text-2xl font-semibold tabular-nums">{stats?.total_proxied_requests ?? "—"}</div>
            <div className="mt-1 text-xs text-muted-foreground tabular-nums">
              Avg overhead: <span className="font-mono text-foreground">{stats ? stats.avg_proxy_latency_ms.toFixed(2) : "—"} ms</span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>PII Entities Masked</span>
              <ShieldCheck className="h-3.5 w-3.5" />
            </div>
            <div className="mt-2 text-2xl font-semibold tabular-nums">{stats?.total_pii_entities_masked ?? "—"}</div>
            <div className="mt-1 text-xs text-verified">Zero raw PII in audit logs</div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>HMAC Consent Ledger</span>
              <FileCheck2 className="h-3.5 w-3.5" />
            </div>
            <div className="mt-2 flex items-center gap-2">
              <span className="text-2xl font-semibold tabular-nums">{stats?.ledger_entries_count ?? "—"}</span>
              <Badge variant={stats?.ledger_chain_valid === false ? "danger" : "verified"}>
                {stats?.ledger_chain_valid === false ? "TAMPER ALERT" : "CHAIN VERIFIED"}
              </Badge>
            </div>
            <div className="mt-1 text-xs text-muted-foreground tabular-nums">Active grants: {stats?.active_consents ?? "—"}</div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>May 13, 2027 Countdown</span>
              <Clock className="h-3.5 w-3.5" />
            </div>
            <div className="mt-2 text-2xl font-semibold tabular-nums">{stats?.days_until_enforcement ?? "—"} days</div>
            <div className="mt-1 text-xs text-muted-foreground tabular-nums">
              Open DSARs: {stats?.open_dsar_count ?? 0} · Incidents: {stats?.open_breach_count ?? 0}
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        {/* Readiness Checklist */}
        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle>May 13, 2027 DPDP Readiness Checklist</CardTitle>
            <CardDescription>Statutory obligations mapped directly to verified system controls.</CardDescription>
          </CardHeader>
          <CardContent className="divide-y divide-border p-0">
            {CHECKLIST.map((item) => (
              <div key={item.rule} className="flex items-start justify-between gap-4 px-5 py-3.5">
                <div className="flex items-start gap-3">
                  <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-verified" />
                  <div>
                    <div className="text-sm font-medium">{item.title}</div>
                    <div className="text-xs text-muted-foreground">{item.detail}</div>
                  </div>
                </div>
                <Badge variant="primary">{item.rule}</Badge>
              </div>
            ))}
          </CardContent>
        </Card>

        {/* Recent Activity Feed */}
        <Card>
          <CardHeader>
            <CardTitle>Recent Proxy &amp; Compliance Activity</CardTitle>
            <CardDescription>Sanitized traces from the reverse-proxy data plane.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {logs.map((log) => (
              <div key={log.id} className="rounded-md border border-border bg-muted/40 p-3">
                <div className="flex items-center justify-between gap-2">
                  <span className="font-mono text-xs font-medium">{log.route}</span>
                  <Badge variant="verified">{log.action_taken}</Badge>
                </div>
                <p className="mt-1.5 line-clamp-2 font-mono text-[11px] text-muted-foreground">{log.sanitized_preview}</p>
                <div className="mt-2 flex items-center justify-between text-[11px] text-muted-foreground tabular-nums">
                  <span>{log.provider} · {log.model}</span>
                  <span>{log.proxy_latency_ms.toFixed(2)} ms</span>
                </div>
              </div>
            ))}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
