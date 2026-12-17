import { useEffect, useState } from "react";
import { useNavigate } from "@tanstack/react-router";
import { toast } from "sonner";
import { api } from "@/lib/api";
import { playMicroClick } from "@/lib/sound";

interface CmdItem {
  id: string;
  label: string;
  group: string;
  hint: string;
  run: () => void;
}

export function CommandPalette({
  open,
  onClose,
  onToggleDark,
}: {
  open: boolean;
  onClose: () => void;
  onToggleDark: () => void;
}) {
  const [query, setQuery] = useState("");
  const [idx, setIdx] = useState(0);
  const navigate = useNavigate();

  const items: CmdItem[] = [
    { id: "nav-overview", group: "NAV", label: "Overview — Tactical Command Deck", hint: "/", run: () => void navigate({ to: "/" }) },
    { id: "nav-scanner", group: "NAV", label: "Audit — PII Leak Exposure Scanner & API Keys", hint: "/scanner", run: () => void navigate({ to: "/scanner" }) },
    { id: "nav-proxy", group: "NAV", label: "Proxy — Live AI PII Firewall & Policy DSL", hint: "/proxy", run: () => void navigate({ to: "/proxy" }) },
    { id: "nav-audit", group: "NAV", label: "Ledger — HMAC Consent Chain & Rule 8 Retention", hint: "/audit", run: () => void navigate({ to: "/audit" }) },
    { id: "nav-redactor", group: "NAV", label: "Redactor — PDF & Image OCR Redaction", hint: "/redactor", run: () => void navigate({ to: "/redactor" }) },
    { id: "nav-notices", group: "NAV", label: "Notices — Multilingual Rule 3 Consent & SDK", hint: "/notices", run: () => void navigate({ to: "/notices" }) },
    { id: "nav-dsar", group: "NAV", label: "DSAR — Erasure & Grievance Queue", hint: "/dsar", run: () => void navigate({ to: "/dsar" }) },
    { id: "nav-breaches", group: "NAV", label: "Breaches — 6h CERT-In / 72h DPDP Runbooks", hint: "/breaches", run: () => void navigate({ to: "/breaches" }) },
    {
      id: "act-verify",
      group: "EXEC",
      label: "Verify Cryptographic HMAC Consent Ledger",
      hint: "API",
      run: () => {
        void api.verifyChain().then((r) => toast.success(`HMAC Chain: ${r.valid ? "VERIFIED" : "TAMPERED"} (${r.count} blocks)`));
      },
    },
    {
      id: "act-probe",
      group: "EXEC",
      label: "Fire Live PII Firewall Probe (PAN + Mobile)",
      hint: "PROXY",
      run: () => {
        void fetch("/v1/chat/completions", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ model: "gpt-4o-mini", messages: [{ role: "user", content: "Approve PAN ABCPD1234F mobile +91 9876543210" }] }),
        }).then((r) => {
          const ms = r.headers.get("X-Rakshak-Proxy-Ms") || "?";
          const masked = r.headers.get("X-Rakshak-Entities-Masked") || "none";
          toast.success(`Intercepted in ${ms} ms · Masked: ${masked}`);
        });
      },
    },
    {
      id: "act-evidence",
      group: "EXEC",
      label: "Open Bank InfoSec Evidence Pack",
      hint: "REPORT",
      run: () => window.open("/api/v1/reports/evidence-pack", "_blank"),
    },
    { id: "act-theme", group: "SYS", label: "Toggle Stealth Dark / Swiss Light Mode", hint: "THEME", run: onToggleDark },
  ];

  const filtered = items.filter(
    (it) =>
      it.label.toLowerCase().includes(query.toLowerCase()) ||
      it.group.toLowerCase().includes(query.toLowerCase())
  );

  useEffect(() => {
    setIdx(0);
  }, [query, open]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "ArrowDown") {
        e.preventDefault();
        setIdx((v) => (filtered.length ? (v + 1) % filtered.length : 0));
      } else if (e.key === "ArrowUp") {
        e.preventDefault();
        setIdx((v) => (filtered.length ? (v - 1 + filtered.length) % filtered.length : 0));
      } else if (e.key === "Enter" && filtered[idx]) {
        e.preventDefault();
        playMicroClick(760);
        filtered[idx].run();
        onClose();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, filtered, idx, onClose]);

  if (!open) return null;

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/75 backdrop-blur-sm pt-24 px-4"
      onClick={onClose}
    >
      <div
        className="w-full max-w-xl overflow-hidden rounded-[12px] border border-primary/35 bg-card shadow-[0_24px_80px_rgba(0,0,0,0.85),0_0_32px_rgba(0,255,148,0.12)]"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-border bg-surface-recessed px-4 py-2.5">
          <span className="font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-primary">
            &gt;_ RAKSHAK COMMAND DECK
          </span>
          <span className="font-mono text-[10px] text-muted-foreground">ESC TO CLOSE</span>
        </div>
        <div className="p-3 border-b border-border">
          <input
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Execute command or jump to module..."
            className="w-full rounded-[7px] bg-surface-recessed px-3 py-2.5 font-mono text-xs text-foreground border border-border focus:outline-none focus:border-primary"
          />
        </div>
        <div className="max-h-80 overflow-y-auto divide-y divide-border-subtle">
          {filtered.length === 0 ? (
            <div className="p-4 font-mono text-xs text-muted-foreground">No matching commands.</div>
          ) : (
            filtered.map((it, i) => (
              <button
                key={it.id}
                type="button"
                onClick={() => {
                  playMicroClick(760);
                  it.run();
                  onClose();
                }}
                className={`w-full flex items-center justify-between px-4 py-3 text-left cursor-pointer transition-colors ${
                  i === idx ? "bg-verified-soft text-foreground" : "bg-card text-muted-foreground hover:bg-muted/60 hover:text-foreground"
                }`}
              >
                <div className="flex items-center gap-2.5">
                  <span className="rounded bg-muted px-1.5 py-0.5 font-mono text-[10px] font-bold uppercase text-primary">
                    {it.group}
                  </span>
                  <span className="text-xs font-medium">{it.label}</span>
                </div>
                <span className="font-mono text-[10px] uppercase text-muted-foreground">{it.hint}</span>
              </button>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
