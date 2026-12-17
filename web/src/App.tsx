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

function ShellLayout() {
  const [dark, setDark] = useState(false);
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
      {/* Magazine Bold 3px Black-Rule Nav */}
      <header className="sticky top-0 z-40 border-b-[3px] border-border bg-background">
        <div className="mx-auto flex h-16 max-w-[1240px] items-center justify-between gap-4 px-5">
          <div className="flex items-center gap-6">
            <Link
              to="/"
              className="flex items-center gap-2 font-display text-2xl tracking-[0.02em] text-foreground"
            >
              <span className="inline-block bg-primary px-2 py-0.5 text-primary-foreground">RAKSHAK</span>
              <span>AI</span>
            </Link>

            <nav className="hidden items-center gap-1 md:flex" aria-label="Primary">
              {NAV.map((item) => {
                const active = pathname === item.to;
                return (
                  <Link
                    key={item.to}
                    to={item.to}
                    className={`px-3 py-1.5 font-display text-[17px] tracking-[0.03em] uppercase transition-colors duration-100 ${
                      active
                        ? "bg-foreground text-background"
                        : "text-muted-foreground hover:bg-primary hover:text-primary-foreground"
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
              className="hidden sm:inline-flex h-10 items-center border-[3px] border-border bg-secondary px-3 font-mono text-xs font-bold uppercase text-secondary-foreground hover:bg-primary hover:text-primary-foreground cursor-pointer"
            >
              ⌘K
            </button>
            <button
              type="button"
              onClick={() => setMuted(toggleSoundMute())}
              className="hidden md:inline-flex h-10 items-center border-[3px] border-border bg-card px-2.5 font-mono text-[11px] font-bold uppercase text-foreground hover:bg-muted cursor-pointer"
            >
              {muted ? "SFX:OFF" : "SFX:ON"}
            </button>
            <button
              type="button"
              onClick={() => {
                playMicroClick(600);
                setDark((v) => !v);
              }}
              className="h-10 border-[3px] border-border bg-card px-3 font-mono text-xs font-bold uppercase text-foreground hover:bg-secondary hover:text-secondary-foreground cursor-pointer"
            >
              {dark ? "LIGHT" : "NIGHT"}
            </button>
            <a
              href="/api/v1/reports/evidence-pack"
              target="_blank"
              rel="noreferrer"
              className="hidden sm:inline-flex h-10 items-center justify-center border-[3px] border-border bg-primary px-4 font-display text-base tracking-[0.04em] uppercase text-primary-foreground shadow-[4px_4px_0_var(--border)] hover:translate-x-[2px] hover:translate-y-[2px] hover:shadow-[2px_2px_0_var(--border)] transition-all duration-100"
            >
              EVIDENCE PACK
            </a>
            <button
              type="button"
              aria-expanded={mobileOpen}
              onClick={() => setMobileOpen((v) => !v)}
              className="inline-flex h-11 min-w-[44px] items-center justify-center border-[3px] border-border bg-card px-3 font-mono text-xs font-bold uppercase md:hidden cursor-pointer"
            >
              {mobileOpen ? "CLOSE" : "MENU"}
            </button>
          </div>
        </div>

        {mobileOpen && (
          <div className="border-t-[3px] border-border bg-card px-5 py-4 md:hidden">
            <div className="flex flex-col gap-1">
              {NAV.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  onClick={() => setMobileOpen(false)}
                  className={`flex h-11 items-center px-3 font-display text-lg uppercase ${
                    pathname === item.to ? "bg-foreground text-background" : "text-foreground"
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
            <div className="panel-surface p-6 space-y-4">
              <div className="font-mono text-xs font-bold uppercase text-primary">PRODUCTION ACCESS GATE // RBAC</div>
              <h1 className="font-display text-3xl text-foreground">SIGN IN TO RAKSHAK AI</h1>
              <p className="text-sm text-muted-foreground">
                Enter your tenant API key or bootstrap key to mint an HttpOnly signed operator session.
              </p>
              <form onSubmit={handleLogin} className="space-y-3">
                <input
                  type="password"
                  value={loginKey}
                  onChange={(e) => setLoginKey(e.target.value)}
                  placeholder="rsk_live_..."
                  required
                  className="w-full h-11 border-[3px] border-border bg-card px-3 font-mono text-sm text-foreground"
                />
                {loginErr && <div className="font-mono text-xs font-bold text-primary">{loginErr}</div>}
                <button
                  type="submit"
                  className="w-full h-11 border-[3px] border-border bg-primary font-display text-lg uppercase text-primary-foreground shadow-[4px_4px_0_var(--border)] cursor-pointer"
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

      <footer className="border-t-[3px] border-border bg-card">
        <div className="mx-auto flex max-w-[1240px] flex-col gap-4 px-5 py-8 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="font-display text-xl uppercase text-foreground">RAKSHAK AI · DPDP SHIELD PRO</div>
            <p className="mt-0.5 text-sm text-muted-foreground">
              Inline Indian PII reverse-proxy and DPDP Rules 2025 compliance workspace.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-5 font-mono text-xs font-bold uppercase text-foreground">
            <Link to="/proxy" className="underline decoration-primary decoration-[3px] underline-offset-4 hover:bg-secondary hover:text-secondary-foreground">Proxy</Link>
            <Link to="/audit" className="underline decoration-primary decoration-[3px] underline-offset-4 hover:bg-secondary hover:text-secondary-foreground">Ledger</Link>
            <Link to="/notices" className="underline decoration-primary decoration-[3px] underline-offset-4 hover:bg-secondary hover:text-secondary-foreground">Notices</Link>
            <a href="/privacy-portal" target="_blank" rel="noreferrer" className="underline decoration-primary decoration-[3px] underline-offset-4 hover:bg-secondary hover:text-secondary-foreground">Portal</a>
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
const proxyRoute = createRoute({ getParentRoute: () => rootRoute, path: "/proxy", component: ProxyPolicies });
const auditRoute = createRoute({ getParentRoute: () => rootRoute, path: "/audit", component: AuditLedger });
const redactorRoute = createRoute({ getParentRoute: () => rootRoute, path: "/redactor", component: DocumentRedactor });
const noticesRoute = createRoute({ getParentRoute: () => rootRoute, path: "/notices", component: NoticesSDK });
const scannerRoute = createRoute({ getParentRoute: () => rootRoute, path: "/scanner", component: AccessScanner });
const dsarRoute = createRoute({ getParentRoute: () => rootRoute, path: "/dsar", component: DSARQueue });
const breachesRoute = createRoute({ getParentRoute: () => rootRoute, path: "/breaches", component: BreachRunbooks });

const routeTree = rootRoute.addChildren([indexRoute, scannerRoute, proxyRoute, auditRoute, redactorRoute, noticesRoute, dsarRoute, breachesRoute]);
const router = createRouter({ routeTree });

export default function App() {
  return <RouterProvider router={router} />;
}
