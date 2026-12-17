# STATE.md
- **Goal:** Startup-grade, sellable (₹25k–₹75k/mo) Rakshak AI VPC AI PII Gateway & DPDP Rules 2025 Compliance Suite.
- **Done:**
  - Fixed `deploy/Dockerfile` (`golang:1.25-alpine`), wired `RAKSHAK_SIDECAR_SECRET` in `deploy/docker-compose.yml`.
  - Added 60-second copy-paste Python/Node OpenAI SDK snippets on `/scanner`.
  - Added unit tests for `internal/config`, `internal/policy`, `internal/vault` (8 Go packages now passing under `-race`).
  - Verified: `p99=0.977 ms` (`p50=0.305 ms`), `verify_production_readiness.sh` 6/6 PASS, Playwright 0 errors / 0 overflow across all 9 routes (`/` to `/privacy-portal`) at `1440x900` and `390x844`.
  - Generated & exported editable Figma LinkedIn poster (`2160x2700` 2x PNG in `docs/rakshak_linkedin_poster_2x.png`).
- **Active Error:** None.
- **Next Step:** Commit & push final startup-hardening changes to `origin/main` when ready.
