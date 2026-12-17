import { useEffect, useState } from "react";
import { toast } from "sonner";
import { api, DownstreamProcessor } from "@/lib/api";
import { Badge, Button, Card, Input, Select } from "@/components/ui";

const DEFAULT_SAMPLES = [
  "NBFC Underwriting: Approve Rs 8.5L loan for Priya Nair, PAN ABCPD1234F, Aadhaar 4991 1866 5246, mobile +91 9876543210, UPI priya.nair@okhdfcbank.",
  "Diagnostic Summary: Patient ABHA 12-3456-7890-1234 (ramesh.k@abdm) HbA1c 7.4%. Send PDF to ramesh.kumar@apollo-labs.in.",
  "DevOps Prompt: Debug query failing with postgres://admin:Sup3rS3cret!@10.0.4.12:5432/prod and OpenAI key sk-proj-9a8b7c6d5e4f3a2b1c0d9e8f7a6b.",
].join("\n");

export function AccessScanner() {
  const [company, setCompany] = useState("Kaveri Credit NBFC Pvt Ltd");
  const [rawText, setRawText] = useState(DEFAULT_SAMPLES);
  const [scanning, setScanning] = useState(false);
  const [audit, setAudit] = useState<Awaited<ReturnType<typeof api.runLeakAudit>> | null>(null);

  const [keys, setKeys] = useState<Array<{ id: string; name: string; key_prefix: string; scopes: string[]; rate_limit_rpm: number; revoked_at?: string; created_at: string }>>([]);
  const [keyName, setKeyName] = useState("prod-llm-gateway");
  const [keyRole, setKeyRole] = useState("engineer");
  const [keyRpm, setKeyRpm] = useState("600");
  const [mintedSecret, setMintedSecret] = useState<string | null>(null);

  const [procs, setProcs] = useState<DownstreamProcessor[]>([]);
  const [procName, setProcName] = useState("");
  const [procCat, setProcCat] = useState("CRM / Erasure Webhook");
  const [procUrl, setProcUrl] = useState("");

  const loadAll = async () => {
    try {
      const [k, p] = await Promise.all([api.apiKeys(), api.processors()]);
      setKeys(k.api_keys || []);
      setProcs(p.processors || []);
    } catch {
      // handled silently on first load
    }
  };

  useEffect(() => {
    void loadAll();
    void runAudit();
  }, []);

  const runAudit = async () => {
    setScanning(true);
    try {
      const res = await api.runLeakAudit({ company_name: company, raw_text: rawText });
      setAudit(res);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Leak audit failed");
    } finally {
      setScanning(false);
    }
  };

  const downloadHtmlReport = async () => {
    try {
      const savedKey = window.localStorage.getItem("rakshak_api_key");
      const headers: Record<string, string> = { "Content-Type": "application/json" };
      if (savedKey) headers["Authorization"] = `Bearer ${savedKey}`;
      const res = await fetch("/api/v1/scanner/audit?format=html", {
        method: "POST",
        headers,
        body: JSON.stringify({ company_name: company, raw_text: rawText }),
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const html = await res.text();
      const blob = new Blob([html], { type: "text/html" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = "rakshak_dpdp_leak_audit.html";
      a.click();
      URL.revokeObjectURL(url);
      toast.success("Downloaded Executive PII Leak Audit Report");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Download failed");
    }
  };

  const handleMintKey = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await api.createApiKey({
        name: keyName,
        role: keyRole,
        rate_limit_rpm: Number(keyRpm) || 600,
      });
      setMintedSecret(res.secret_key);
      toast.success("Minted new scoped API key — copy it now");
      void loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to mint API key");
    }
  };

  const handleRevokeKey = async (id: string) => {
    try {
      await api.revokeApiKey(id);
      toast.success("API key revoked immediately");
      void loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Revoke failed");
    }
  };

  const handleAddProcessor = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await api.createProcessor({
        name: procName,
        category: procCat,
        webhook_url: procUrl,
        dpa_signed: true,
      });
      setProcName("");
      setProcUrl("");
      toast.success("Registered downstream erasure webhook");
      void loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "SSRF or validation error");
    }
  };

  const handleDeleteProcessor = async (id: string) => {
    try {
      await api.deleteProcessor(id);
      toast.success("Processor removed");
      void loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Delete failed");
    }
  };

  const handlePingProcessor = async (id: string) => {
    try {
      const updated = await api.testPingProcessor(id);
      toast.info(`Ping result: ${updated.last_ping_status}`);
      void loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Ping failed");
    }
  };

  return (
    <div className="mx-auto max-w-[1240px] px-5 py-10 space-y-10">
      {/* Header */}
      <div className="border-b-[3px] border-border pb-5 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <div className="font-mono text-xs font-bold uppercase tracking-[0.06em] text-primary">
            PRE-DEPLOYMENT AUDIT · RBAC ACCESS · WEBHOOKS
          </div>
          <h1 className="mt-2 font-display text-[40px] leading-[1.08] text-foreground sm:text-[52px]">
            PROVE EXPOSURE. <span className="hl-yellow">LOCK DOWN VPC.</span>
          </h1>
        </div>
        <div className="flex flex-wrap gap-3">
          <a href="/metrics" target="_blank" rel="noreferrer">
            <Button variant="outline" size="sm">PROMETHEUS /METRICS</Button>
          </a>
          <a href="/readyz" target="_blank" rel="noreferrer">
            <Button variant="outline" size="sm">K8S /READYZ</Button>
          </a>
        </div>
      </div>

      {/* 1. Live DPDP PII Leak Exposure Scanner */}
      <Card>
        <div className="flex flex-wrap items-center justify-between gap-4 border-b-[3px] border-border pb-4 mb-5">
          <div>
            <div className="font-mono text-xs font-bold uppercase text-primary">01 // INSTANT STATUTORY RISK CALCULATOR</div>
            <h2 className="font-display text-2xl text-foreground mt-1">PII LEAK EXPOSURE AUDIT (DPDP ACT 2023)</h2>
          </div>
          <div className="flex flex-wrap gap-3">
            <Button onClick={runAudit} disabled={scanning}>
              {scanning ? "SCANNING..." : "RUN LEAK AUDIT"}
            </Button>
            <Button variant="outline" onClick={downloadHtmlReport}>
              DOWNLOAD BOARD REPORT
            </Button>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <div className="lg:col-span-6 space-y-3">
            <label className="block font-mono text-xs font-bold uppercase text-foreground">
              ORGANIZATION NAME
              <Input value={company} onChange={(e) => setCompany(e.target.value)} className="mt-1" />
            </label>
            <label className="block font-mono text-xs font-bold uppercase text-foreground">
              PASTE REAL LLM PROMPTS / LOG LINES (1 PER LINE)
              <textarea
                rows={7}
                value={rawText}
                onChange={(e) => setRawText(e.target.value)}
                className="mt-1 w-full border-[3px] border-border bg-muted p-3 font-mono text-xs text-foreground focus:outline-none focus:border-primary"
              />
            </label>
          </div>

          <div className="lg:col-span-6 space-y-4">
            {audit && (
              <>
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                  <div className="border-[3px] border-border bg-muted p-3">
                    <div className="font-mono text-[11px] font-bold uppercase text-muted-foreground">RISK SCORE</div>
                    <div className="font-display text-3xl text-primary tabular-nums">{audit.risk_score}/100</div>
                    <Badge variant={audit.severity === "CRITICAL" || audit.severity === "HIGH" ? "danger" : "warning"}>
                      {audit.severity}
                    </Badge>
                  </div>
                  <div className="border-[3px] border-border bg-muted p-3">
                    <div className="font-mono text-[11px] font-bold uppercase text-muted-foreground">LEAKING SAMPLES</div>
                    <div className="font-display text-3xl text-foreground tabular-nums">
                      {audit.samples_with_leaks}/{audit.samples_analyzed}
                    </div>
                  </div>
                  <div className="border-[3px] border-border bg-muted p-3">
                    <div className="font-mono text-[11px] font-bold uppercase text-muted-foreground">PII / SECRETS</div>
                    <div className="font-display text-3xl text-foreground tabular-nums">{audit.total_entities_found}</div>
                  </div>
                </div>

                <div className="border-[3px] border-border bg-secondary text-secondary-foreground p-3 font-mono text-xs font-bold">
                  STATUTORY EXPOSURE: {audit.statutory_exposure}
                </div>

                <div className="flex flex-wrap gap-2">
                  {Object.entries(audit.entity_breakdown || {}).map(([k, v]) => (
                    <Badge key={k} variant="danger">{k}: {v}</Badge>
                  ))}
                </div>

                <div className="border-[3px] border-border bg-card p-3 space-y-2 max-h-48 overflow-auto">
                  <div className="font-mono text-[11px] font-bold uppercase text-muted-foreground">REDACTED OUTPUT PREVIEW</div>
                  {audit.samples.map((s) => (
                    <div key={s.index} className="font-mono text-xs text-foreground border-b border-border-subtle pb-1.5 break-words">
                      <span className="font-bold text-primary">#{s.index}</span> {s.redacted}
                    </div>
                  ))}
                </div>
              </>
            )}
          </div>
        </div>
      </Card>

      {/* 2. Scoped RBAC API Keys */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <Card className="lg:col-span-6 space-y-4">
          <div className="border-b-[3px] border-border pb-3">
            <div className="font-mono text-xs font-bold uppercase text-primary">02 // TENANT RBAC ACCESS CONTROL</div>
            <h2 className="font-display text-2xl text-foreground mt-1">SCOPED API KEYS</h2>
          </div>

          <form onSubmit={handleMintKey} className="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end">
            <div className="sm:col-span-5">
              <label className="font-mono text-[11px] font-bold uppercase">KEY NAME</label>
              <Input value={keyName} onChange={(e) => setKeyName(e.target.value)} required />
            </div>
            <div className="sm:col-span-4">
              <label className="font-mono text-[11px] font-bold uppercase">RBAC ROLE</label>
              <Select value={keyRole} onChange={(e) => setKeyRole(e.target.value)}>
                <option value="engineer">engineer</option>
                <option value="dpo">dpo</option>
                <option value="auditor">auditor</option>
                <option value="owner">owner</option>
              </Select>
            </div>
            <div className="sm:col-span-3">
              <label className="font-mono text-[11px] font-bold uppercase">RPM LIMIT</label>
              <Input value={keyRpm} onChange={(e) => setKeyRpm(e.target.value)} />
            </div>
            <div className="sm:col-span-12">
              <Button type="submit" size="sm">MINT SCOPED API KEY</Button>
            </div>
          </form>

          {mintedSecret && (
            <div className="border-[3px] border-border bg-secondary text-secondary-foreground p-3 space-y-2">
              <div className="font-mono text-xs font-bold uppercase">COPY SECRET NOW (SHOWN ONCE):</div>
              <div className="font-mono text-xs break-all bg-card text-foreground p-2 border-2 border-border">
                {mintedSecret}
              </div>
              <Button
                size="sm"
                variant="outline"
                onClick={() => {
                  void navigator.clipboard.writeText(mintedSecret);
                  toast.success("Copied secret key");
                }}
              >
                COPY TO CLIPBOARD
              </Button>
            </div>
          )}

          <div className="divide-y-[2px] border-[3px] border-border">
            {keys.length === 0 ? (
              <div className="p-3 font-mono text-xs text-muted-foreground">No minted API keys yet (using bootstrap admin key).</div>
            ) : (
              keys.map((k) => (
                <div key={k.id} className="p-3 flex items-center justify-between gap-2 bg-card">
                  <div>
                    <div className="font-mono text-xs font-bold text-foreground">
                      {k.name} <span className="text-muted-foreground">({k.key_prefix}...)</span>
                    </div>
                    <div className="font-mono text-[11px] text-muted-foreground">
                      {k.scopes.join(" · ")} · {k.rate_limit_rpm} RPM
                    </div>
                  </div>
                  {k.revoked_at ? (
                    <Badge variant="danger">REVOKED</Badge>
                  ) : (
                    <Button size="sm" variant="outline" onClick={() => handleRevokeKey(k.id)}>
                      REVOKE
                    </Button>
                  )}
                </div>
              ))
            )}
          </div>
        </Card>

        {/* 3. Downstream Erasure Webhooks (SSRF-Protected) */}
        <Card className="lg:col-span-6 space-y-4">
          <div className="border-b-[3px] border-border pb-3">
            <div className="font-mono text-xs font-bold uppercase text-primary">03 // RULE 8 ERASURE FAN-OUT (SSRF-GUARDED)</div>
            <h2 className="font-display text-2xl text-foreground mt-1">DOWNSTREAM PROCESSORS</h2>
          </div>

          <form onSubmit={handleAddProcessor} className="space-y-3">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="font-mono text-[11px] font-bold uppercase">PROCESSOR NAME</label>
                <Input placeholder="e.g. Salesforce CRM" value={procName} onChange={(e) => setProcName(e.target.value)} required />
              </div>
              <div>
                <label className="font-mono text-[11px] font-bold uppercase">CATEGORY</label>
                <Input value={procCat} onChange={(e) => setProcCat(e.target.value)} />
              </div>
            </div>
            <div>
              <label className="font-mono text-[11px] font-bold uppercase">PUBLIC HTTPS WEBHOOK URL (PRIVATE/LOOPBACK BLOCKED)</label>
              <Input
                placeholder="https://api.yourcrm.com/webhooks/dpdp-erasure"
                value={procUrl}
                onChange={(e) => setProcUrl(e.target.value)}
                required
              />
            </div>
            <Button type="submit" size="sm">REGISTER WEBHOOK</Button>
          </form>

          <div className="divide-y-[2px] border-[3px] border-border">
            {procs.map((pr) => (
              <div key={pr.id} className="p-3 flex flex-col sm:flex-row sm:items-center justify-between gap-2 bg-card">
                <div className="min-w-0">
                  <div className="font-mono text-xs font-bold text-foreground truncate">{pr.name}</div>
                  <div className="font-mono text-[11px] text-muted-foreground truncate">{pr.webhook_url}</div>
                  <div className="font-mono text-[11px] text-primary mt-0.5">STATUS: {pr.last_ping_status}</div>
                </div>
                <div className="flex gap-2 shrink-0">
                  <Button size="sm" variant="outline" onClick={() => handlePingProcessor(pr.id)}>PING</Button>
                  <Button size="sm" variant="danger" onClick={() => handleDeleteProcessor(pr.id)}>DEL</Button>
                </div>
              </div>
            ))}
          </div>
        </Card>
      </div>

      {/* 4. 60-Second Drop-In SDK Integration */}
      <Card className="space-y-4">
        <div className="border-b-[3px] border-border pb-3">
          <div className="font-mono text-xs font-bold uppercase text-primary">04 // 60-SECOND DROP-IN INTEGRATION</div>
          <h2 className="font-display text-2xl text-foreground mt-1">CHANGE 1 LINE — ZERO APP REWRITE</h2>
        </div>
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          {[
            {
              label: "PYTHON (OPENAI SDK)",
              code: `from openai import OpenAI\n\nclient = OpenAI(\n    base_url="${typeof window !== "undefined" ? window.location.origin : "http://localhost:8080"}/v1",\n    api_key="${mintedSecret || "rsk_live_your_key"}",\n    default_headers={\n        "X-Upstream-Authorization": "Bearer " + OPENAI_API_KEY,\n        "X-Rakshak-Rehydrate": "true",\n    },\n)`,
            },
            {
              label: "NODE.JS / TYPESCRIPT (OPENAI SDK)",
              code: `import OpenAI from "openai";\n\nconst client = new OpenAI({\n  baseURL: "${typeof window !== "undefined" ? window.location.origin : "http://localhost:8080"}/v1",\n  apiKey: "${mintedSecret || "rsk_live_your_key"}",\n  defaultHeaders: {\n    "X-Upstream-Authorization": \`Bearer \${process.env.OPENAI_API_KEY}\`,\n    "X-Rakshak-Rehydrate": "true",\n  },\n});`,
            },
          ].map((snip) => (
            <div key={snip.label} className="border-[3px] border-border bg-muted p-4 space-y-2">
              <div className="flex items-center justify-between gap-2">
                <span className="font-mono text-xs font-bold uppercase text-foreground">{snip.label}</span>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    void navigator.clipboard.writeText(snip.code);
                    toast.success(`Copied ${snip.label} snippet`);
                  }}
                >
                  COPY
                </Button>
              </div>
              <pre className="overflow-x-auto bg-card border-2 border-border p-3 font-mono text-xs text-foreground">
                {snip.code}
              </pre>
            </div>
          ))}
        </div>
      </Card>
    </div>
  );
}
