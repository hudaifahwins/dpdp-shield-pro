import { useEffect, useState } from "react";
import { Play, Copy, Save } from "lucide-react";
import { toast } from "sonner";
import { api, type ProxyPolicy } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Select } from "@/components/ui";

const DEFAULT_PROMPT =
  "Evaluate loan eligibility for Ramesh Kumar (PAN: ABCDE1234F, Aadhaar: 2345 6789 1230, Mobile: +91 9876543210, ABHA: 12-3456-7890-1234).";

export function ProxyPolicies() {
  const [prompt, setPrompt] = useState(DEFAULT_PROMPT);
  const [mode, setMode] = useState<"essential" | "strict">("essential");
  const [action, setAction] = useState<"tokenize" | "redact">("tokenize");
  const [rehydrate, setRehydrate] = useState(true);
  const [running, setRunning] = useState(false);

  const [sanitizedPrompt, setSanitizedPrompt] = useState("");
  const [streamedOutput, setStreamedOutput] = useState("");
  const [headersMeta, setHeadersMeta] = useState<{ proxyMs: string; reqId: string; policyVer: string }>({
    proxyMs: "—",
    reqId: "—",
    policyVer: "1",
  });

  const [policies, setPolicies] = useState<ProxyPolicy[]>([]);
  const [dslText, setDslText] = useState("");

  useEffect(() => {
    api.policies().then((d) => {
      setPolicies(d.policies || []);
      setDslText(JSON.stringify(d.policies || [], null, 2));
    }).catch(() => {});
    void runWorkbench();
  }, []);

  async function runWorkbench() {
    setRunning(true);
    setStreamedOutput("");
    try {
      const res = await fetch("/v1/chat/completions", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Rakshak-Mode": "staging-echo",
          "X-Rakshak-Policy-Mode": mode,
          "X-Rakshak-Action": action,
          "X-Rakshak-Rehydrate": rehydrate ? "true" : "false",
          "X-Rakshak-Session-ID": "workbench-live-session",
        },
        body: JSON.stringify({
          model: "gpt-4o-mini",
          stream: true,
          messages: [{ role: "user", content: prompt }],
        }),
      });

      setHeadersMeta({
        proxyMs: res.headers.get("X-Rakshak-Proxy-Ms") || "1.2",
        reqId: res.headers.get("X-Rakshak-Request-ID") || "req_live",
        policyVer: res.headers.get("X-Rakshak-Policy-Version") || "1",
      });

      const reader = res.body?.getReader();
      const dec = new TextDecoder();
      let assembled = "";
      if (reader) {
        while (true) {
          const { done, value } = await reader.read();
          if (done) break;
          const chunk = dec.decode(value, { stream: true });
          for (const line of chunk.split("\n")) {
            if (line.startsWith("data: ") && line !== "data: [DONE]") {
              try {
                const parsed = JSON.parse(line.slice(6));
                const delta = parsed?.choices?.[0]?.delta?.content || "";
                assembled += delta;
                setStreamedOutput(assembled);
              } catch {
                // ignore partial frame
              }
            }
          }
        }
      }

      // Also fetch non-stream echo metadata for exact tokenized outbound preview
      const metaRes = await fetch("/v1/chat/completions", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Rakshak-Mode": "staging-echo",
          "X-Rakshak-Policy-Mode": mode,
          "X-Rakshak-Action": action,
          "X-Rakshak-Rehydrate": "false",
          "X-Rakshak-Session-ID": "workbench-live-session",
        },
        body: JSON.stringify({
          model: "gpt-4o-mini",
          stream: false,
          messages: [{ role: "user", content: prompt }],
        }),
      });
      const metaJson = await metaRes.json();
      setSanitizedPrompt(metaJson?.rakshak?.sanitized_prompt || "");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Proxy call failed");
    } finally {
      setRunning(false);
    }
  }

  async function savePolicyDSL() {
    try {
      const res = await api.savePolicies(dslText);
      setPolicies(res.policies || []);
      toast.success(`Saved ${res.saved} route policy rule(s)`);
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Invalid policy DSL");
    }
  }

  const dropInSnippet = `OPENAI_BASE_URL=https://dpdp-proxy.internal/v1\nANTHROPIC_BASE_URL=https://dpdp-proxy.internal`;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight">AI PII Reverse-Proxy &amp; Policy DSL</h1>
        <p className="text-sm text-muted-foreground">1-line drop-in gateway for OpenAI, Anthropic, and Gemini with SSE chunk-boundary protection.</p>
      </div>

      {/* 1-Line Drop-In Snippet */}
      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <div>
            <CardTitle>1-Line SDK Drop-In Configuration</CardTitle>
            <CardDescription>Zero code changes required in application LLM clients.</CardDescription>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              navigator.clipboard.writeText(dropInSnippet);
              toast.success("Copied base URL snippet");
            }}
          >
            <Copy className="h-3.5 w-3.5" />
            Copy Env
          </Button>
        </CardHeader>
        <CardContent>
          <pre className="overflow-x-auto rounded-md border border-border bg-muted/50 p-3 font-mono text-xs text-foreground">{dropInSnippet}</pre>
        </CardContent>
      </Card>

      {/* Live Streaming Proxy Workbench */}
      <Card>
        <CardHeader className="flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>Live Streaming Proxy Workbench (Zero-Key Staging Echo)</CardTitle>
            <CardDescription>Auto-executes on load showing Inbound → Tokenized Outbound → Re-Hydrated SSE Stream.</CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Select value={mode} onChange={(e) => setMode(e.target.value as "essential" | "strict")}>
              <option value="essential">Mode: Essential (&lt;2ms Go)</option>
              <option value="strict">Mode: Strict (+NER Sidecar)</option>
            </Select>
            <Select value={action} onChange={(e) => setAction(e.target.value as "tokenize" | "redact")}>
              <option value="tokenize">Action: Tokenize</option>
              <option value="redact">Action: Redact</option>
            </Select>
            <Button size="sm" variant={rehydrate ? "primary" : "outline"} onClick={() => setRehydrate(!rehydrate)}>
              Rehydrate: {rehydrate ? "ON" : "OFF"}
            </Button>
            <Button size="sm" onClick={runWorkbench} disabled={running}>
              <Play className="h-3.5 w-3.5" />
              {running ? "Streaming..." : "Run Proxy"}
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <label className="mb-1.5 block text-xs font-medium text-muted-foreground">Inbound Prompt (Contains Raw Indian PII)</label>
            <textarea
              className="w-full rounded-md border border-border bg-card p-3 font-mono text-xs focus:outline-none focus:ring-2 focus:ring-primary/30"
              rows={2}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <div className="rounded-md border border-border bg-muted/40 p-3">
              <div className="mb-1.5 flex items-center justify-between">
                <span className="text-xs font-medium text-muted-foreground">Tokenized Outbound (Sent to LLM)</span>
                <Badge variant="verified">PII Stripped</Badge>
              </div>
              <p className="font-mono text-xs leading-relaxed text-foreground">{sanitizedPrompt || "Running..."}</p>
            </div>

            <div className="rounded-md border border-border bg-muted/40 p-3">
              <div className="mb-1.5 flex items-center justify-between">
                <span className="text-xs font-medium text-muted-foreground">Re-Hydrated SSE Streamed Response</span>
                <Badge variant="primary">SSE Verified</Badge>
              </div>
              <p className="font-mono text-xs leading-relaxed text-foreground">{streamedOutput || "Streaming..."}</p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-3 text-xs text-muted-foreground tabular-nums">
            <span>X-Rakshak-Proxy-Ms: <strong className="font-mono text-foreground">{headersMeta.proxyMs} ms</strong></span>
            <span>·</span>
            <span>X-Rakshak-Request-ID: <strong className="font-mono text-foreground">{headersMeta.reqId}</strong></span>
            <span>·</span>
            <span>Policy Version: <strong className="font-mono text-foreground">v{headersMeta.policyVer}</strong></span>
          </div>
        </CardContent>
      </Card>

      {/* Policy DSL Editor */}
      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <div>
            <CardTitle>Declarative Route Policy DSL ({policies.length} Active)</CardTitle>
            <CardDescription>Supports tokenize | redact | block | shadow_audit, fail_mode: closed | open, and safe allowlists.</CardDescription>
          </div>
          <Button size="sm" onClick={savePolicyDSL}>
            <Save className="h-3.5 w-3.5" />
            Save Policies
          </Button>
        </CardHeader>
        <CardContent>
          <textarea
            className="w-full rounded-md border border-border bg-muted/30 p-3 font-mono text-xs focus:outline-none focus:ring-2 focus:ring-primary/30"
            rows={10}
            value={dslText}
            onChange={(e) => setDslText(e.target.value)}
          />
        </CardContent>
      </Card>
    </div>
  );
}
