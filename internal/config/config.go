package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds strict RAKSHAK_-prefixed runtime configuration.
type Config struct {
	Env              string // development | staging | production
	ListenAddr       string
	DatabaseURL      string
	DevEmbedded      bool
	SQLitePath       string
	RedisURL         string
	MasterKEKHex     string // 64 hex chars (32 bytes AES-256)
	HMACSecret       string // >= 24 chars
	SessionSecret    string // >= 24 chars
	AdminBootstrapKey string
	NERServiceURL    string // unix:///tmp/rakshak-ner.sock or http://127.0.0.1:8090
	UpstreamOpenAI   string
	UpstreamAnthropic string
	UpstreamGemini   string
	DefaultTenantID  string
	VaultTTLMinutes  int
	AuditBufferSize  int
	RetentionNoticeDays int
}

var weakSecrets = map[string]bool{
	"":                        true,
	"changeme":                true,
	"secret":                  true,
	"dev-secret":              true,
	"rakshak-dev-secret":      true,
	"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef": true,
}

// Load reads configuration from RAKSHAK_* environment variables and validates production invariants.
func Load() (*Config, error) {
	cfg := &Config{
		Env:                 getEnv("RAKSHAK_ENV", "development"),
		ListenAddr:          getEnv("RAKSHAK_LISTEN_ADDR", "127.0.0.1:8080"),
		DatabaseURL:         getEnv("RAKSHAK_DATABASE_URL", ""),
		DevEmbedded:         getEnvBool("RAKSHAK_DEV_EMBEDDED", true),
		SQLitePath:          getEnv("RAKSHAK_SQLITE_PATH", "./rakshak_dev.db"),
		RedisURL:            getEnv("RAKSHAK_REDIS_URL", ""),
		MasterKEKHex:        getEnv("RAKSHAK_MASTER_KEK_HEX", "a7f3c91d4e8b206f5c1a9d3e7b4f8201c6d9e2a4b7f0135892a4c6e8d0f1b3a5"),
		HMACSecret:          getEnv("RAKSHAK_HMAC_SECRET", "rakshak-local-dev-hmac-key-2026-not-for-prod"),
		SessionSecret:       getEnv("RAKSHAK_SESSION_SECRET", "rakshak-local-dev-session-key-2026-not-for-prod"),
		AdminBootstrapKey:   getEnv("RAKSHAK_ADMIN_API_KEY", "rsk_live_demo_admin_key_2026_dpdp_shield"),
		NERServiceURL:       getEnv("RAKSHAK_NER_URL", "http://127.0.0.1:8090"),
		UpstreamOpenAI:      getEnv("RAKSHAK_UPSTREAM_OPENAI", "https://api.openai.com"),
		UpstreamAnthropic:   getEnv("RAKSHAK_UPSTREAM_ANTHROPIC", "https://api.anthropic.com"),
		UpstreamGemini:      getEnv("RAKSHAK_UPSTREAM_GEMINI", "https://generativelanguage.googleapis.com"),
		DefaultTenantID:     getEnv("RAKSHAK_DEFAULT_TENANT_ID", "11111111-1111-1111-1111-111111111111"),
		VaultTTLMinutes:     getEnvInt("RAKSHAK_VAULT_TTL_MINUTES", 30),
		AuditBufferSize:     getEnvInt("RAKSHAK_AUDIT_BUFFER_SIZE", 2048),
		RetentionNoticeDays: getEnvInt("RAKSHAK_RETENTION_NOTICE_DAYS", 15),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate enforces strict production security invariants.
func (c *Config) Validate() error {
	isProd := strings.EqualFold(c.Env, "production")
	if len(c.MasterKEKHex) != 64 {
		return fmt.Errorf("RAKSHAK_MASTER_KEK_HEX must be 64 hex chars (32 bytes), got %d", len(c.MasterKEKHex))
	}
	if isProd {
		if c.DevEmbedded {
			return errors.New("RAKSHAK_DEV_EMBEDDED=true is forbidden when RAKSHAK_ENV=production")
		}
		if c.DatabaseURL == "" {
			return errors.New("RAKSHAK_DATABASE_URL is required in production")
		}
		if isWeakOrDefault(c.HMACSecret) || strings.Contains(c.HMACSecret, "not-for-prod") {
			return errors.New("RAKSHAK_HMAC_SECRET is weak or uses development default in production")
		}
		if isWeakOrDefault(c.SessionSecret) || strings.Contains(c.SessionSecret, "not-for-prod") {
			return errors.New("RAKSHAK_SESSION_SECRET is weak or uses development default in production")
		}
		if c.MasterKEKHex == "a7f3c91d4e8b206f5c1a9d3e7b4f8201c6d9e2a4b7f0135892a4c6e8d0f1b3a5" {
			return errors.New("RAKSHAK_MASTER_KEK_HEX must not use development default in production")
		}
		if strings.Contains(c.AdminBootstrapKey, "demo") {
			return errors.New("RAKSHAK_ADMIN_API_KEY must not use demo default in production")
		}
	}
	return nil
}

func isWeakOrDefault(s string) bool {
	if len(s) < 24 {
		return true
	}
	return weakSecrets[strings.ToLower(strings.TrimSpace(s))]
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getEnvInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
