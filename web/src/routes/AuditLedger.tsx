import { useEffect, useMemo, useState } from "react";
import {
  useReactTable,
  getCoreRowModel,
  getFilteredRowModel,
  flexRender,
  createColumnHelper,
} from "@tanstack/react-table";
import { toast } from "sonner";
import { api, type AuditLog, type ConsentLedgerEntry } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Input } from "@/components/ui";

const colHelper = createColumnHelper<AuditLog>();

export function AuditLedger() {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [ledger, setLedger] = useState<ConsentLedgerEntry[]>([]);
  const [search, setSearch] = useState("");
  const [chainStatus, setChainStatus] = useState<{ valid: boolean; count: number; message: string } | null>(null);

  const loadAll = () => {
    api.auditLogs().then((d) => setLogs(d.logs || [])).catch(() => {});
    api.ledger().then((d) => setLedger(d.entries || [])).catch(() => {});
    api.verifyChain().then(setChainStatus).catch(() => {});
  };

  useEffect(loadAll, []);

  const columns = useMemo(
    () => [
      colHelper.accessor("request_id", {
        header: "Request ID",
        cell: (info) => <span className="font-mono text-xs">{info.getValue()}</span>,
      }),
      colHelper.accessor("route", {
        header: "Route",
        cell: (info) => <span className="font-mono text-xs">{info.getValue()}</span>,
      }),
      colHelper.accessor("action_taken", {
        header: "Action",
        cell: (info) => <Badge variant="verified">{info.getValue()}</Badge>,
      }),
      colHelper.accessor("proxy_latency_ms", {
        header: "Latency",
        cell: (info) => <span className="font-mono text-xs tabular-nums">{info.getValue().toFixed(2)} ms</span>,
      }),
      colHelper.accessor("legal_hold", {
        header: "Rule 6/8 Hold",
        cell: (info) => (info.getValue() ? <Badge variant="warning">LEGAL HOLD</Badge> : <Badge variant="neutral">365d</Badge>),
      }),
      colHelper.accessor("sanitized_preview", {
        header: "Sanitized Preview (Zero Raw PII)",
        cell: (info) => <span className="block max-w-md truncate font-mono text-xs text-muted-foreground">{info.getValue()}</span>,
      }),
    ],
    []
  );

  const table = useReactTable({
    data: logs,
    columns,
    state: { globalFilter: search },
    onGlobalFilterChange: setSearch,
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
  });

  async function handleVerify() {
    const res = await api.verifyChain();
    setChainStatus(res);
    if (res.valid) toast.success(`HMAC-SHA256 Chain Verified (${res.count} records)`);
    else toast.error(res.message);
  }

  async function handleSweep() {
    const res = await api.runSweep();
    toast.success(`Retention sweep complete: ${res.records_purged} purged, legal_hold preserved`);
    loadAll();
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">Audit Traces &amp; HMAC Consent Ledger</h1>
          <p className="text-sm text-muted-foreground">Rule 6 365-day immutable processing logs &amp; tamper-evident consent chain.</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onClick={handleVerify}>
            Verify HMAC Chain
          </Button>
          <Button variant="outline" size="sm" onClick={handleSweep}>
            Run Retention Sweep
          </Button>
          <a href="/api/v1/audit-logs/export.csv">
            <Button size="sm">
              Export CSV
            </Button>
          </a>
        </div>
      </div>

      {/* Audit Logs TanStack Table */}
      <Card>
        <CardHeader className="flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>AI Proxy Processing Audit Logs ({logs.length})</CardTitle>
            <CardDescription>Sanitized traces partitioned for 365-day Rule 6 retention.</CardDescription>
          </div>
          <div className="w-full sm:w-64">
            <Input placeholder="Filter route, request, preview..." value={search} onChange={(e) => setSearch(e.target.value)} />
          </div>
        </CardHeader>
        <CardContent className="overflow-x-auto p-0">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-border bg-muted/40 text-xs text-muted-foreground">
              {table.getHeaderGroups().map((hg) => (
                <tr key={hg.id}>
                  {hg.headers.map((h) => (
                    <th key={h.id} className="px-4 py-2.5 font-medium">
                      {flexRender(h.column.columnDef.header, h.getContext())}
                    </th>
                  ))}
                </tr>
              ))}
            </thead>
            <tbody className="divide-y divide-border">
              {table.getRowModel().rows.map((row) => (
                <tr key={row.id} className="hover:bg-muted/30">
                  {row.getVisibleCells().map((cell) => (
                    <td key={cell.id} className="px-4 py-2.5">
                      {flexRender(cell.column.columnDef.cell, cell.getContext())}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>

      {/* HMAC-Chained Consent Ledger (Git-Commit-Style Chain View) */}
      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <div>
            <CardTitle>Append-Only HMAC-SHA256 Consent Ledger ({ledger.length})</CardTitle>
            <CardDescription>Serialized per-tenant hash chain proving Rule 3 grant &amp; 1:1 withdrawal parity.</CardDescription>
          </div>
          <Badge variant={chainStatus?.valid === false ? "danger" : "verified"}>
            {chainStatus?.valid === false ? "CHAIN TAMPERED" : "CHAIN INTACT"}
          </Badge>
        </CardHeader>
        <CardContent className="divide-y divide-border-subtle p-0">
          {ledger.map((e) => (
            <div key={e.id} className="flex flex-col gap-2 px-4 py-3 hover:bg-muted/30 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex items-center gap-3">
                <span className="inline-flex h-6 w-10 shrink-0 items-center justify-center rounded border border-border bg-surface-recessed font-mono text-[11px] font-semibold text-primary tabular-nums">
                  #{e.seq_no}
                </span>
                <div>
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-xs font-medium text-foreground">{e.principal_id}</span>
                    <Badge variant={e.action === "GRANT" ? "verified" : "danger"}>{e.action}</Badge>
                    <span className="text-xs text-muted-foreground">{e.purpose_code}</span>
                    <span className="font-mono text-[11px] uppercase text-muted-foreground">[{e.language_code}]</span>
                  </div>
                  <div className="mt-1 font-mono text-[11px] text-muted-foreground">
                    {e.prev_hash.slice(0, 12)} → <span className="text-foreground">{e.record_hash.slice(0, 20)}…</span>
                  </div>
                </div>
              </div>
              <span className="font-mono text-[11px] text-muted-foreground tabular-nums">
                {new Date(e.created_at).toLocaleString()}
              </span>
            </div>
          ))}
        </CardContent>
      </Card>
    </div>
  );
}
