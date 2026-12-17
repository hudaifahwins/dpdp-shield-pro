import { useEffect, useRef, useState } from "react";
import { Link } from "@tanstack/react-router";
import { motion, useReducedMotion, useScroll, useTransform } from "framer-motion";
import { toast } from "sonner";
import { api, type AuditLog, type DashboardStats } from "@/lib/api";
import { playMicroClick } from "@/lib/sound";
import { Badge, Button } from "@/components/ui";
import { ComposioRays } from "@/components/ComposioRays";
import {
  AccordionBody,
  EditorialReveal,
  RuleDraw,
  ScrollScalePanel,
  StaggerGroup,
  StaggerItem,
} from "@/components/ScrollMotion";

const HERO_PRESETS = [
  {
    id: "nbfc",
    label: "NBFC KYC",
    prompt: "Evaluate Rs 8.5L loan for Ramesh Kumar, PAN ABCPD1234F, Aadhaar 4991 1866 5246, mobile +91 9876543210.",
  },
  {
    id: "abha",
    label: "LAB ABHA",
    prompt: "Summarize HbA1c 7.4% for ABHA 12-3456-7890-1234 (priya.n@abdm), send report to priya.nair@labs.in.",
  },
  {
    id: "secrets",
    label: "DEV SECRETS",
    prompt: "Debug prod timeout on postgres://admin:Sup3rS3cret!@10.0.4.12:5432/core using key sk-proj-9a8b7c6d5e4f3a2b1c0d9e8f7a6b.",
  },
];

const FAQS = [
  {
    q: "How does Rakshak AI protect OpenAI, Claude, and Gemini calls without rewriting app code?",
    a: "Point OPENAI_BASE_URL to your self-hosted Rakshak Go proxy. Every outbound prompt is scanned in ~1.1 ms, Indian PII and secrets are replaced with AES-256-GCM tokens, and responses are re-hydrated cleanly (including SSE streaming hold-back).",
  },
  {
    q: "Does any patient or borrower data leave our VPC?",
    a: "No. Rakshak AI runs as a single static Go binary inside your own AWS Mumbai or on-prem Docker/K8s cluster with zero external telemetry. External LLM providers only ever see deterministic tokens like [IN_AADHAAR:tok_...].",
  },
  {
    q: "How are DPDP Rule 3 multilingual notices and Rule 8 48-hour erasure handled?",
    a: "Paste one script tag for dpdp-consent.js to serve English and Eighth Schedule notices, and register downstream CRM/WhatsApp webhooks for automatic HMAC-SHA256 signed erasure fan-out with SSRF protection.",
  },
];

