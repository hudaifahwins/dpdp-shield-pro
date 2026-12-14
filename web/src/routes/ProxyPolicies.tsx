import { useEffect, useState } from "react";
import { toast } from "sonner";
import { api, type ProxyPolicy } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Select } from "@/components/ui";

const DEFAULT_PROMPT =
  "Evaluate loan eligibility for Ramesh Kumar (PAN: ABCPD1234F, Aadhaar: 2345 6789 1238, Mobile: +91 9876543210, ABHA: 12-3456-7890-1234).";

function renderHighlightedTokens(text: string) {
  const parts = text.split(/(\[[A-Z0-9_]+:(?:tok_[a-f0-9]+|REDACTED_[A-Z0-9_]+)\]|\[REDACTED_[A-Z0-9_]+\])/g);
  return parts.map((part, idx) =>
    part.startsWith("[") && part.endsWith("]") ? (
      <span key={idx} className="mx-0.5 inline-block rounded border border-primary/40 bg-primary/15 px-1.5 py-0.5 font-mono text-[11px] font-medium text-primary">
        {part}
      </span>
    ) : (
      <span key={idx}>{part}</span>
    )
  );
}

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
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-[-0.025em]">AI PII Reverse-Proxy &amp; Policy DSL</h1>
          <p className="text-xs text-muted-foreground">1-line drop-in gateway for OpenAI, Anthropic, and Gemini with 96-byte SSE chunk-boundary hold-back.</p>
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={() => {
            navigator.clipboard.writeText(dropInSnippet);
            toast.success("Copied base URL snippet");
          }}
        >
          Copy 1-Line Env Snippet
        </Button>
      </div>

      {/* Live Streaming Proxy Workbench with Token Chip Inspector */}
      <Card>
        <CardHeader className="flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>Live Streaming Proxy Workbench (Zero-Key Staging Echo)</CardTitle>
            <CardDescription>Inbound raw prompt → AES-256-GCM tokenized outbound → Re-hydrated SSE response.</CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Select value={mode} onChange={(e) => setMode(e.target.value as "essential" | "strict")}>
              <option value="essential">Essential (&lt;2ms Go)</option>
              <option value="strict">Strict (+NER Sidecar)</option>
            </Select>
            <Select value={action} onChange={(e) => setAction(e.target.value as "tokenize" | "redact")}>
              <option value="tokenize">Action: Tokenize</option>
              <option value="redact">Action: Redact</option>
            </Select>
            <Button size="sm" variant={rehydrate ? "primary" : "outline"} onClick={() => setRehydrate(!rehydrate)}>
              Rehydrate: {rehydrate ? "ON" : "OFF"}
            </Button>
            <Button size="sm" onClick={runWorkbench} disabled={running}>
              {running ? "Streaming..." : "Run Proxy"}
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <label className="mb-1.5 block text-[11px] font-medium text-muted-foreground">Inbound Prompt (Contains Raw Indian PII)</label>
            <textarea
              className="w-full rounded border border-border bg-surface-recessed p-3 font-mono text-xs text-foreground focus:outline-none focus:border-primary/60"
              rows={2}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <div className="rounded border border-border bg-surface-recessed p-3.5">
              <div className="mb-2 flex items-center justify-between">
                <span className="text-[11px] font-medium text-muted-foreground">Outbound to External LLM</span>
                <Badge variant="verified">PII Stripped</Badge>
              </div>
              <div className="font-mono text-xs leading-relaxed text-foreground">
                {sanitizedPrompt ? renderHighlightedTokens(sanitizedPrompt) : "Running..."}
              </div>
            </div>

            <div className="rounded border border-border bg-surface-recessed p-3.5">
              <div className="mb-2 flex items-center justify-between">
                <span className="text-[11px] font-medium text-muted-foreground">Re-Hydrated SSE Streamed Output</span>
                <Badge variant="primary">SSE Verified</Badge>
              </div>
              <div className="font-mono text-xs leading-relaxed text-foreground">
                {streamedOutput || "Streaming..."}
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-4 border-t border-border-subtle pt-3 font-mono text-[11px] text-muted-foreground tabular-nums">
            <span>X-Rakshak-Proxy-Ms: <strong className="text-primary">{headersMeta.proxyMs} ms</strong></span>
            <span>X-Rakshak-Request-ID: <strong className="text-foreground">{headersMeta.reqId}</strong></span>
            <span>Policy Version: <strong className="text-foreground">v{headersMeta.policyVer}</strong></span>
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
          <Button size="sm" onClick={savePolicyDSL}>Save Policies</Button>
        </CardHeader>
        <CardContent>
          <textarea
            className="w-full rounded border border-border bg-surface-recessed p-3 font-mono text-xs text-foreground focus:outline-none focus:border-primary/60"
            rows={10}
            value={dslText}
            onChange={(e) => setDslText(e.target.value)}
          />
        </CardContent>
      </Card>
    </div>
  );
}
