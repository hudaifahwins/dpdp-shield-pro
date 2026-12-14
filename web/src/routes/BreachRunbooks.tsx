import { useEffect, useState } from "react";
import { toast } from "sonner";
import { api, type BreachIncident } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Input } from "@/components/ui";

function formatRemaining(iso: string): string {
  const diffMs = new Date(iso).getTime() - Date.now();
  if (diffMs <= 0) return "OVERDUE";
  const hrs = Math.floor(diffMs / 3600000);
  const mins = Math.floor((diffMs % 3600000) / 60000);
  return `${hrs}h ${mins}m remaining`;
}

export function BreachRunbooks() {
  const [incidents, setIncidents] = useState<BreachIncident[]>([]);
  const [title, setTitle] = useState("");

  const load = () => {
    api.incidents().then((d) => setIncidents(d.incidents || [])).catch(() => {});
  };
  useEffect(load, []);

  async function logIncident() {
    if (!title.trim()) return;
    await api.createIncident({
      title: title.trim(),
      severity: "HIGH",
      affected_principals_count: 1,
      exposed_pii_types: ["IN_AADHAAR"],
      mitigation_notes: "Automated circuit breaker triggered; containment initiated.",
    });
    setTitle("");
    toast.success("Incident logged — 6h CERT-In/RBI & 72h DPDP Board clocks started");
    load();
  }

  function exportDraft(inc: BreachIncident) {
    const draft = [
      `REGULATORY BREACH NOTIFICATION DRAFT — ${inc.title}`,
      `Severity: ${inc.severity} | Status: ${inc.status}`,
      `Detected At: ${inc.detected_at}`,
      `6-Hour CERT-In / RBI IT Outsourcing Deadline: ${inc.cert_in_rbi_due_at}`,
      `72-Hour DPDP Board Detailed Report Deadline: ${inc.dpdp_board_due_at}`,
      `Affected Data Principals: ${inc.affected_principals_count}`,
      `Exposed PII Categories: ${(inc.exposed_pii_types || []).join(", ")}`,
      `Mitigation Measures: ${inc.mitigation_notes}`,
    ].join("\n");
    const blob = new Blob([draft], { type: "text/plain" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `breach_draft_${inc.id.slice(0, 8)}.txt`;
    a.click();
    toast.success("Exported 6h/72h notification draft");
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight">Dual-Clock Breach Runbooks (6h CERT-In/RBI · 72h DPDP Board)</h1>
        <p className="text-sm text-muted-foreground">Rule 7 &amp; RBI IT Outsourcing statutory countdowns with 1-click regulator notification drafts.</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Trigger New Breach / Anomaly Runbook</CardTitle>
          <CardDescription>Auto-computes +6h CERT-In/RBI and +72h DPDP Board deadlines.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-3 sm:flex-row">
          <Input placeholder="Incident title (e.g., Unredacted S3 export detected in staging)" value={title} onChange={(e) => setTitle(e.target.value)} />
          <Button onClick={logIncident}>
            Start Dual-Clock Runbook
          </Button>
        </CardContent>
      </Card>

      <div className="space-y-4">
        {incidents.map((inc) => (
          <Card key={inc.id}>
            <CardContent className="p-5 space-y-4">
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                <div className="flex items-center gap-2">
                  <span className="text-sm font-semibold">{inc.title}</span>
                  <Badge variant={inc.severity === "CRITICAL" || inc.severity === "HIGH" ? "danger" : "warning"}>{inc.severity}</Badge>
                  <Badge variant="neutral">{inc.status}</Badge>
                </div>
                <Button size="sm" variant="outline" onClick={() => exportDraft(inc)}>
                  Export 6h/72h Draft
                </Button>
              </div>

              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div className="rounded border border-danger/30 bg-danger-soft/60 p-3">
                  <div className="flex items-center justify-between text-xs font-medium text-danger">
                    <span>6-Hour CERT-In / RBI Clock</span>
                    <span className="font-mono tabular-nums">{formatRemaining(inc.cert_in_rbi_due_at)}</span>
                  </div>
                  <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-background/60">
                    <div className="h-full bg-danger" style={{ width: "38%" }} />
                  </div>
                </div>
                <div className="rounded border border-warning/30 bg-warning-soft/60 p-3">
                  <div className="flex items-center justify-between text-xs font-medium text-warning">
                    <span>72-Hour DPDP Board Clock</span>
                    <span className="font-mono tabular-nums">{formatRemaining(inc.dpdp_board_due_at)}</span>
                  </div>
                  <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-background/60">
                    <div className="h-full bg-warning" style={{ width: "12%" }} />
                  </div>
                </div>
              </div>

              <p className="text-xs text-muted-foreground">{inc.mitigation_notes}</p>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}
