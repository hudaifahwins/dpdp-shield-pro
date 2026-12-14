package main

import (
	"context"
	"encoding/json"
	"io/fs"
	"log"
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
	})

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
	r.Use(securityHeadersMiddleware)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"rakshak-ai"}`))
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

	// Data Plane: OpenAI / Anthropic / Gemini reverse proxy & Document Redaction
	proxyHandler := withAuth(requireProxyKey, nil, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		gw.HandleProxy(w, r, p.TenantID)
	})
	r.Post("/v1/chat/completions", proxyHandler)
	r.Post("/v1/responses", proxyHandler)
	r.Post("/v1/messages", proxyHandler)
	r.Post("/v1beta/*", proxyHandler)
	r.Post("/v1/documents/redact", withAuth(false, nil, ch.RedactDocument))

	// Control Plane: Compliance API (/api/v1/*)
	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/dashboard/stats", withAuth(false, nil, ch.GetStats))
		api.Get("/notices", withAuth(false, nil, ch.ListNotices))
		api.Post("/notices", withAuth(false, []auth.Role{auth.RoleOwner, auth.RoleDPO}, ch.CreateNotice))
		api.Post("/consent", withAuth(false, nil, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
			ch.RecordConsent(w, r, p, "GRANT")
		}))
		api.Post("/withdraw", withAuth(false, nil, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
			ch.RecordConsent(w, r, p, "WITHDRAW")
		}))
		api.Get("/ledger", withAuth(false, nil, ch.ListLedger))
		api.Get("/ledger/verify-chain", withAuth(false, nil, ch.VerifyChain))
		api.Get("/principal/{id}/summary", withAuth(false, nil, ch.PrincipalSummary))

		api.Post("/portal/requests", withAuth(false, nil, ch.CreateDSAR))
		api.Get("/requests", withAuth(false, nil, ch.ListDSAR))
		api.Patch("/requests/{id}", withAuth(false, []auth.Role{auth.RoleOwner, auth.RoleDPO}, ch.PatchDSAR))

		api.Get("/processors", withAuth(false, nil, ch.ListProcessors))
		api.Post("/processors/{id}/test-ping", withAuth(false, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.TestPingProcessor))
		api.Post("/retention/run-sweep", withAuth(false, []auth.Role{auth.RoleOwner, auth.RoleDPO}, ch.RunRetentionSweep))

		api.Get("/incidents", withAuth(false, nil, ch.ListIncidents))
		api.Post("/incidents", withAuth(false, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.CreateIncident))
		api.Patch("/incidents/{id}", withAuth(false, []auth.Role{auth.RoleOwner, auth.RoleDPO, auth.RoleEngineer}, ch.PatchIncident))

		api.Get("/reports/evidence-pack", withAuth(false, nil, ch.EvidencePack))
		api.Get("/policies", withAuth(false, nil, ch.ListPolicies))
		api.Post("/policies", withAuth(false, []auth.Role{auth.RoleOwner, auth.RoleEngineer}, ch.SavePolicy))
		api.Get("/audit-logs", withAuth(false, nil, ch.ListAuditLogs))
		api.Get("/audit-logs/export.csv", withAuth(false, nil, ch.ExportAuditCSV))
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

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	ctx := context.Background()
	store, err := db.Open(ctx, cfg.DevEmbedded, cfg.DatabaseURL, cfg.SQLitePath, cfg.HMACSecret, cfg.DefaultTenantID)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer store.Close()

	v, err := vault.New(cfg.MasterKEKHex, cfg.RedisURL, time.Duration(cfg.VaultTTLMinutes)*time.Minute)
	if err != nil {
		log.Fatalf("vault error: %v", err)
	}
	defer func() { _ = v.Close() }()

	ner := nerclient.New(cfg.NERServiceURL, 1500*time.Millisecond)
	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           BuildServer(cfg, store, v, ner, false),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Rakshak AI listening on http://%s (dev_embedded=%v)", cfg.ListenAddr, cfg.DevEmbedded)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}
