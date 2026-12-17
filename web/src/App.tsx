import { useEffect, useState } from "react";
import {
  createRootRoute,
  createRoute,
  createRouter,
  Link,
  Outlet,
  RouterProvider,
  useRouterState,
} from "@tanstack/react-router";
import { Toaster } from "sonner";
import { Overview } from "@/routes/Overview";
import { ProxyPolicies } from "@/routes/ProxyPolicies";
import { AuditLedger } from "@/routes/AuditLedger";
import { DocumentRedactor } from "@/routes/DocumentRedactor";
import { NoticesSDK } from "@/routes/NoticesSDK";
import { DSARQueue } from "@/routes/DSARQueue";
import { BreachRunbooks } from "@/routes/BreachRunbooks";
import { AccessScanner } from "@/routes/AccessScanner";
import { CommandPalette } from "@/components/CommandPalette";
import { api } from "@/lib/api";
import { isSoundMuted, playMicroClick, toggleSoundMute } from "@/lib/sound";

const NAV = [
  { to: "/", label: "Overview" },
  { to: "/scanner", label: "Audit" },
  { to: "/proxy", label: "Proxy" },
  { to: "/audit", label: "Ledger" },
  { to: "/redactor", label: "Redactor" },
  { to: "/notices", label: "Notices" },
  { to: "/dsar", label: "DSAR" },
  { to: "/breaches", label: "Breaches" },
];

function BrandMark() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <rect x="2" y="2" width="20" height="20" rx="5" stroke="currentColor" strokeWidth="1.75" opacity="0.35" />
      <path d="M8 7V17M16 7V17" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" />
      <circle cx="12" cy="12" r="2.6" fill="#00FF94" />
    </svg>
  );
}

