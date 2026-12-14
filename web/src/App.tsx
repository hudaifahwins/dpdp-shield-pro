import { useEffect, useState } from "react";
import {
  createRootRoute,
  createRoute,
  createRouter,
  Link,
  Outlet,
  RouterProvider,
  useNavigate,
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

const NAV = [
  { to: "/", label: "Overview", shortcut: "G O" },
  { to: "/proxy", label: "AI Proxy & Policies", shortcut: "G P" },
  { to: "/audit", label: "Audit & Ledger", shortcut: "G A" },
  { to: "/redactor", label: "Document Redactor", shortcut: "G R" },
  { to: "/notices", label: "Notices & SDK", shortcut: "G N" },
  { to: "/dsar", label: "DSAR Queue", shortcut: "G D" },
  { to: "/breaches", label: "Breach Runbooks", shortcut: "G B" },
];

function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [q, setQ] = useState("");
  const navigate = useNavigate();

  if (!open) return null;

  const actions = [
    ...NAV.map((n) => ({
      id: n.to,
      label: `Go to ${n.label}`,
      hint: n.shortcut,
      run: () => navigate({ to: n.to }),
    })),
    {
      id: "evidence",
      label: "Download Bank InfoSec Evidence Pack",
      hint: "HTML/A4",
      run: () => window.open("/api/v1/reports/evidence-pack", "_blank"),
    },
    {
      id: "portal",
      label: "Open Data Principal /privacy-portal",
      hint: "External",
      run: () => window.open("/privacy-portal", "_blank"),
    },
  ].filter((a) => a.label.toLowerCase().includes(q.toLowerCase()));

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/65 pt-24 px-4"
      onClick={onClose}
    >
      <div
        className="panel-surface w-full max-w-lg rounded-md overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="border-b border-border px-3.5 py-2.5">
          <input
            autoFocus
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Jump to view or run compliance action..."
            className="w-full bg-transparent text-sm text-foreground placeholder:text-muted-foreground focus:outline-none"
          />
        </div>
        <div className="max-h-72 overflow-y-auto divide-y divide-border-subtle">
          {actions.map((a) => (
            <button
              key={a.id}
              onClick={() => {
                a.run();
                onClose();
                setQ("");
              }}
              className="flex w-full items-center justify-between px-3.5 py-2.5 text-left text-xs hover:bg-muted cursor-pointer"
            >
              <span className="font-medium text-foreground">{a.label}</span>
              <span className="font-mono text-[11px] text-muted-foreground">{a.hint}</span>
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}

function ShellLayout() {
  const [light, setLight] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
  const pathname = useRouterState({ select: (s) => s.location.pathname });

  useEffect(() => {
    document.documentElement.classList.toggle("light", light);
  }, [light]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setCmdOpen((v) => !v);
      } else if (e.key === "Escape") {
        setCmdOpen(false);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <header className="border-b border-border bg-surface-recessed">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
          <div className="flex items-center gap-3">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" aria-hidden="true" className="shrink-0 text-primary">
              <path d="M12 2.5L20 6V12.2C20 16.9 16.6 20.6 12 22C7.4 20.6 4 16.9 4 12.2V6L12 2.5Z" stroke="currentColor" strokeWidth="1.75" />
              <path d="M8.5 12.2L10.9 14.6L15.8 9.6" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
            <div className="flex items-baseline gap-2.5">
              <span className="text-sm font-semibold tracking-[-0.02em]">Rakshak AI</span>
              <span className="hidden text-xs text-muted-foreground sm:inline">BYOC AI PII Proxy &amp; DPDP 2025</span>
            </div>
          </div>

          <div className="flex items-center gap-2.5">
            <button
              onClick={() => setCmdOpen(true)}
              className="hidden items-center gap-3 rounded border border-border bg-card px-2.5 py-1 text-xs text-muted-foreground hover:text-foreground hover:border-primary/40 transition-colors duration-150 sm:inline-flex cursor-pointer"
            >
              <span>Command</span>
              <kbd className="font-mono text-[10px] text-foreground/80">Ctrl K</kbd>
            </button>
            <span className="hidden items-center gap-1.5 rounded border border-border bg-card px-2.5 py-1 font-mono text-[11px] text-muted-foreground md:inline-flex">
              <span className="h-1.5 w-1.5 rounded-full bg-verified" />
              ap-south-1 · KMS CMK
            </span>
            <button
              aria-label="Toggle Theme"
              onClick={() => setLight(!light)}
              className="rounded border border-border bg-card px-2.5 py-1 text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-muted transition-colors duration-150 cursor-pointer"
            >
              {light ? "Dark" : "Light"}
            </button>
          </div>
        </div>

        <nav className="mx-auto flex max-w-6xl items-center gap-1 overflow-x-auto px-4 sm:px-6" aria-label="Primary">
          {NAV.map((item) => {
            const active = pathname === item.to;
            return (
              <Link
                key={item.to}
                to={item.to}
                className={`shrink-0 border-b-2 px-3 py-2.5 text-xs font-medium transition-colors duration-150 ${
                  active
                    ? "border-primary text-foreground"
                    : "border-transparent text-muted-foreground hover:text-foreground"
                }`}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>
      </header>

      <main className="flex-1 min-w-0 px-4 py-6 sm:px-6">
        <div className="mx-auto max-w-6xl">
          <Outlet />
        </div>
      </main>
      <CommandPalette open={cmdOpen} onClose={() => setCmdOpen(false)} />
      <Toaster theme={light ? "light" : "dark"} position="bottom-right" richColors />
    </div>
  );
}

const rootRoute = createRootRoute({ component: ShellLayout });
const indexRoute = createRoute({ getParentRoute: () => rootRoute, path: "/", component: Overview });
const proxyRoute = createRoute({ getParentRoute: () => rootRoute, path: "/proxy", component: ProxyPolicies });
const auditRoute = createRoute({ getParentRoute: () => rootRoute, path: "/audit", component: AuditLedger });
const redactorRoute = createRoute({ getParentRoute: () => rootRoute, path: "/redactor", component: DocumentRedactor });
const noticesRoute = createRoute({ getParentRoute: () => rootRoute, path: "/notices", component: NoticesSDK });
const dsarRoute = createRoute({ getParentRoute: () => rootRoute, path: "/dsar", component: DSARQueue });
const breachesRoute = createRoute({ getParentRoute: () => rootRoute, path: "/breaches", component: BreachRunbooks });

const routeTree = rootRoute.addChildren([indexRoute, proxyRoute, auditRoute, redactorRoute, noticesRoute, dsarRoute, breachesRoute]);
const router = createRouter({ routeTree });

export default function App() {
  return <RouterProvider router={router} />;
}