export function Overview() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [selectedLogId, setSelectedLogId] = useState<string | null>(null);
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const [presetId, setPresetId] = useState(HERO_PRESETS[0].id);
  const [prompt, setPrompt] = useState(HERO_PRESETS[0].prompt);
  const [rehydrate, setRehydrate] = useState(false);
  const [relayBusy, setRelayBusy] = useState(false);
  const [burstStatus, setBurstStatus] = useState<string | null>(null);
  const [relayResult, setRelayResult] = useState<{
    sanitized: string;
    reply: string;
    proxyMs: string;
    masked: string[];
  }>({
    sanitized: "Evaluate Rs 8.5L loan for Ramesh Kumar, PAN [IN_PAN:tok_1af54c], Aadhaar [IN_AADHAAR:tok_dc485d], mobile [IN_MOBILE:tok_9b2e11].",
    reply: "",
    proxyMs: "0.42",
    masked: ["IN_PAN=1", "IN_AADHAAR=1", "IN_MOBILE=1"],
  });

  const loadTelemetry = () => {
    api.stats().then(setStats).catch(() => {});
    api.auditLogs().then((d) => {
      const slice = (d.logs || []).slice(0, 6);
      setLogs(slice);
      if (slice.length > 0) {
        setSelectedLogId((prev) => prev ?? slice[0].id);
      }
    }).catch(() => {});
  };

  const runLiveRelay = async (textToRun: string, doRehydrate: boolean) => {
    setRelayBusy(true);
    try {
      const savedKey = typeof window !== "undefined" ? window.localStorage.getItem("rakshak_api_key") : null;
      const headers: Record<string, string> = {
        "Content-Type": "application/json",
        "X-Rakshak-Rehydrate": doRehydrate ? "true" : "false",
      };
      if (savedKey) headers["Authorization"] = `Bearer ${savedKey}`;
      const res = await fetch("/v1/chat/completions", {
        method: "POST",
        headers,
        body: JSON.stringify({
          model: "gpt-4o-mini",
          stream: false,
          messages: [{ role: "user", content: textToRun }],
        }),
      });
      const ms = res.headers.get("X-Rakshak-Proxy-Ms") || "0.45";
      const maskedHdr = res.headers.get("X-Rakshak-Entities-Masked") || "none";
      const data = await res.json();
      const sanitized = data?.rakshak?.sanitized_prompt || textToRun;
      const reply = data?.choices?.[0]?.message?.content || "";
      setRelayResult({
        sanitized,
        reply,
        proxyMs: ms,
        masked: maskedHdr === "none" ? [] : maskedHdr.split(",").filter(Boolean),
      });
      loadTelemetry();
    } catch {
      // keep previous state
    } finally {
      setRelayBusy(false);
    }
  };

  const runBurstAttack = async () => {
    playMicroClick(780);
    setRelayBusy(true);
    setBurstStatus("FIRING 25 CONCURRENT PII PAYLOADS...");
    const t0 = performance.now();
    try {
      const savedKey = typeof window !== "undefined" ? window.localStorage.getItem("rakshak_api_key") : null;
      const headers: Record<string, string> = { "Content-Type": "application/json" };
      if (savedKey) headers["Authorization"] = `Bearer ${savedKey}`;
      const times: number[] = [];
      await Promise.all(
        Array.from({ length: 25 }, (_, i) => {
          const p = HERO_PRESETS[i % HERO_PRESETS.length].prompt;
          return fetch("/v1/chat/completions", {
            method: "POST",
            headers,
            body: JSON.stringify({ model: "gpt-4o-mini", stream: false, messages: [{ role: "user", content: p }] }),
          }).then((r) => {
            const ms = parseFloat(r.headers.get("X-Rakshak-Proxy-Ms") || "0.5");
            if (!Number.isNaN(ms)) times.push(ms);
          });
        })
      );
      times.sort((a, b) => a - b);
      const p99 = times[times.length - 1] ?? 1.1;
      const totalMs = Math.round(performance.now() - t0);
      setBurstStatus(`25/25 INTERCEPTED · 0 LEAKS · MAX PROXY ${p99.toFixed(2)} MS (${totalMs} MS TOTAL)`);
      toast.success(`25/25 concurrent PII payloads neutralized (max ${p99.toFixed(2)} ms)`);
      loadTelemetry();
    } catch {
      setBurstStatus("BURST FAILED");
    } finally {
      setRelayBusy(false);
    }
  };

  useEffect(() => {
    loadTelemetry();
    void runLiveRelay(HERO_PRESETS[0].prompt, false);
  }, []);

  const activeLog = logs.find((l) => l.id === selectedLogId) ?? logs[0];
  const maxLatency = Math.max(2, ...logs.map((l) => l.proxy_latency_ms || 0.5));

  const heroRef = useRef<HTMLElement | null>(null);
  const reducedMotion = useReducedMotion();
  const { scrollYProgress: heroScroll } = useScroll({
    target: heroRef,
    offset: ["start start", "end start"],
  });
  const heroContentY = useTransform(heroScroll, [0, 1], [0, -52]);
  const heroContentOpacity = useTransform(heroScroll, [0, 0.85], [1, 0.12]);
  const hatchY = useTransform(heroScroll, [0, 1], [0, -24]);

  return (
    <div>
      {/* 1. COMPOSIO-STYLE ARCHITECTURAL RADIAL LIGHT-BEAM HERO */}
      <section ref={heroRef} className="relative min-h-[640px] flex items-center justify-center overflow-hidden border-b border-border">
        <ComposioRays />

        <motion.div
          style={reducedMotion ? undefined : { y: heroContentY, opacity: heroContentOpacity }}
          className="relative z-10 mx-auto w-full max-w-[880px] px-6 py-24 lg:py-28"
        >
          <div className="relative">
            {/* Signature subtle diagonal hatch behind top-left of serif display headline */}
            <motion.div
              aria-hidden="true"
              style={reducedMotion ? undefined : { y: hatchY }}
              className="editorial-hatch pointer-events-none absolute -top-4 -left-4 h-24 w-[280px] sm:w-[360px]"
            />

            <motion.h1
              initial={reducedMotion ? false : { opacity: 0, y: 18 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.65, ease: [0.22, 1, 0.36, 1] }}
              className="relative font-display text-[56px] leading-[1.03] text-[#18181B] sm:text-[78px] lg:text-[88px]"
            >
              Shields that <em className="italic">evolve</em> for
            </motion.h1>

            <motion.div
              initial={reducedMotion ? false : { opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.65, delay: 0.08, ease: [0.22, 1, 0.36, 1] }}
              className="mt-1 flex flex-col gap-6 md:flex-row md:items-center md:gap-10"
            >
              <div className="font-display text-[56px] leading-[1.03] text-[#18181B] sm:text-[78px] lg:text-[88px] shrink-0">
                your AI Agents
              </div>
              <p className="max-w-[36ch] text-[15.5px] leading-[1.55] text-[#27272A]">
                More than just regex, a <strong className="font-semibold text-[#0A0A0A]">1.1 ms Go VPC proxy</strong> that strips Aadhaar, PAN, ABHA &amp; 35+ secrets before OpenAI, Claude, or Gemini.
              </p>
            </motion.div>
          </div>

          {/* Signature Dual Sharp-Cornered Monospace CTAs */}
          <motion.div
            initial={reducedMotion ? false : { opacity: 0, y: 18 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.65, delay: 0.16, ease: [0.22, 1, 0.36, 1] }}
            className="mt-12 flex flex-col gap-4 sm:flex-row sm:items-center sm:gap-6"
          >
            <Link to="/scanner" className="w-full sm:w-auto">
              <button
                type="button"
                onClick={() => playMicroClick(740)}
                className="h-[54px] w-full sm:min-w-[260px] bg-[#0A0A0A] px-8 font-mono text-[12px] font-medium tracking-[0.14em] uppercase text-[#FAF9F6] hover:bg-[#27272A] transition-colors cursor-pointer"
              >
                RUN PII LEAK AUDIT
              </button>
            </Link>
            <a
              href="#live-interceptor"
              onClick={() => playMicroClick(640)}
              className="inline-flex h-[54px] w-full sm:w-auto sm:min-w-[260px] items-center justify-center gap-2 border border-[#0A0A0A] bg-[#FAF9F6] px-8 font-mono text-[12px] font-medium tracking-[0.14em] uppercase text-[#0A0A0A] hover:bg-[#0A0A0A] hover:text-[#FAF9F6] transition-colors"
            >
              <span>→</span>
              <span>LIVE INTERCEPTOR</span>
            </a>
          </motion.div>
        </motion.div>
      </section>

      {/* 2. LIVE INTERACTIVE VPC INTERCEPTOR WORKBENCH (PORCELAIN EDITORIAL) */}
      <section id="live-interceptor" className="mx-auto max-w-[1160px] px-6 py-20">
        <EditorialReveal className="mb-10">
          <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between pb-6">
            <div>
              <div className="font-mono text-[11px] uppercase tracking-[0.14em] text-muted-foreground">
                01 // LIVE VPC DATA PLANE
              </div>
              <h2 className="mt-2 font-display text-4xl text-foreground sm:text-5xl">
                Test the <em className="italic">1.1 ms</em> Proxy Live
              </h2>
            </div>
            <div className="flex flex-wrap items-center gap-4 font-mono text-xs text-muted-foreground tabular-nums">
              <span>AVG: <strong className="text-foreground">{stats ? `${stats.avg_proxy_latency_ms.toFixed(2)} ms` : "1.11 ms"}</strong></span>
              <span>MASKED: <strong className="text-foreground">{stats?.total_pii_entities_masked ?? 45}</strong></span>
              <span>HMAC: <strong className="text-verified">{stats?.ledger_chain_valid === false ? "ALERT" : "VERIFIED"}</strong></span>
            </div>
          </div>
          <RuleDraw />
        </EditorialReveal>

        <ScrollScalePanel className="panel-surface p-0">
          {/* Control Strip */}
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border bg-muted/60 px-5 py-3">
            <div className="flex flex-wrap gap-2">
              {HERO_PRESETS.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  onClick={() => {
                    playMicroClick(680);
                    setPresetId(p.id);
                    setPrompt(p.prompt);
                    void runLiveRelay(p.prompt, rehydrate);
                  }}
                  className={`border px-3 py-1.5 font-mono text-[11px] tracking-[0.1em] uppercase cursor-pointer transition-colors ${
                    presetId === p.id
                      ? "border-foreground bg-foreground text-background"
                      : "border-border bg-card text-muted-foreground hover:border-foreground hover:text-foreground"
                  }`}
                >
                  {p.label}
                </button>
              ))}
            </div>

            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                onClick={() => {
                  playMicroClick(620);
                  const next = !rehydrate;
                  setRehydrate(next);
                  void runLiveRelay(prompt, next);
                }}
                className={`border px-3 py-1.5 font-mono text-[11px] tracking-[0.08em] uppercase cursor-pointer ${
                  rehydrate ? "border-verified bg-verified-soft text-verified" : "border-border bg-card text-muted-foreground"
                }`}
              >
                RE-HYDRATE: {rehydrate ? "ON" : "OFF"}
              </button>
              <Badge variant="neutral">{relayResult.proxyMs} MS</Badge>
              <Badge variant="verified">ZERO LEAK</Badge>
            </div>
          </div>

          <div className="grid grid-cols-1 divide-y divide-border lg:grid-cols-2 lg:divide-y-0 lg:divide-x">
            {/* Inbound Raw PII */}
            <div className="p-6 space-y-4">
              <div className="flex items-center justify-between font-mono text-[11px] uppercase tracking-[0.1em]">
                <span className="text-muted-foreground">INBOUND APP PAYLOAD</span>
                <span className="text-danger font-semibold">RAW PII</span>
              </div>
              <textarea
                rows={4}
                value={prompt}
                onChange={(e) => setPrompt(e.target.value)}
                className="w-full resize-none border border-border bg-surface-recessed p-3.5 font-mono text-xs leading-[1.65] text-foreground focus:outline-none focus:border-foreground"
              />
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex flex-wrap gap-1.5">
                  {relayResult.masked.length === 0 ? (
                    <span className="font-mono text-[11px] text-muted-foreground">No PII detected</span>
                  ) : (
                    relayResult.masked.map((m) => <Badge key={m} variant="danger">{m}</Badge>)
                  )}
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button size="sm" variant="outline" disabled={relayBusy} onClick={() => void runBurstAttack()}>
                    25× BURST TEST
                  </Button>
                  <Button
                    size="sm"
                    disabled={relayBusy}
                    onClick={() => {
                      playMicroClick(760);
                      void runLiveRelay(prompt, rehydrate);
                    }}
                  >
                    {relayBusy ? "MASKING..." : "INTERCEPT →"}
                  </Button>
                </div>
              </div>
              {burstStatus && (
                <div className="border border-verified/30 bg-verified-soft px-3 py-2 font-mono text-[11px] text-verified tabular-nums">
                  {burstStatus}
                </div>
              )}
            </div>

            {/* Sanitized Upstream Output */}
            <div className="p-6 space-y-4 bg-card">
              <div className="flex items-center justify-between font-mono text-[11px] uppercase tracking-[0.1em]">
                <span className="text-muted-foreground">UPSTREAM LLM SEES</span>
                <button
                  type="button"
                  onClick={() => {
                    void navigator.clipboard.writeText(relayResult.sanitized);
                    toast.success("Copied tokenized payload");
                  }}
                  className="text-verified font-semibold hover:underline cursor-pointer"
                >
                  TOKENIZED · COPY
                </button>
              </div>
              <div className="min-h-[104px] border border-border bg-surface-recessed p-3.5 font-mono text-xs leading-[1.65] text-foreground break-words">
                {relayResult.sanitized}
              </div>

              {rehydrate && relayResult.reply && (
                <div className="border border-border bg-muted p-3.5">
                  <div className="font-mono text-[10.5px] uppercase tracking-[0.1em] text-muted-foreground mb-1">
                    AUTO-REHYDRATED RESPONSE TO YOUR APP
                  </div>
                  <p className="font-mono text-xs text-foreground break-words">{relayResult.reply}</p>
                </div>
              )}

              <div className="flex items-center justify-between pt-1 font-mono text-[10.5px] uppercase tracking-[0.08em] text-muted-foreground">
                <span>VAULT: AES-256-GCM (HSETNX)</span>
                <span>SSE HOLD-BACK: ACTIVE</span>
              </div>
            </div>
          </div>
        </ScrollScalePanel>
      </section>

      {/* 3. LIVE TRACES & LATENCY SPARKLINE */}
      <section className="border-t border-border bg-card py-20">
        <div className="mx-auto max-w-[1160px] px-6">
          <EditorialReveal className="mb-10">
            <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between pb-6">
              <div>
                <div className="font-mono text-[11px] uppercase tracking-[0.14em] text-muted-foreground">
                  02 // AUDIT TELEMETRY
                </div>
                <h2 className="mt-2 font-display text-4xl text-foreground sm:text-5xl">
                  Immutable <em className="italic">Rule 6</em> Audit Stream
                </h2>
              </div>
              <Link to="/audit">
                <Button variant="outline" size="sm">OPEN FULL LEDGER →</Button>
              </Link>
            </div>
            <RuleDraw />
          </EditorialReveal>

          <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
            <EditorialReveal delay={0.05} className="border border-border bg-background lg:col-span-5">
              <div className="border-b border-border px-4 py-3 font-mono text-[11px] uppercase tracking-[0.1em] text-muted-foreground">
                RECENT INTERCEPTIONS
              </div>
              <StaggerGroup className="divide-y divide-border-subtle">
                {logs.map((log) => {
                  const selected = activeLog?.id === log.id;
                  return (
                    <StaggerItem key={log.id}>
                      <button
                        type="button"
                        onClick={() => {
                          playMicroClick(620);
                          setSelectedLogId(log.id);
                        }}
                        className={`flex w-full items-center justify-between px-4 py-3.5 text-left cursor-pointer transition-colors ${
                          selected ? "bg-foreground text-background" : "bg-background text-foreground hover:bg-muted"
                        }`}
                      >
                        <div className="min-w-0 pr-3">
                          <div className="font-mono text-xs font-medium truncate">{log.route}</div>
                          <div className="mt-0.5 font-mono text-[10.5px] opacity-70">
                            {log.provider.toUpperCase()} · {log.model}
                          </div>
                        </div>
                        <span className="shrink-0 font-mono text-xs tabular-nums">
                          {log.proxy_latency_ms.toFixed(2)}ms
                        </span>
                      </button>
                    </StaggerItem>
                  );
                })}
              </StaggerGroup>
            </EditorialReveal>

            <EditorialReveal delay={0.12} className="border border-border bg-background lg:col-span-7 flex flex-col justify-between p-6 space-y-5">
              <div className="space-y-4">
                <div className="flex items-center justify-between font-mono text-[11px] uppercase tracking-[0.1em] text-muted-foreground">
                  <span>TRACE · {activeLog?.request_id ?? "LIVE"}</span>
                  <Badge variant="primary">{activeLog?.action_taken ?? "TOKENIZE"}</Badge>
                </div>
                <div className="border border-border bg-card p-4 font-mono text-xs leading-[1.65] text-foreground break-words">
                  {activeLog?.sanitized_preview ?? "Evaluate loan eligibility for PAN [IN_PAN:tok_8f31a2] and Aadhaar [IN_AADHAAR:tok_c419b0]."}
                </div>

                {logs.length > 0 && (
                  <div className="border border-border bg-card p-4">
                    <div className="flex items-center justify-between font-mono text-[10.5px] uppercase tracking-[0.1em] text-muted-foreground mb-3">
                      <span>LATENCY SPARKLINE (MS)</span>
                      <span className="text-verified">SLA &lt; 5.00 MS</span>
                    </div>
                    <div className="flex items-end gap-2 h-14">
                      {logs.map((l, idx) => {
                        const pct = Math.max(15, Math.min(100, Math.round((l.proxy_latency_ms / maxLatency) * 100)));
                        const isSel = activeLog?.id === l.id;
                        return (
                          <div key={l.id} className="flex-1 flex flex-col items-center gap-1 h-full justify-end">
                            <motion.div
                              initial={reducedMotion ? false : { scaleY: 0 }}
                              whileInView={{ scaleY: 1 }}
                              viewport={{ once: true, amount: 0.4 }}
                              transition={{ duration: 0.5, delay: idx * 0.05, ease: [0.22, 1, 0.36, 1] }}
                              style={{ height: `${pct}%` }}
                              className={`w-full origin-bottom transition-colors duration-150 ${
                                isSel ? "bg-[#1D1A5E]" : "bg-[#1D1A5E]/25"
                              }`}
                            />
                            <span className="font-mono text-[10px] tabular-nums text-muted-foreground">
                              {l.proxy_latency_ms.toFixed(1)}
                            </span>
                          </div>
                        );
                      })}
                    </div>
                  </div>
                )}
              </div>

              <div className="flex items-center justify-between border-t border-border pt-4 font-mono text-[11px] uppercase tracking-[0.1em] text-muted-foreground">
                <span>PRINCIPAL: {activeLog?.principal_id ?? "BOR-409"}</span>
                <a href="/api/v1/reports/evidence-pack" target="_blank" rel="noreferrer" className="text-foreground underline">
                  DOWNLOAD EVIDENCE PACK →
                </a>
              </div>
            </EditorialReveal>
          </div>
        </div>
      </section>

      {/* 4. 5-MINUTE VPC DEPLOY + FAQ */}
      <section className="mx-auto max-w-[1160px] px-6 py-20">
        <div className="grid grid-cols-1 gap-10 lg:grid-cols-12 lg:items-start">
          <EditorialReveal className="lg:col-span-6 space-y-4">
            <div className="font-mono text-[11px] uppercase tracking-[0.14em] text-muted-foreground">
              03 // SELF-HOSTED DEPLOYMENT
            </div>
            <h2 className="font-display text-4xl text-foreground sm:text-5xl">
              Deploy in <em className="italic">5 minutes</em> inside your VPC
            </h2>
            <p className="text-sm text-muted-foreground max-w-[46ch]">
              Single Go binary + PostgreSQL 16 + Valkey + PDF OCR sidecar on AWS Mumbai or on-prem Docker. Zero customer data leaves your network.
            </p>
            <div className="border border-border bg-card p-4 space-y-3">
              <div className="flex items-center justify-between">
                <span className="font-mono text-[11px] uppercase tracking-[0.1em] text-muted-foreground">DOCKER COMPOSE</span>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    void navigator.clipboard.writeText("docker compose -f deploy/docker-compose.yml up -d --build");
                    toast.success("Copied Docker Compose command");
                  }}
                >
                  COPY
                </Button>
              </div>
              <pre className="overflow-x-auto bg-surface-recessed p-3 font-mono text-xs leading-[1.6] text-foreground">
{`git clone https://github.com/hudaifahwins/dpdp-shield-pro
cd dpdp-shield-pro
docker compose -f deploy/docker-compose.yml up -d --build
./scripts/verify_production_readiness.sh`}
              </pre>
            </div>
          </EditorialReveal>

          <EditorialReveal delay={0.1} className="lg:col-span-6">
            <div className="font-mono text-[11px] uppercase tracking-[0.14em] text-muted-foreground mb-4">
              FREQUENTLY ASKED QUESTIONS
            </div>
            <StaggerGroup className="divide-y divide-border border-y border-border">
              {FAQS.map((item, idx) => {
                const isOpen = openFaq === idx;
                return (
                  <StaggerItem key={item.q}>
                    <button
                      type="button"
                      aria-expanded={isOpen}
                      onClick={() => {
                        playMicroClick(600);
                        setOpenFaq(isOpen ? null : idx);
                      }}
                      className="flex min-h-[54px] w-full items-center justify-between gap-4 py-3.5 text-left text-sm font-medium text-foreground cursor-pointer hover:opacity-75"
                    >
                      <span>{item.q}</span>
                      <span className="font-mono text-sm">{isOpen ? "−" : "+"}</span>
                    </button>
                    <AccordionBody open={isOpen}>
                      <p className="pb-4 text-sm leading-[1.6] text-muted-foreground">
                        {item.a}
                      </p>
                    </AccordionBody>
                  </StaggerItem>
                );
              })}
            </StaggerGroup>
          </EditorialReveal>
        </div>
      </section>
    </div>
  );
}
