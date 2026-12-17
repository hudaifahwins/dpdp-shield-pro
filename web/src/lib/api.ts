export interface DashboardStats {
  total_proxied_requests: number;
  total_pii_entities_masked: number;
  avg_proxy_latency_ms: number;
  active_consents: number;
  open_dsar_count: number;
  open_breach_count: number;
  ledger_chain_valid: boolean;
  ledger_entries_count: number;
  days_until_enforcement: number;
}

export interface ProxyPolicy {
  id: string;
  version: number;
  name: string;
  route_pattern: string;
  mode: "essential" | "strict";
  action: "tokenize" | "redact" | "block" | "shadow_audit";
  fail_mode: "closed" | "open";
  entities: string[];
  allowlist_regexes: string[];
  active: boolean;
}

export interface AuditLog {
  id: string;
  request_id: string;
  principal_id: string;
  route: string;
  provider: string;
  model: string;
  policy_version: number;
  action_taken: string;
  pii_counts: Record<string, number>;
  proxy_latency_ms: number;
  ner_latency_ms: number;
  upstream_latency_ms: number;
  sanitized_preview: string;
  legal_hold: boolean;
  retain_until: string;
  purged_at?: string;
  created_at: string;
}

export interface ConsentLedgerEntry {
  id: string;
  seq_no: number;
  principal_id: string;
  action: "GRANT" | "WITHDRAW";
  purpose_code: string;
  notice_version: number;
  language_code: string;
  channel: string;
  abdm_artefact_id: string;
  prev_hash: string;
  record_hash: string;
  created_at: string;
}

export interface ConsentNotice {
  id: string;
  purpose_code: string;
  version: number;
  title: string;
  itemized_fields: string[];
  translations: Record<string, { language_name: string; title: string; body: string; withdraw_text: string }>;
  active: boolean;
}

export interface DSARRequest {
  id: string;
  principal_id: string;
  request_type: "ACCESS" | "CORRECTION" | "ERASURE" | "GRIEVANCE" | "NOMINATION";
  purpose_code: string;
  details: string;
  status: "OPEN" | "IN_PROGRESS" | "WEBHOOKS_DISPATCHED" | "LEGAL_HOLD" | "RESOLVED";
  legal_hold: boolean;
  sla_due_at: string;
  created_at: string;
}

export interface DownstreamProcessor {
  id: string;
  name: string;
  category: string;
  webhook_url: string;
  dpa_signed: boolean;
  active: boolean;
  last_ping_status: string;
  last_ping_at?: string;
}

export interface BreachIncident {
  id: string;
  title: string;
  severity: "LOW" | "MEDIUM" | "HIGH" | "CRITICAL";
  detected_at: string;
  cert_in_rbi_due_at: string;
  dpdp_board_due_at: string;
  affected_principals_count: number;
  exposed_pii_types: string[];
  status: "INVESTIGATING" | "CONTAINED" | "CERT_IN_FILED" | "BOARD_FILED" | "CLOSED";
  mitigation_notes: string;
}

async function req<T>(url: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers || {});
  const savedKey = typeof window !== "undefined" ? window.localStorage.getItem("rakshak_api_key") : null;
  if (savedKey && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${savedKey}`);
  }
  const res = await fetch(url, { ...init, headers });
  if (!res.ok) {
    const txt = await res.text();
    throw new Error(txt || `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export const api = {
  stats: () => req<DashboardStats>("/api/v1/dashboard/stats"),
  policies: () => req<{ policies: ProxyPolicy[] }>("/api/v1/policies"),
  savePolicies: (dsl: string) =>
    req<{ saved: number; policies: ProxyPolicy[] }>("/api/v1/policies", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: dsl,
    }),
  auditLogs: () => req<{ logs: AuditLog[] }>("/api/v1/audit-logs"),
  ledger: () => req<{ entries: ConsentLedgerEntry[] }>("/api/v1/ledger"),
  verifyChain: () => req<{ valid: boolean; count: number; message: string }>("/api/v1/ledger/verify-chain"),
  runSweep: () => req<{ warnings_marked: number; records_purged: number }>("/api/v1/retention/run-sweep", { method: "POST" }),
  notices: () => req<{ notices: ConsentNotice[] }>("/api/v1/notices"),
  recordConsent: (action: "consent" | "withdraw", body: { principal_id: string; purpose_code: string; language_code: string }) =>
    req<ConsentLedgerEntry>(`/api/v1/${action}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  dsarRequests: () => req<{ requests: DSARRequest[] }>("/api/v1/requests"),
  createDSAR: (body: { principal_id: string; request_type: string; purpose_code: string; details: string }) =>
    req<DSARRequest>("/api/v1/portal/requests", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  patchDSAR: (id: string, body: { status?: string; legal_hold?: boolean }) =>
    req<{ id: string; status: string }>(`/api/v1/requests/${id}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  processors: () => req<{ processors: DownstreamProcessor[] }>("/api/v1/processors"),
  testPingProcessor: (id: string) => req<DownstreamProcessor>(`/api/v1/processors/${id}/test-ping`, { method: "POST" }),
  incidents: () => req<{ incidents: BreachIncident[] }>("/api/v1/incidents"),
  createIncident: (body: { title: string; severity: string; affected_principals_count: number; exposed_pii_types: string[]; mitigation_notes: string }) =>
    req<BreachIncident>("/api/v1/incidents", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  patchIncident: (id: string, body: { status: string; mitigation_notes?: string }) =>
    req<{ id: string; status: string }>(`/api/v1/incidents/${id}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  principalSummary: (id: string) => req<Record<string, unknown>>(`/api/v1/principal/${encodeURIComponent(id)}/summary`),
  authMe: () => req<{ authenticated: boolean; strict_auth: boolean; env: string; tenant_id: string; role: string; key_id: string }>("/api/v1/auth/me"),
  authLogin: (api_key: string) =>
    req<{ authenticated: boolean; tenant_id: string; role: string; key_id: string }>("/api/v1/auth/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ api_key }),
    }),
  authLogout: () => req<{ logged_out: boolean }>("/api/v1/auth/logout", { method: "POST" }),
  apiKeys: () =>
    req<{ api_keys: Array<{ id: string; name: string; key_prefix: string; scopes: string[]; rate_limit_rpm: number; revoked_at?: string; created_at: string }> }>("/api/v1/api-keys"),
  createApiKey: (body: { name: string; role: string; rate_limit_rpm: number }) =>
    req<{ api_key: { id: string; name: string; key_prefix: string }; secret_key: string; warning: string }>("/api/v1/api-keys", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  revokeApiKey: (id: string) => req<{ revoked: boolean; id: string }>(`/api/v1/api-keys/${encodeURIComponent(id)}`, { method: "DELETE" }),
  createProcessor: (body: { name: string; category: string; webhook_url: string; dpa_signed: boolean }) =>
    req<DownstreamProcessor>("/api/v1/processors", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  deleteProcessor: (id: string) => req<{ deleted: boolean; id: string }>(`/api/v1/processors/${encodeURIComponent(id)}`, { method: "DELETE" }),
  runLeakAudit: (body: { company_name: string; raw_text: string }) =>
    req<{
      company_name: string;
      samples_analyzed: number;
      samples_with_leaks: number;
      total_entities_found: number;
      entity_breakdown: Record<string, number>;
      risk_score: number;
      severity: string;
      statutory_exposure: string;
      recommended_dsl: string;
      samples: Array<{ index: number; leaks_found: number; entities: Record<string, number>; redacted: string }>;
      generated_at: string;
    }>("/api/v1/scanner/audit", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
};
