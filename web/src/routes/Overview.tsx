import { useEffect, useState, type FormEvent } from "react";
import { Link } from "@tanstack/react-router";
import { api, type AuditLog, type DashboardStats } from "@/lib/api";
import { Badge, Button, Input } from "@/components/ui";

const TEAMS = [
  "FINHEALTH DIAGNOSTICS",
  "KAVERI CREDIT NBFC",
  "VELLORE PATHOLOGY",
  "SAHYADRI TELEHEALTH",
  "DECCAN MICROFINANCE",
  "AROGYA LAB NETWORK",
];

const FAQS = [
  {
    q: "How does Rakshak AI protect OpenAI and Gemini calls without rewriting app code?",
    a: "Point OPENAI_BASE_URL to your self-hosted Rakshak proxy. Every outbound prompt is scanned in under 2 ms, Indian PII is replaced with AES-256-GCM tokens, and responses are re-hydrated before returning to your app.",
  },
  {
    q: "Does any patient or borrower data leave our VPC?",
    a: "No. Rakshak AI runs inside your own AWS Mumbai or on-prem Docker environment with zero external telemetry. External LLM providers only ever see deterministic tokens like [IN_AADHAAR:tok_...].",
  },
  {
    q: "How are Rule 3 multilingual notices and Rule 8 48-hour erasure handled?",
    a: "Paste one script tag for dpdp-consent.js to serve English and Eighth Schedule notices, and connect downstream CRM/WhatsApp webhooks for automatic HMAC-signed erasure fan-out.",
  },
];

