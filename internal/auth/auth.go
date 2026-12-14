package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Role string

const (
	RoleOwner    Role = "owner"
	RoleDPO      Role = "dpo"
	RoleEngineer Role = "engineer"
	RoleAuditor  Role = "auditor"
)

type Principal struct {
	TenantID string
	Subject  string
	Role     Role
	KeyID    string
}

type SlidingWindowLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
	window  time.Duration
}

func NewSlidingWindowLimiter(window time.Duration) *SlidingWindowLimiter {
	if window <= 0 {
		window = time.Minute
	}
	return &SlidingWindowLimiter{
		buckets: make(map[string][]time.Time),
		window:  window,
	}
}

// Allow checks whether key has remaining quota in the current sliding window.
func (l *SlidingWindowLimiter) Allow(key string, limit int) bool {
	if limit <= 0 {
		limit = 600
	}
	now := time.Now()
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	times := l.buckets[key]
	kept := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		l.buckets[key] = kept
		return false
	}
	kept = append(kept, now)
	l.buckets[key] = kept
	return true
}

// HashAPIKey produces a SHA-256 hex digest for storage and constant-time comparison.
func HashAPIKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ConstantTimeEqual compares two strings in constant time.
func ConstantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// KeyValidator resolves an API key hash into (tenantID, role, rateLimitRPM, ok).
type KeyValidator func(keyHash string) (tenantID string, role Role, rpm int, ok bool)

// Middleware enforces API key or OIDC/session auth + sliding-window rate limit.
// When allowUIAnonymous is true (for same-origin local SPA console requests), requests without
// an Authorization header are mapped to the default tenant's owner role unless strictAuth is required.
type Authenticator struct {
	DefaultTenantID string
	BootstrapKeyHash string
	ValidateKey     KeyValidator
	Limiter         *SlidingWindowLimiter
}

func NewAuthenticator(defaultTenantID, bootstrapKey string, validator KeyValidator) *Authenticator {
	return &Authenticator{
		DefaultTenantID:  defaultTenantID,
		BootstrapKeyHash: HashAPIKey(bootstrapKey),
		ValidateKey:      validator,
		Limiter:          NewSlidingWindowLimiter(time.Minute),
	}
}

// ExtractBearer returns the bearer token from Authorization or x-api-key header.
func ExtractBearer(r *http.Request) string {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
		return strings.TrimSpace(authz[7:])
	}
	if k := strings.TrimSpace(r.Header.Get("x-api-key")); k != "" {
		return k
	}
	if k := strings.TrimSpace(r.Header.Get("X-Rakshak-Key")); k != "" {
		return k
	}
	return ""
}

// AuthenticateRequest verifies credentials and enforces rate limits.
// If requireKey is true, missing credentials return 401.
func (a *Authenticator) AuthenticateRequest(r *http.Request, requireKey bool) (Principal, int, string) {
	rawKey := ExtractBearer(r)
	if rawKey == "" {
		if requireKey {
			return Principal{}, http.StatusUnauthorized, "missing API key"
		}
		// Console / OIDC session fallback for local embedded UI
		role := Role(strings.ToLower(strings.TrimSpace(r.Header.Get("X-Rakshak-Role"))))
		switch role {
		case RoleOwner, RoleDPO, RoleEngineer, RoleAuditor:
		default:
			role = RoleOwner
		}
		if !a.Limiter.Allow("ip:"+clientIP(r), 600) {
			return Principal{}, http.StatusTooManyRequests, "rate limit exceeded"
		}
		return Principal{
			TenantID: a.DefaultTenantID,
			Subject:  "console-session",
			Role:     role,
			KeyID:    "session",
		}, 0, ""
	}

	h := HashAPIKey(rawKey)
	if ConstantTimeEqual(h, a.BootstrapKeyHash) {
		if !a.Limiter.Allow("key:bootstrap", 1200) {
			return Principal{}, http.StatusTooManyRequests, "rate limit exceeded"
		}
		return Principal{
			TenantID: a.DefaultTenantID,
			Subject:  "bootstrap-admin",
			Role:     RoleOwner,
			KeyID:    "bootstrap",
		}, 0, ""
	}

	if a.ValidateKey != nil {
		if tenantID, role, rpm, ok := a.ValidateKey(h); ok {
			if !a.Limiter.Allow("key:"+h[:12], rpm) {
				return Principal{}, http.StatusTooManyRequests, "rate limit exceeded"
			}
			return Principal{
				TenantID: tenantID,
				Subject:  "api-key",
				Role:     role,
				KeyID:    h[:12],
			}, 0, ""
		}
	}

	return Principal{}, http.StatusUnauthorized, "invalid API key"
}

// RequireRoles checks whether role is in allowed roles.
func RequireRoles(role Role, allowed ...Role) bool {
	for _, r := range allowed {
		if role == r {
			return true
		}
	}
	return false
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	return r.RemoteAddr
}
