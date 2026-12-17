package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rakshak-ai/rakshak-dpdp/internal/auth"
	"github.com/rakshak-ai/rakshak-dpdp/internal/compliance"
	"github.com/rakshak-ai/rakshak-dpdp/internal/config"
	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
	"github.com/rakshak-ai/rakshak-dpdp/internal/nerclient"
	"github.com/rakshak-ai/rakshak-dpdp/internal/proxy"
	"github.com/rakshak-ai/rakshak-dpdp/internal/ui"
	"github.com/rakshak-ai/rakshak-dpdp/internal/vault"
)

// BuildServer constructs the complete HTTP handler for Rakshak AI (used by main and E2E tests).
func BuildServer(cfg *config.Config, store *db.Store, v *vault.Vault, ner *nerclient.Client, requireProxyKey bool) http.Handler {
	authenticator := auth.NewAuthenticator(cfg.DefaultTenantID, cfg.AdminBootstrapKey, func(keyHash string) (string, auth.Role, int, bool) {
		tid, role, rpm, ok := store.LookupAPIKey(keyHash)
		return tid, auth.Role(role), rpm, ok
	}).WithSessionSecret(cfg.SessionSecret)

	gw := proxy.NewGateway(cfg, store, v, ner)
	ch := &compliance.Handler{
		Cfg:   cfg,
		Store: store,
		Auth:  authenticator,
		NER:   ner,
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(corsMiddleware)
	r.Use(securityHeadersMiddleware)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"rakshak-ai"}`))
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ctxPing, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := store.Ping(ctxPing); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "not_ready", "db": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":       "ready",
			"db":           "ok",
			"env":          cfg.Env,
			"dev_embedded": cfg.DevEmbedded,
		})
	})

	r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
		m := gw.MetricsSnapshot()
		stats, _ := store.GetDashboardStats(r.Context(), cfg.DefaultTenantID)
		chainValid := 0
		if stats.LedgerChainValid {
			chainValid = 1
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w,
			"# HELP rakshak_proxy_requests_total Total AI proxy requests handled since startup.\n"+
				"# TYPE rakshak_proxy_requests_total counter\n"+
				"rakshak_proxy_requests_total %d\n"+
				"# HELP rakshak_pii_entities_masked_total Total PII/secret entities masked since startup.\n"+
				"# TYPE rakshak_pii_entities_masked_total counter\n"+
				"rakshak_pii_entities_masked_total %d\n"+
				"# HELP rakshak_fail_closed_blocks_total Total fail-closed 503 blocks on strict NER outage.\n"+
				"# TYPE rakshak_fail_closed_blocks_total counter\n"+
				"rakshak_fail_closed_blocks_total %d\n"+
				"# HELP rakshak_audit_logs_dropped_total Total Rule 6 audit logs dropped due to buffer saturation.\n"+
				"# TYPE rakshak_audit_logs_dropped_total counter\n"+
				"rakshak_audit_logs_dropped_total %d\n"+
				"# HELP rakshak_ledger_chain_valid Cryptographic HMAC consent ledger verification status (1=valid, 0=tampered).\n"+
				"# TYPE rakshak_ledger_chain_valid gauge\n"+
				"rakshak_ledger_chain_valid %d\n"+
				"# HELP rakshak_avg_proxy_latency_ms Rolling average proxy latency in milliseconds.\n"+
				"# TYPE rakshak_avg_proxy_latency_ms gauge\n"+
				"rakshak_avg_proxy_latency_ms %.3f\n",
			m.TotalRequests, m.TotalEntitiesMasked, m.FailClosedBlocks, m.DroppedAudits, chainValid, stats.AvgProxyLatencyMs,
		)
	})

	// Helper to authenticate and optionally enforce roles
	withAuth := func(reqKey bool, allowed []auth.Role, fn func(http.ResponseWriter, *http.Request, auth.Principal)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			p, code, msg := authenticator.AuthenticateRequest(r, reqKey)
			if code != 0 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(code)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
				return
			}
			if len(allowed) > 0 && !auth.RequireRoles(p.Role, allowed...) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "insufficient RBAC role"})
				return
			}
			fn(w, r, p)
		}
	}

	// In staging/production (or when DevEmbedded is false), never allow unauthenticated control-plane access.
	requireAdminKey := !strings.EqualFold(cfg.Env, "development") || !cfg.DevEmbedded

	// Data Plane: OpenAI / Anthropic / Gemini reverse proxy & Document Redaction
	proxyHandler := withAuth(requireProxyKey, nil, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		gw.HandleProxy(w, r, p)
	})
	r.Post("/v1/chat/completions", proxyHandler)
	r.Post("/v1/responses", proxyHandler)
	r.Post("/v1/messages", proxyHandler)
	r.Post("/v1beta/*", proxyHandler)
	r.Post("/v1/documents/redact", withAuth(requireAdminKey, nil, ch.RedactDocument))

	// Control Plane: Compliance API (/api/v1/*)
	r.Route("/api/v1", func(api chi.Router) {
		api.Post("/auth/login", ch.AuthLogin)
		api.Post("/auth/logout", ch.AuthLogout)
		api.Get("/auth/me", withAuth(requireAdminKey, nil, ch.AuthMe))

		api.Get("/api-keys", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer, auth.RoleAuditor}, ch.ListAPIKeys))
		api.Post("/api-keys", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner}, ch.CreateAPIKey))
		api.Delete("/api-keys/{id}", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner}, ch.RevokeAPIKey))

		api.Post("/scanner/audit", withAuth(requireAdminKey, nil, ch.RunLeakAudit))

		api.Get("/dashboard/stats", withAuth(requireAdminKey, nil, ch.GetStats))
		// Public end-user widget & /privacy-portal endpoints (rate-limited per IP, strictly scoped to default tenant)
		api.Get("/notices", withAuth(false, nil, ch.ListNotices))
		api.Post("/notices", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO}, ch.CreateNotice))
		api.Post("/consent", withAuth(false, nil, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
			ch.RecordConsent(w, r, p, "GRANT")
		}))
		api.Post("/withdraw", withAuth(false, nil, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
			ch.RecordConsent(w, r, p, "WITHDRAW")
		}))
		api.Get("/ledger", withAuth(requireAdminKey, nil, ch.ListLedger))
		api.Get("/ledger/verify-chain", withAuth(requireAdminKey, nil, ch.VerifyChain))
		api.Get("/principal/{id}/summary", withAuth(requireAdminKey, nil, ch.PrincipalSummary))

		api.Post("/portal/requests", withAuth(false, nil, ch.CreateDSAR))
		api.Get("/requests", withAuth(requireAdminKey, nil, ch.ListDSAR))
		api.Patch("/requests/{id}", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO}, ch.PatchDSAR))

		api.Get("/processors", withAuth(requireAdminKey, nil, ch.ListProcessors))
		api.Post("/processors", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.CreateProcessor))
		api.Delete("/processors/{id}", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.DeleteProcessor))
		api.Post("/processors/{id}/test-ping", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.TestPingProcessor))
		api.Post("/retention/run-sweep", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO}, ch.RunRetentionSweep))

		api.Get("/incidents", withAuth(requireAdminKey, nil, ch.ListIncidents))
		api.Post("/incidents", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.CreateIncident))
		api.Patch("/incidents/{id}", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.PatchIncident))
		api.Get("/incidents/{id}/certin-report", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer, auth.RoleAuditor}, ch.ExportCertInReport))

		api.Get("/reports/evidence-pack", withAuth(requireAdminKey, nil, ch.EvidencePack))
		api.Get("/policies", withAuth(requireAdminKey, nil, ch.ListPolicies))
		api.Post("/policies", withAuth(requireAdminKey, []auth.Role{auth.RoleOwner, auth.RoleEngineer}, ch.SavePolicy))
		api.Get("/audit-logs", withAuth(requireAdminKey, nil, ch.ListAuditLogs))
		api.Get("/audit-logs/export.csv", withAuth(requireAdminKey, nil, ch.ExportAuditCSV))
	})

	// Embedded React SPA + /privacy-portal + /dpdp-consent.js
	dist := ui.Dist()
	fileServer := http.FileServer(http.FS(dist))
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		path := strings.TrimPrefix(req.URL.Path, "/")
		if path == "dpdp-consent.js" {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		}
		if path != "" {
			if _, err := fs.Stat(dist, path); err == nil {
				fileServer.ServeHTTP(w, req)
				return
			}
		}
		// Serve portal.html for /privacy-portal if present, else index.html (SPA fallback)
		target := "index.html"
		if strings.HasPrefix(path, "privacy-portal") {
			if _, err := fs.Stat(dist, "portal.html"); err == nil {
				target = "portal.html"
			}
		}
		b, err := fs.ReadFile(dist, target)
		if err != nil {
			http.Error(w, "UI bundle not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	})

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	allowedOrigin := strings.TrimSpace(os.Getenv("RAKSHAK_CORS_ORIGINS"))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		isPublicWidget := r.URL.Path == "/dpdp-consent.js" ||
			r.URL.Path == "/api/v1/notices" ||
			r.URL.Path == "/api/v1/consent" ||
			r.URL.Path == "/api/v1/withdraw" ||
			r.URL.Path == "/api/v1/portal/requests"
		if origin != "" {
			if allowedOrigin != "" {
				w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			} else if isPublicWidget {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Rakshak-Key, X-Upstream-Authorization")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'")
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config error", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	store, err := db.Open(ctx, cfg.DevEmbedded, cfg.DatabaseURL, cfg.SQLitePath, cfg.HMACSecret, cfg.DefaultTenantID)
	if err != nil {
		slog.Error("database error", "err", err)
		os.Exit(1)
	}
	defer store.Close()

	v, err := vault.New(cfg.MasterKEKHex, cfg.RedisURL, time.Duration(cfg.VaultTTLMinutes)*time.Minute)
	if err != nil {
		slog.Error("vault error", "err", err)
		os.Exit(1)
	}
	defer func() { _ = v.Close() }()

	ner := nerclient.New(cfg.NERServiceURL, 1500*time.Millisecond)
	requireProxyKey := !strings.EqualFold(cfg.Env, "development") || !cfg.DevEmbedded
	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           BuildServer(cfg, store, v, ner, requireProxyKey),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("Rakshak AI listening", "addr", "http://"+cfg.ListenAddr, "dev_embedded", cfg.DevEmbedded, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	// Start automated Rule 8 retention sweep worker (every 6 hours, cancelled on graceful shutdown)
	cronCtx, cronCancel := context.WithCancel(context.Background())
	defer cronCancel()
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-cronCtx.Done():
				return
			case <-ticker.C:
				c, cancel := context.WithTimeout(cronCtx, 30*time.Second)
				warned, purged, err := store.RunRetentionSweep(c, cfg.DefaultTenantID, cfg.RetentionNoticeDays)
				cancel()
				if err != nil {
					slog.Warn("automated Rule 8 retention sweep error", "err", err)
				} else if warned > 0 || purged > 0 {
					slog.Info("automated Rule 8 sweep completed", "warned", warned, "purged", purged)
				}
			}
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	cronCancel()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}
