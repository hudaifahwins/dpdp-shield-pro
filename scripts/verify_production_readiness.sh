#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${RAKSHAK_BASE_URL:-http://127.0.0.1:8080}"
API_KEY="${RAKSHAK_ADMIN_API_KEY:-rsk_live_demo_admin_key_2026_dpdp_shield}"

echo "==> 1. Checking /healthz and /readyz on ${BASE_URL}"
curl -sf "${BASE_URL}/healthz" | grep -q '"ok"'
curl -sf "${BASE_URL}/readyz" | grep -q '"ready"'
echo "    PASS: healthz & readyz"

echo "==> 2. Checking Prometheus /metrics"
curl -sf "${BASE_URL}/metrics" | grep -q 'rakshak_proxy_requests_total'
echo "    PASS: Prometheus metrics exposed"

echo "==> 3. Running live PII Interception & Re-hydration check (/v1/chat/completions)"
RESP=$(curl -sf -X POST "${BASE_URL}/v1/chat/completions" \
  -H "Authorization: Bearer ${API_KEY}" \
  -H "Content-Type: application/json" \
  -H "X-Rakshak-Rehydrate: false" \
  -d '{"model":"gpt-4o-mini","messages":[{"role":"user","content":"Approve PAN ABCPD1234F mobile +91 9876543210"}]}')
echo "${RESP}" | grep -q 'IN_PAN:tok_'
echo "${RESP}" | grep -vq 'ABCPD1234F'
echo "    PASS: Raw Indian PII stripped & tokenized"

echo "==> 4. Verifying Cryptographic Consent Ledger HMAC Chain"
curl -sf -H "Authorization: Bearer ${API_KEY}" "${BASE_URL}/api/v1/ledger/verify-chain" | grep -q '"valid":true'
echo "    PASS: HMAC-SHA256 ledger verified"

echo "==> 5. Running DPDP Statutory PII Leak Exposure Audit"
curl -sf -X POST "${BASE_URL}/api/v1/scanner/audit" \
  -H "Authorization: Bearer ${API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"company_name":"Staging Verification","raw_text":"PAN ABCPD1234F Aadhaar 4991 1866 5246"}' | grep -q '"risk_score"'
echo "    PASS: Executive Leak Audit operational"

echo "==> 6. Verifying SSRF Protection on Processor Registration"
CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/api/v1/processors" \
  -H "Authorization: Bearer ${API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"name":"ssrf-probe","webhook_url":"http://169.254.169.254/latest/meta-data/"}')
if [ "${CODE}" != "400" ]; then
  echo "    FAIL: expected 400 on SSRF probe, got ${CODE}"
  exit 1
fi
echo "    PASS: SSRF blocked (HTTP 400)"

echo "ALL PRODUCTION READINESS CHECKS PASSED."
