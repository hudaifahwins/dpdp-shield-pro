-- Rakshak AI: PostgreSQL 16 Schema with Row-Level Security (RLS),
-- serialized HMAC hash-chained consent ledger, and monthly partitioned audit logs.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    gstin TEXT NOT NULL DEFAULT '',
    region TEXT NOT NULL DEFAULT 'ap-south-1',
    kms_key_arn TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    email TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL CHECK (role IN ('owner','dpo','engineer','auditor')),
    oidc_sub TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    key_prefix TEXT NOT NULL,
    key_hash TEXT NOT NULL UNIQUE,
    scopes JSONB NOT NULL DEFAULT '["proxy:write","compliance:read"]'::jsonb,
    rate_limit_rpm INTEGER NOT NULL DEFAULT 600,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS proxy_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    version INTEGER NOT NULL DEFAULT 1,
    name TEXT NOT NULL,
    route_pattern TEXT NOT NULL,
    mode TEXT NOT NULL CHECK (mode IN ('essential','strict')),
    action TEXT NOT NULL CHECK (action IN ('tokenize','redact','block','shadow_audit')),
    fail_mode TEXT NOT NULL CHECK (fail_mode IN ('closed','open')),
    entities JSONB NOT NULL DEFAULT '["IN_AADHAAR","IN_PAN","IN_ABHA","IN_MOBILE","CREDIT_CARD","SECRET"]'::jsonb,
    allowlist_regexes JSONB NOT NULL DEFAULT '[]'::jsonb,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS consent_notices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    purpose_code TEXT NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    title TEXT NOT NULL,
    itemized_fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    translations JSONB NOT NULL DEFAULT '{}'::jsonb,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, purpose_code, version)
);

CREATE TABLE IF NOT EXISTS consent_ledger (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    seq_no BIGINT NOT NULL,
    principal_id TEXT NOT NULL,
    action TEXT NOT NULL CHECK (action IN ('GRANT','WITHDRAW')),
    purpose_code TEXT NOT NULL,
    notice_version INTEGER NOT NULL DEFAULT 1,
    language_code TEXT NOT NULL DEFAULT 'en',
    itemized_fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    channel TEXT NOT NULL DEFAULT 'web',
    abdm_artefact_id TEXT NOT NULL DEFAULT '',
    guardian_verified BOOLEAN NOT NULL DEFAULT FALSE,
    nominee_ref TEXT NOT NULL DEFAULT '',
    client_ip_masked TEXT NOT NULL DEFAULT '',
    prev_hash TEXT NOT NULL,
    record_hash TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, seq_no)
);

CREATE TABLE IF NOT EXISTS processing_audit_logs (
    id UUID NOT NULL DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    request_id TEXT NOT NULL,
    principal_id TEXT NOT NULL DEFAULT '',
    route TEXT NOT NULL,
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    policy_version INTEGER NOT NULL DEFAULT 1,
    action_taken TEXT NOT NULL,
    pii_counts JSONB NOT NULL DEFAULT '{}'::jsonb,
    proxy_latency_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
    ner_latency_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
    upstream_latency_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
    sanitized_preview TEXT NOT NULL DEFAULT '',
    legal_hold BOOLEAN NOT NULL DEFAULT FALSE,
    retain_until TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '365 days'),
    warning_sent_at TIMESTAMPTZ,
    purged_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE IF NOT EXISTS processing_audit_logs_default
    PARTITION OF processing_audit_logs DEFAULT;

CREATE INDEX IF NOT EXISTS idx_audit_retention
    ON processing_audit_logs (tenant_id, purged_at, legal_hold, retain_until);

CREATE TABLE IF NOT EXISTS dsar_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    principal_id TEXT NOT NULL,
    request_type TEXT NOT NULL CHECK (request_type IN ('ACCESS','CORRECTION','ERASURE','GRIEVANCE','NOMINATION')),
    purpose_code TEXT NOT NULL DEFAULT '',
    details TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('OPEN','IN_PROGRESS','WEBHOOKS_DISPATCHED','LEGAL_HOLD','RESOLVED')),
    legal_hold BOOLEAN NOT NULL DEFAULT FALSE,
    sla_due_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '90 days'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS downstream_processors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    webhook_url TEXT NOT NULL,
    dpa_signed BOOLEAN NOT NULL DEFAULT TRUE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    last_ping_status TEXT NOT NULL DEFAULT 'PENDING',
    last_ping_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS breach_incidents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    severity TEXT NOT NULL CHECK (severity IN ('LOW','MEDIUM','HIGH','CRITICAL')),
    detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cert_in_rbi_due_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '6 hours'),
    dpdp_board_due_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '72 hours'),
    affected_principals_count INTEGER NOT NULL DEFAULT 0,
    exposed_pii_types JSONB NOT NULL DEFAULT '[]'::jsonb,
    status TEXT NOT NULL CHECK (status IN ('INVESTIGATING','CONTAINED','CERT_IN_FILED','BOARD_FILED','CLOSED')),
    cert_in_submitted_at TIMESTAMPTZ,
    dpdp_submitted_at TIMESTAMPTZ,
    mitigation_notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Enable Row-Level Security (RLS) on all tenant-scoped tables
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE api_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE proxy_policies ENABLE ROW LEVEL SECURITY;
ALTER TABLE consent_notices ENABLE ROW LEVEL SECURITY;
ALTER TABLE consent_ledger ENABLE ROW LEVEL SECURITY;
ALTER TABLE processing_audit_logs ENABLE ROW LEVEL SECURITY;
ALTER TABLE dsar_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE downstream_processors ENABLE ROW LEVEL SECURITY;
ALTER TABLE breach_incidents ENABLE ROW LEVEL SECURITY;

DO $$
DECLARE
    t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'users','api_keys','proxy_policies','consent_notices',
        'consent_ledger','processing_audit_logs','dsar_requests',
        'downstream_processors','breach_incidents'
    ]
    LOOP
        EXECUTE format(
            'DROP POLICY IF EXISTS tenant_isolation_%I ON %I;
             CREATE POLICY tenant_isolation_%I ON %I
             USING (tenant_id::text = current_setting(''app.current_tenant_id'', true));',
            t, t, t, t
        );
    END LOOP;
END $$;
