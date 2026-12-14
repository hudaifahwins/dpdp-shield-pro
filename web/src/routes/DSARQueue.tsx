import { useEffect, useState } from "react";
import { ExternalLink, Lock, CheckCircle2, Send } from "lucide-react";
import { toast } from "sonner";
import { api, type DownstreamProcessor, type DSARRequest } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui";

export function DSARQueue() {
  const [requests, setRequests] = useState<DSARRequest[]>([]);
  const [processors, setProcessors] = useState<DownstreamProcessor[]>([]);

  const load = () => {
    api.dsarRequests().then((d) => setRequests(d.requests || [])).catch(() => {});
    api.processors().then((d) => setProcessors(d.processors || [])).catch(() => {});
  };

  useEffect(load, []);

  async function toggleHold(r: DSARRequest) {
    const nextHold = !r.legal_hold;
    await api.patchDSAR(r.id, { status: nextHold ? "LEGAL_HOLD" : "IN_PROGRESS", legal_hold: nextHold });
    toast.success(`Legal hold ${nextHold ? "enabled" : "cleared"} for ${r.principal_id}`);
    load();
  }

  async function markResolved(r: DSARRequest) {
    await api.patchDSAR(r.id, { status: "RESOLVED" });
    toast.success(`DSAR ${r.request_type} resolved & erasure webhooks dispatched`);
    load();
  }

  async function pingProcessor(id: string) {
    const res = await api.testPingProcessor(id);
    toast.success(`${res.name}: ${res.last_ping_status}`);
    load();
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">DSAR &amp; Grievance Queue (Rule 14 · 90-Day SLA)</h1>
          <p className="text-sm text-muted-foreground">Manage Access, Erasure, Correction, and Nomination tickets with RBI/clinical Legal Hold overrides.</p>
        </div>
        <a href="/privacy-portal" target="_blank" rel="noreferrer">
          <Button variant="outline" size="sm">
            <ExternalLink className="h-3.5 w-3.5" />
            Open /privacy-portal
          </Button>
        </a>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Active Data Principal Requests ({requests.length})</CardTitle>
          <CardDescription>Approving erasure fans out HMAC-SHA256 webhooks to registered downstream processors.</CardDescription>
        </CardHeader>
        <CardContent className="overflow-x-auto p-0">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-border bg-muted/40 text-xs text-muted-foreground">
              <tr>
                <th className="px-4 py-2.5 font-medium">Principal</th>
                <th className="px-4 py-2.5 font-medium">Type</th>
                <th className="px-4 py-2.5 font-medium">Status</th>
                <th className="px-4 py-2.5 font-medium">SLA Due</th>
                <th className="px-4 py-2.5 font-medium">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {requests.map((r) => (
                <tr key={r.id} className="hover:bg-muted/30">
                  <td className="px-4 py-2.5 font-mono text-xs">{r.principal_id}</td>
                  <td className="px-4 py-2.5"><Badge variant="primary">{r.request_type}</Badge></td>
                  <td className="px-4 py-2.5">
                    <Badge variant={r.status === "RESOLVED" ? "verified" : r.legal_hold ? "warning" : "neutral"}>
                      {r.status}
                    </Badge>
                  </td>
                  <td className="px-4 py-2.5 font-mono text-xs tabular-nums">{new Date(r.sla_due_at).toLocaleDateString()}</td>
                  <td className="px-4 py-2.5">
                    <div className="flex flex-wrap gap-2">
                      <Button size="sm" variant="outline" onClick={() => toggleHold(r)}>
                        <Lock className="h-3 w-3" />
                        {r.legal_hold ? "Release Hold" : "Legal Hold"}
                      </Button>
                      {r.status !== "RESOLVED" && (
                        <Button size="sm" onClick={() => markResolved(r)}>
                          <CheckCircle2 className="h-3 w-3" />
                          Mark Resolved
                        </Button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Downstream Data Processors &amp; Erasure Webhooks ({processors.length})</CardTitle>
          <CardDescription>Signed with X-Rakshak-Signature HMAC-SHA256 headers.</CardDescription>
        </CardHeader>
        <CardContent className="divide-y divide-border p-0">
          {processors.map((p) => (
            <div key={p.id} className="flex flex-col gap-3 px-5 py-3.5 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <div className="flex items-center gap-2">
                  <span className="text-sm font-medium">{p.name}</span>
                  <Badge variant="verified">DPA Signed</Badge>
                </div>
                <div className="font-mono text-xs text-muted-foreground">{p.webhook_url} · {p.last_ping_status}</div>
              </div>
              <Button size="sm" variant="outline" onClick={() => pingProcessor(p.id)}>
                <Send className="h-3.5 w-3.5" />
                Send Test Ping
              </Button>
            </div>
          ))}
        </CardContent>
      </Card>
    </div>
  );
}