function ShellLayout() {
  const [dark, setDark] = useState(true);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
  const [muted, setMuted] = useState(isSoundMuted());
  const [authRequired, setAuthRequired] = useState(false);
  const [loginKey, setLoginKey] = useState("");
  const [loginErr, setLoginErr] = useState("");
  const pathname = useRouterState({ select: (s) => s.location.pathname });

  useEffect(() => {
    api.authMe().then(() => setAuthRequired(false)).catch(() => setAuthRequired(true));
  }, []);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoginErr("");
    try {
      await api.authLogin(loginKey.trim());
      setAuthRequired(false);
      setLoginKey("");
      window.location.reload();
    } catch (err) {
      setLoginErr(err instanceof Error ? err.message : "Invalid API key");
    }
  };

  useEffect(() => {
    document.documentElement.classList.toggle("dark", dark);
  }, [dark]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setMobileOpen(false);
        setCmdOpen(false);
      }
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        playMicroClick(720);
        setCmdOpen((v) => !v);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      {/* Top Tactical Telemetry Strip */}
      <div className="border-b border-border bg-surface-recessed/90">
        <div className="mx-auto flex h-8 max-w-[1280px] items-center justify-between px-5 font-mono text-[10.5px] tracking-[0.08em] uppercase text-muted-foreground">
          <div className="flex items-center gap-3">
            <span className="inline-flex items-center gap-1.5 text-primary font-semibold">
              <span className="h-1.5 w-1.5 rounded-full bg-primary live-dot" />
              PROXY ARMED
            </span>
            <span className="hidden sm:inline opacity-40">/</span>
            <span className="hidden sm:inline">NODE: AP-SOUTH-1</span>
            <span className="hidden md:inline opacity-40">/</span>
            <span className="hidden md:inline">DATA PLANE: GO 1.25 · ZERO-EGRESS VPC</span>
          </div>
          <div className="flex items-center gap-3 tabular-nums">
            <span>DPDP 2025 · 13 MAY 2027</span>
          </div>
        </div>
      </div>

      {/* Frosted Obsidian Navigation Header */}
      <header className="sticky top-0 z-40 border-b border-border bg-background/85 backdrop-blur-md">
        <div className="mx-auto flex h-14 max-w-[1280px] items-center justify-between gap-4 px-5">
          <div className="flex items-center gap-6">
            <Link
              to="/"
              className="flex items-center gap-2.5 font-display text-[17px] font-bold tracking-[-0.03em] text-foreground"
            >
              <BrandMark />
              <span>RAKSHAK</span>
              <span className="rounded border border-primary/35 bg-verified-soft px-1.5 py-0.5 font-mono text-[10px] font-semibold tracking-[0.08em] text-primary">
                v2.5
              </span>
            </Link>

            <nav className="hidden items-center gap-1 lg:flex" aria-label="Primary">
              {NAV.map((item) => {
                const active = pathname === item.to;
                return (
                  <Link
                    key={item.to}
                    to={item.to}
                    onClick={() => playMicroClick(620)}
                    className={`rounded-[6px] px-2.5 py-1.5 font-mono text-[11.5px] font-medium uppercase tracking-[0.06em] transition-colors duration-150 ${
                      active
                        ? "bg-muted text-primary border border-primary/30"
                        : "text-muted-foreground hover:bg-muted/60 hover:text-foreground border border-transparent"
                    }`}
                  >
                    {item.label}
                  </Link>
                );
              })}
            </nav>
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => {
                playMicroClick(720);
                setCmdOpen(true);
              }}
              className="hidden sm:inline-flex h-8 items-center gap-1.5 rounded-[6px] border border-border bg-muted/70 px-2.5 font-mono text-[11px] font-semibold text-muted-foreground hover:border-primary/50 hover:text-primary cursor-pointer"
            >
              <span>⌘K</span>
            </button>
            <button
              type="button"
              onClick={() => setMuted(toggleSoundMute())}
              className="hidden md:inline-flex h-8 items-center rounded-[6px] border border-border bg-surface-recessed px-2.5 font-mono text-[10.5px] font-semibold uppercase text-muted-foreground hover:text-foreground cursor-pointer"
            >
              {muted ? "SFX:OFF" : "SFX:ON"}
            </button>
            <button
              type="button"
              onClick={() => {
                playMicroClick(600);
                setDark((v) => !v);
              }}
              className="h-8 rounded-[6px] border border-border bg-surface-recessed px-2.5 font-mono text-[10.5px] font-semibold uppercase text-muted-foreground hover:text-foreground cursor-pointer"
            >
              {dark ? "LIGHT" : "STEALTH"}
            </button>
            <a
              href="/api/v1/reports/evidence-pack"
              target="_blank"
              rel="noreferrer"
              className="hidden sm:inline-flex h-8 items-center justify-center rounded-[6px] bg-primary px-3 font-mono text-[11px] font-bold uppercase tracking-[0.06em] text-primary-foreground shadow-[0_0_18px_rgba(0,255,148,0.2)] hover:brightness-110 transition-all"
            >
              EVIDENCE PACK
            </a>
            <button
              type="button"
              aria-expanded={mobileOpen}
              onClick={() => setMobileOpen((v) => !v)}
              className="inline-flex h-9 min-w-[44px] items-center justify-center rounded-[6px] border border-border bg-muted px-3 font-mono text-[11px] font-bold uppercase lg:hidden cursor-pointer"
            >
              {mobileOpen ? "CLOSE" : "MENU"}
            </button>
          </div>
        </div>

        {mobileOpen && (
          <div className="border-t border-border bg-card px-5 py-4 lg:hidden">
            <div className="flex flex-col gap-1">
              {NAV.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  onClick={() => setMobileOpen(false)}
                  className={`flex h-10 items-center rounded-[6px] px-3 font-mono text-xs font-semibold uppercase ${
                    pathname === item.to ? "bg-verified-soft text-primary" : "text-muted-foreground"
                  }`}
                >
                  {item.label}
                </Link>
              ))}
            </div>
          </div>
        )}
      </header>

      <main className="flex-1">
        {authRequired ? (
          <div className="mx-auto max-w-md px-5 py-20">
            <div className="panel-surface terminal-glow p-6 space-y-4">
              <div className="font-mono text-[11px] font-semibold uppercase tracking-[0.1em] text-primary">
                &gt;_ PRODUCTION ACCESS GATE // RBAC
              </div>
              <h1 className="font-display text-2xl text-foreground">Authenticate Operator Session</h1>
              <p className="text-xs text-muted-foreground">
                Provide your tenant API key or bootstrap key to mint an HttpOnly HMAC-signed session cookie.
              </p>
              <form onSubmit={handleLogin} className="space-y-3">
                <input
                  type="password"
                  value={loginKey}
                  onChange={(e) => setLoginKey(e.target.value)}
                  placeholder="rsk_live_..."
                  required
                  className="w-full h-10 rounded-[7px] border border-border bg-surface-recessed px-3 font-mono text-xs text-foreground focus:outline-none focus:border-primary"
                />
                {loginErr && <div className="font-mono text-xs font-semibold text-danger">{loginErr}</div>}
                <button
                  type="submit"
                  className="w-full h-10 rounded-[7px] bg-primary font-mono text-xs font-bold uppercase tracking-[0.06em] text-primary-foreground shadow-[0_0_20px_rgba(0,255,148,0.2)] cursor-pointer"
                >
                  AUTHENTICATE SESSION
                </button>
              </form>
            </div>
          </div>
        ) : (
          <div key={pathname} className="route-enter">
            <Outlet />
          </div>
        )}
      </main>

      <footer className="border-t border-border bg-surface-recessed/70">
        <div className="mx-auto flex max-w-[1280px] flex-col gap-4 px-5 py-7 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="font-mono text-xs font-bold uppercase tracking-[0.08em] text-foreground">
              RAKSHAK AI // ZERO-EGRESS VPC PII FIREWALL
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              Sub-2ms Go reverse proxy, Verhoeff/Mod-36/Luhn validators, AES-256-GCM token vault &amp; DPDP Rules 2025 compliance plane.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-5 font-mono text-[11px] font-semibold uppercase text-muted-foreground">
            <Link to="/scanner" className="hover:text-primary transition-colors">Audit</Link>
            <Link to="/proxy" className="hover:text-primary transition-colors">Proxy</Link>
            <Link to="/audit" className="hover:text-primary transition-colors">Ledger</Link>
            <a href="/metrics" target="_blank" rel="noreferrer" className="hover:text-primary transition-colors">/metrics</a>
            <a href="/privacy-portal" target="_blank" rel="noreferrer" className="hover:text-primary transition-colors">Portal</a>
          </div>
        </div>
      </footer>

      <CommandPalette
        open={cmdOpen}
        onClose={() => setCmdOpen(false)}
        onToggleDark={() => setDark((v) => !v)}
      />
      <Toaster theme={dark ? "dark" : "light"} position="bottom-right" richColors />
    </div>
  );
}

const rootRoute = createRootRoute({ component: ShellLayout });
const indexRoute = createRoute({ getParentRoute: () => rootRoute, path: "/", component: Overview });
const scannerRoute = createRoute({ getParentRoute: () => rootRoute, path: "/scanner", component: AccessScanner });
const proxyRoute = createRoute({ getParentRoute: () => rootRoute, path: "/proxy", component: ProxyPolicies });
const auditRoute = createRoute({ getParentRoute: () => rootRoute, path: "/audit", component: AuditLedger });
const redactorRoute = createRoute({ getParentRoute: () => rootRoute, path: "/redactor", component: DocumentRedactor });
const noticesRoute = createRoute({ getParentRoute: () => rootRoute, path: "/notices", component: NoticesSDK });
const dsarRoute = createRoute({ getParentRoute: () => rootRoute, path: "/dsar", component: DSARQueue });
const breachesRoute = createRoute({ getParentRoute: () => rootRoute, path: "/breaches", component: BreachRunbooks });

const routeTree = rootRoute.addChildren([indexRoute, scannerRoute, proxyRoute, auditRoute, redactorRoute, noticesRoute, dsarRoute, breachesRoute]);
const router = createRouter({ routeTree });

export default function App() {
  return <RouterProvider router={router} />;
}
