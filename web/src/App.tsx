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
import {
  LayoutDashboard,
  Shield,
  ScrollText,
  FileScan,
  Languages,
  Inbox,
  Siren,
  Moon,
  Sun,
  Menu,
  X,
} from "lucide-react";
import { Toaster } from "sonner";
import { Overview } from "@/routes/Overview";
import { ProxyPolicies } from "@/routes/ProxyPolicies";
import { AuditLedger } from "@/routes/AuditLedger";
import { DocumentRedactor } from "@/routes/DocumentRedactor";
import { NoticesSDK } from "@/routes/NoticesSDK";
import { DSARQueue } from "@/routes/DSARQueue";
import { BreachRunbooks } from "@/routes/BreachRunbooks";

const NAV = [
  { to: "/", label: "Overview", icon: LayoutDashboard },
  { to: "/proxy", label: "AI PII Proxy & Policies", icon: Shield },
  { to: "/audit", label: "Audit Traces & Ledger", icon: ScrollText },
  { to: "/redactor", label: "Document Redactor", icon: FileScan },
  { to: "/notices", label: "Notices & SDK", icon: Languages },
  { to: "/dsar", label: "DSAR & Grievance", icon: Inbox },
  { to: "/breaches", label: "Breach Runbooks", icon: Siren },
];

function ShellLayout() {
  const [dark, setDark] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const pathname = useRouterState({ select: (s) => s.location.pathname });

  useEffect(() => {
    document.documentElement.classList.toggle("dark", dark);
  }, [dark]);

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col lg:flex-row">
      {/* Mobile Header */}
      <header className="flex items-center justify-between border-b border-border bg-card px-4 py-3 lg:hidden">
        <div className="flex items-center gap-2 font-semibold text-sm">
          <span className="inline-flex h-6 w-6 items-center justify-center rounded bg-primary text-primary-foreground text-xs font-bold">R</span>
          Rakshak AI
        </div>
        <div className="flex items-center gap-2">
          <button
            aria-label="Toggle Dark Mode"
            onClick={() => setDark(!dark)}
            className="rounded-md border border-border p-1.5 text-muted-foreground hover:text-foreground cursor-pointer"
          >
            {dark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </button>
          <button
            aria-label="Toggle Menu"
            onClick={() => setMobileOpen(!mobileOpen)}
            className="rounded-md border border-border p-1.5 text-muted-foreground hover:text-foreground cursor-pointer"
          >
            {mobileOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
          </button>
        </div>
      </header>

      {/* Sidebar */}
      <aside
        className={`${
          mobileOpen ? "block" : "hidden"
        } w-full shrink-0 border-b border-border bg-card lg:block lg:w-64 lg:border-b-0 lg:border-r`}
      >
        <div className="hidden items-center justify-between border-b border-border px-5 py-4 lg:flex">
          <div className="flex items-center gap-2.5">
            <span className="inline-flex h-7 w-7 items-center justify-center rounded-md bg-primary text-primary-foreground text-xs font-bold">R</span>
            <div>
              <div className="text-sm font-semibold leading-none">Rakshak AI</div>
              <div className="mt-0.5 text-[11px] text-muted-foreground">BYOC DPDP Control Plane</div>
            </div>
          </div>
          <button
            aria-label="Toggle Dark Mode"
            onClick={() => setDark(!dark)}
            className="rounded-md border border-border p-1.5 text-muted-foreground hover:text-foreground cursor-pointer"
          >
            {dark ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
          </button>
        </div>

        <nav className="space-y-1 p-3">
          {NAV.map((item) => {
            const Icon = item.icon;
            const active = pathname === item.to;
            return (
              <Link
                key={item.to}
                to={item.to}
                onClick={() => setMobileOpen(false)}
                className={`flex items-center gap-2.5 rounded-md px-3 py-2 text-sm font-medium transition-colors ${
                  active ? "bg-primary/10 text-primary" : "text-muted-foreground hover:bg-muted hover:text-foreground"
                }`}
              >
                <Icon className="h-4 w-4 shrink-0" />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </nav>

        <div className="mx-3 mt-4 rounded-md border border-border bg-muted/40 p-3 text-xs">
          <div className="font-medium text-foreground">AWS Mumbai (ap-south-1)</div>
          <div className="mt-0.5 text-muted-foreground">Zero external egress · Rule 6 365d</div>
        </div>
      </aside>

      {/* Main Content */}
      <main className="flex-1 min-w-0 p-5 lg:p-8">
        <div className="mx-auto max-w-6xl">
          <Outlet />
        </div>
      </main>
      <Toaster position="bottom-right" richColors />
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