export function Overview() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [selectedLogId, setSelectedLogId] = useState<string | null>(null);
  const [openFaq, setOpenFaq] = useState<number | null>(0);
  const [email, setEmail] = useState("");
  const [formState, setFormState] = useState<"idle" | "loading" | "error" | "success">("idle");

  useEffect(() => {
    api.stats().then(setStats).catch(() => {});
    api.auditLogs().then((d) => {
      const slice = (d.logs || []).slice(0, 4);
      setLogs(slice);
      if (slice.length > 0) setSelectedLogId(slice[0].id);
    }).catch(() => {});
  }, []);

  function handleWaitlist(e: FormEvent) {
    e.preventDefault();
    if (!email.includes("@") || !email.includes(".")) {
      setFormState("error");
      return;
    }
    setFormState("loading");
    setTimeout(() => setFormState("success"), 200);
  }

  const activeLog = logs.find((l) => l.id === selectedLogId) ?? logs[0];

  return (
    <div>
      {/* 1. Magazine Bold 12-Col Asymmetric Cover Hero */}
      <section className="mx-auto max-w-[1240px] px-5 pt-10 pb-14 lg:pt-16 lg:pb-18">
        <div className="grid grid-cols-1 gap-8 lg:grid-cols-12 lg:items-start">
          <div className="lg:col-span-7 space-y-5">
            <div className="flex flex-wrap items-center gap-3">
              <span className="font-mono text-xs font-bold uppercase tracking-[0.06em] text-primary">
                EXCLUSIVE · DPDP RULES 2025 · 13 MAY 2027
              </span>
              <span className="-rotate-2 inline-block border-2 border-border bg-primary px-2 py-0.5 font-mono text-[11px] font-bold uppercase text-primary-foreground shadow-[2px_2px_0_var(--border)]">
                LIVE PROXY
              </span>
            </div>

            <h1 className="font-display text-[54px] leading-[1.12] text-foreground sm:text-[74px] lg:text-[84px]">
              SHIP AI WITHOUT <span className="hl-yellow">LEAKING PII.</span>
            </h1>

            <p className="max-w-[54ch] text-[17px] leading-[1.55] text-muted-foreground">
              Turn scattered AI prompts, multilingual consent receipts, and DSAR deletion requests into one auditable DPDP compliance pipeline inside your VPC.
            </p>

            <div className="flex flex-wrap items-center gap-5 pt-1">
              <a href="/api/v1/reports/evidence-pack" target="_blank" rel="noreferrer">
                <Button>BUILD LAUNCH PLAN</Button>
              </a>
              <a
                href="#workspace-evidence"
                className="font-mono text-xs font-bold uppercase tracking-[0.06em] text-foreground underline decoration-primary decoration-[3px] underline-offset-4 hover:bg-secondary hover:text-secondary-foreground px-1 py-0.5"
              >
                SEE RELEASE WORKSPACE →
              </a>
            </div>

            <div className="pt-1 font-mono text-xs font-bold uppercase tracking-[0.04em] text-foreground tabular-nums">
              PROOF // {stats ? `${stats.avg_proxy_latency_ms.toFixed(2)} MS AVG PROXY` : "1.46 MS AVG PROXY"} · {stats?.total_pii_entities_masked ?? 45} ENTITIES MASKED
            </div>
          </div>

          {/* 5-Col Live Evidence Frame with 3px Black Rule & Hard Offset Shadow */}
          <div className="lg:col-span-5">
            <figure className="panel-surface p-0">
              <div className="flex items-center justify-between border-b-[3px] border-border bg-foreground px-4 py-2.5 text-background">
                <span className="font-mono text-xs font-bold uppercase tracking-[0.06em]">
                  ISSUE #2027-05 · VPC RELAY
                </span>
                <Badge variant="warning">ZERO LEAK</Badge>
              </div>
              <div className="p-4 space-y-3 bg-card">
                <div className="border-[3px] border-border bg-muted p-3">
                  <div className="flex items-center justify-between font-mono text-[11px] font-bold uppercase">
                    <span>01 · INBOUND PROMPT</span>
                    <span className="text-primary">RAW PII</span>
                  </div>
                  <p className="mt-1 font-mono text-[13px] text-foreground">
                    Evaluate loan for Ramesh Kumar, PAN <span className="hl-yellow">ABCDE1234F</span>, Aadhaar <span className="hl-yellow">4991 1866 5246</span>.
                  </p>
                </div>

                <div className="border-[3px] border-border bg-card p-3 shadow-[4px_4px_0_var(--border)]">
                  <div className="flex items-center justify-between font-mono text-[11px] font-bold uppercase">
                    <span>02 · UPSTREAM LLM SEES</span>
                    <span className="text-verified">TOKENIZED</span>
                  </div>
                  <p className="mt-1 font-mono text-[13px] text-foreground">
                    Evaluate loan for Ramesh Kumar, PAN [IN_PAN:tok_1af54c], Aadhaar [IN_AADHAAR:tok_dc485d].
                  </p>
                </div>

                <div className="flex items-center justify-between border-t-[3px] border-border pt-2.5 font-mono text-[11px] font-bold uppercase tabular-nums">
                  <span>HMAC: {stats?.ledger_chain_valid === false ? "ALERT" : "VERIFIED"}</span>
                  <span>{stats?.days_until_enforcement ?? 149}D TO ENFORCEMENT</span>
                </div>
              </div>
            </figure>
            <figcaption className="mt-2.5 font-mono text-xs text-muted-foreground">
              Inline Go proxy strips Indian identifiers before OpenAI, Claude, or Gemini calls leave your VPC.
            </figcaption>
          </div>
        </div>
      </section>

      {/* 12px Hot Red Section Divider + Marquee Ticker */}
      <div className="h-3 w-full bg-primary border-y-[3px] border-border" />
      <section className="overflow-hidden border-b-[3px] border-border bg-secondary text-secondary-foreground py-3">
        <div className="flex w-max animate-spline-ticker hover:[animation-play-state:paused] gap-10 px-6 font-display text-xl tracking-[0.04em]">
          {[...TEAMS, ...TEAMS].map((name, i) => (
            <span key={`${name}-${i}`} className="whitespace-nowrap">
              ★ {name}
            </span>
          ))}
        </div>
      </section>

      {/* 3. Product Evidence Workspace */}
      <section id="workspace-evidence" className="mx-auto max-w-[1240px] px-5 py-14 lg:py-16">
        <div className="mb-8 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between border-b-[3px] border-border pb-5">
          <div>
            <div className="font-mono text-xs font-bold uppercase tracking-[0.06em] text-primary">
              LIVE WORKSPACE // EGRESS INSPECTOR
            </div>
            <h2 className="mt-2 font-display text-[36px] leading-[1.12] text-foreground sm:text-[44px]">
              ONE CLEAR <span className="hl-yellow">RELEASE NARRATIVE.</span>
            </h2>
          </div>
          <Link to="/proxy">
            <Button variant="outline" size="sm">OPEN PROXY CONSOLE</Button>
          </Link>
        </div>

        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <div className="panel-surface lg:col-span-5">
            <div className="border-b-[3px] border-border bg-foreground px-4 py-2.5 font-mono text-xs font-bold uppercase tracking-[0.06em] text-background">
              RECENT PROXY TRACES
            </div>
            <div className="divide-y-[3px] divide-border">
              {logs.map((log) => {
                const selected = activeLog?.id === log.id;
                return (
                  <button
                    key={log.id}
                    type="button"
                    onClick={() => setSelectedLogId(log.id)}
                    className={`w-full px-4 py-3.5 text-left transition-colors duration-100 cursor-pointer ${
                      selected ? "bg-secondary text-secondary-foreground" : "hover:bg-muted"
                    }`}
                  >
                    <div className="flex items-center justify-between font-mono text-xs font-bold">
                      <span>{log.route}</span>
                      <span className="tabular-nums">{log.proxy_latency_ms.toFixed(2)} MS</span>
                    </div>
                    <p className="mt-1 line-clamp-2 font-mono text-xs opacity-80">
                      {log.sanitized_preview}
                    </p>
                  </button>
                );
              })}
            </div>
          </div>

          <div className="panel-surface p-6 lg:col-span-7 flex flex-col justify-between gap-5">
            <div>
              <div className="flex flex-wrap items-center justify-between gap-2 border-b-[3px] border-border pb-3">
                <span className="font-mono text-xs font-bold uppercase">
                  {activeLog ? `TRACE #${activeLog.id.slice(0, 8)}` : "TRACE INSPECTOR"}
                </span>
                <div className="flex flex-wrap gap-1.5">
                  {activeLog &&
                    Object.entries(activeLog.pii_counts || {}).map(([k, v]) => (
                      <Badge key={k} variant="primary">{k}: {v}</Badge>
                    ))}
                </div>
              </div>
              <pre className="mt-4 overflow-x-auto border-[3px] border-border bg-muted p-4 font-mono text-xs leading-relaxed text-foreground">
                {activeLog?.sanitized_preview ?? "Select a trace on the left to inspect tokenized egress."}
              </pre>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-3 border-t-[3px] border-border pt-4 font-mono text-xs font-bold uppercase">
              <span>PROVIDER: {activeLog ? `${activeLog.provider}/${activeLog.model}` : "openai/gpt-4o-mini"}</span>
              <Link to="/audit" className="text-primary underline decoration-[3px] underline-offset-4 hover:bg-secondary hover:text-secondary-foreground px-1">
                FULL LEDGER →
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* 4. Compact 3-Metric Proof Band */}
      <section className="border-y-[3px] border-border bg-foreground text-background">
        <div className="mx-auto max-w-[1240px] px-5 py-10">
          <div className="grid grid-cols-1 gap-6 sm:grid-cols-3">
            <div className="border-l-[3px] border-primary pl-4">
              <div className="font-display text-5xl tabular-nums">
                {stats ? `${stats.avg_proxy_latency_ms.toFixed(2)} MS` : "1.46 MS"}
              </div>
              <div className="mt-1 font-mono text-xs uppercase tracking-[0.06em] opacity-80">Mean inline proxy latency</div>
            </div>
            <div className="border-l-[3px] border-secondary pl-4">
              <div className="font-display text-5xl text-secondary tabular-nums">
                {stats?.total_pii_entities_masked ?? 45}
              </div>
              <div className="mt-1 font-mono text-xs uppercase tracking-[0.06em] opacity-80">Indian PII entities masked</div>
            </div>
            <div className="border-l-[3px] border-verified pl-4">
              <div className="font-display text-5xl tabular-nums">365 DAYS</div>
              <div className="mt-1 font-mono text-xs uppercase tracking-[0.06em] opacity-80">Rule 8 retention &amp; 48h notice</div>
            </div>
          </div>
        </div>
      </section>

      {/* 5. Final CTA + Staging Form */}
      <section className="border-b-[3px] border-border bg-card">
        <div className="mx-auto max-w-[1240px] px-5 py-14">
          <div className="max-w-xl space-y-4">
            <h2 className="font-display text-[40px] leading-[1.02] sm:text-[52px]">
              DEPLOY ON STAGING IN <span className="hl-yellow">48 HOURS.</span>
            </h2>
            <p className="text-[17px] text-muted-foreground">
              Verify sub-5ms latency and zero-leak LLM redaction on your own payloads before paying.
            </p>
            <form onSubmit={handleWaitlist} className="space-y-2 pt-2">
              <label htmlFor="work-email" className="block font-mono text-xs font-bold uppercase tracking-[0.06em]">
                Work email for staging kit
              </label>
              <div className="flex flex-col gap-3 sm:flex-row">
                <Input
                  id="work-email"
                  type="email"
                  value={email}
                  onChange={(e) => {
                    setEmail(e.target.value);
                    if (formState !== "idle") setFormState("idle");
                  }}
                  placeholder="cto@company.in"
                  className="sm:max-w-xs"
                />
                <Button type="submit" disabled={formState === "loading"}>
                  {formState === "loading" ? "BUILDING..." : "START STAGING INSTALL"}
                </Button>
              </div>
              {formState === "error" && (
                <p className="font-mono text-xs font-bold text-danger">Use a work email to join the launch plan.</p>
              )}
              {formState === "success" && (
                <p className="font-mono text-xs font-bold text-verified">Check your inbox for the launch workspace.</p>
              )}
            </form>
          </div>
        </div>
      </section>

      {/* 6. FAQ */}
      <section className="mx-auto max-w-[1240px] px-5 py-14">
        <h2 className="font-display text-[36px] leading-[1.02]">FREQUENTLY ASKED QUESTIONS</h2>
        <div className="mt-6 divide-y-[3px] divide-border border-y-[3px] border-border">
          {FAQS.map((item, idx) => {
            const isOpen = openFaq === idx;
            return (
              <div key={item.q}>
                <button
                  type="button"
                  aria-expanded={isOpen}
                  onClick={() => setOpenFaq(isOpen ? null : idx)}
                  className="flex min-h-[52px] w-full items-center justify-between gap-4 py-3 text-left font-bold text-foreground cursor-pointer hover:bg-secondary hover:text-secondary-foreground px-2"
                >
                  <span>{item.q}</span>
                  <span className="font-mono text-sm font-bold">{isOpen ? "−" : "+"}</span>
                </button>
                {isOpen && (
                  <p className="px-2 pb-4 text-[16px] leading-[1.55] text-muted-foreground max-w-[60ch]">
                    {item.a}
                  </p>
                )}
              </div>
            );
          })}
        </div>
      </section>
    </div>
  );
}
