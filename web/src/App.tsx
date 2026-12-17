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
import { ScrollProgressRail } from "@/components/ScrollMotion";
import { api } from "@/lib/api";
import { playMicroClick } from "@/lib/sound";

const NAV = [
  { to: "/", label: "OVERVIEW" },
  { to: "/scanner", label: "AUDIT" },
  { to: "/proxy", label: "PROXY" },
  { to: "/audit", label: "LEDGER" },
  { to: "/redactor", label: "REDACTOR" },
  { to: "/notices", label: "NOTICES" },
  { to: "/dsar", label: "DSAR" },
  { to: "/breaches", label: "BREACHES" },
];

function PixelShieldMark() {
  return (
    <svg width="20" height="20" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
      <rect x="2" y="6" width="4" height="4" />
      <rect x="6" y="2" width="4" height="4" />
      <rect x="10" y="2" width="4" height="4" />
      <rect x="6" y="10" width="4" height="4" />
      <rect x="10" y="6" width="4" height="4" />
      <rect x="14" y="6" width="4" height="4" />
      <rect x="6" y="14" width="4" height="4" />
      <rect x="10" y="14" width="4" height="4" />
    </svg>
  );
}

function ShellLayout() {
  const [dark, setDark] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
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
      <ScrollProgressRail />
      {/* Top Solid Black Announcement Bar (Composio Signature) */}
      <div className="bg-[#0A0A0A] text-[#FAF9F6]">
        <div className="mx-auto flex h-9 max-w-[1280px] items-center justify-center gap-3 px-4 text-xs">
          <span className="text-[#D4D4D8] truncate">
            DPDP Rules 2025 enforcement hits May 13, 2027 — 1.1 ms self-hosted VPC AI PII Firewall
          </span>
          <Link
            to="/scanner"
            className="shrink-0 font-semibold text-white hover:underline inline-flex items-center gap-1"
          >
            Run Audit ↗
          </Link>
        </div>
      </div>

      {/* Minimal Architectural Header */}
      <header className="sticky top-0 z-40 border-b border-border-subtle/70 bg-background/85 backdrop-blur-md">
        <div className="mx-auto flex h-16 max-w-[1280px] items-center justify-between gap-4 px-6">
          <Link
            to="/"
            className="flex items-center gap-2.5 text-[20px] font-bold tracking-[-0.03em] text-foreground"
          >
            <PixelShieldMark />
            <span>Rakshak</span>
          </Link>

          <nav className="hidden items-center gap-6 lg:flex" aria-label="Primary">
            {NAV.map((item) => {
              const active = pathname === item.to;
              return (
                <Link
                  key={item.to}
                  to={item.to}
                  onClick={() => playMicroClick(620)}
                  className={`font-mono text-[11.5px] tracking-[0.12em] uppercase transition-colors duration-150 ${
                    active
                      ? "text-foreground font-semibold underline decoration-foreground underline-offset-8"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {item.label}
                </Link>
              );
            })}
          </nav>

          <div className="flex items-center gap-2.5">
            <button
              type="button"
              onClick={() => {
                playMicroClick(720);
                setCmdOpen(true);
              }}
              className="hidden sm:inline-flex h-9 items-center border border-border bg-card px-2.5 font-mono text-[11px] text-muted-foreground hover:border-foreground hover:text-foreground cursor-pointer"
            >
              ⌘K
            </button>
            <a
              href="/api/v1/reports/evidence-pack"
              target="_blank"
              rel="noreferrer"
              className="hidden sm:inline-flex h-9 items-center justify-center bg-[#0A0A0A] px-4 font-mono text-[11px] font-medium tracking-[0.12em] uppercase text-[#FAF9F6] hover:opacity-85 transition-opacity"
            >
              EVIDENCE PACK
            </a>
            <button
              type="button"
              aria-expanded={mobileOpen}
              onClick={() => setMobileOpen((v) => !v)}
              className="inline-flex h-9 min-w-[44px] items-center justify-center border border-border bg-card px-3 font-mono text-[11px] uppercase lg:hidden cursor-pointer"
            >
              {mobileOpen ? "CLOSE" : "MENU"}
            </button>
          </div>
        </div>

        {mobileOpen && (
          <div className="border-t border-border bg-card px-6 py-4 lg:hidden">
            <div className="flex flex-col gap-1.5">
              {NAV.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  onClick={() => setMobileOpen(false)}
                  className={`py-2 font-mono text-xs tracking-[0.12em] uppercase ${
                    pathname === item.to ? "text-foreground font-semibold" : "text-muted-foreground"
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
          <div className="mx-auto max-w-md px-6 py-24">
            <div className="panel-surface p-8 space-y-5">
              <div className="font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
                PRODUCTION ACCESS GATE
              </div>
              <h1 className="font-display text-4xl text-foreground">Sign in to Rakshak</h1>
              <p className="text-sm text-muted-foreground">
                Enter your tenant API key or bootstrap key to mint an HttpOnly HMAC-signed operator session.
              </p>
              <form onSubmit={handleLogin} className="space-y-3">
                <input
                  type="password"
                  value={loginKey}
                  onChange={(e) => setLoginKey(e.target.value)}
                  placeholder="rsk_live_..."
                  required
                  className="w-full h-11 border border-foreground bg-card px-3 font-mono text-xs text-foreground focus:outline-none"
                />
                {loginErr && <div className="font-mono text-xs text-danger">{loginErr}</div>}
                <button
                  type="submit"
                  className="w-full h-11 bg-[#0A0A0A] font-mono text-xs tracking-[0.12em] uppercase text-[#FAF9F6] cursor-pointer"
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

      <footer className="border-t border-border bg-card">
        <div className="mx-auto flex max-w-[1280px] flex-col gap-4 px-6 py-8 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="flex items-center gap-2 font-bold text-sm tracking-[-0.02em] text-foreground">
              <PixelShieldMark />
              <span>Rakshak AI</span>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              1.1 ms self-hosted Go VPC PII firewall &amp; India DPDP Rules 2025 compliance plane.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-6 font-mono text-[11px] tracking-[0.1em] uppercase text-muted-foreground">
            <Link to="/scanner" className="hover:text-foreground">AUDIT</Link>
            <Link to="/proxy" className="hover:text-foreground">PROXY</Link>
            <Link to="/audit" className="hover:text-foreground">LEDGER</Link>
            <a href="/metrics" target="_blank" rel="noreferrer" className="hover:text-foreground">/METRICS</a>
            <a href="/privacy-portal" target="_blank" rel="noreferrer" className="hover:text-foreground">PORTAL</a>
          </div>
        </div>
      </footer>

      <CommandPalette
        open={cmdOpen}
        onClose={() => setCmdOpen(false)}
        onToggleDark={() => setDark((v) => !v)}
      />
      <Toaster theme={dark ? "dark" : "light"} position="bottom-right" />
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
