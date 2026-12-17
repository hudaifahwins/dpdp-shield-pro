package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNoRoleSpoofingAndRequireKey(t *testing.T) {
	a := NewAuthenticator("tenant-1", "rsk_bootstrap_12345", nil)

	// Unauthenticated with requireKey=true must fail with 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	if _, code, _ := a.AuthenticateRequest(req, true); code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when requireKey=true, got %d", code)
	}

	// Unauthenticated in local dev mode must ignore X-Rakshak-Role header spoofing
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	req2.Header.Set("X-Rakshak-Role", "auditor")
	p, code, _ := a.AuthenticateRequest(req2, false)
	if code != 0 {
		t.Fatalf("expected 0 code, got %d", code)
	}
	if p.Role != RoleOwner {
		t.Fatalf("expected X-Rakshak-Role to be ignored (RoleOwner), got %s", p.Role)
	}
}

func TestRateLimiterIgnoresSpoofedXForwardedFor(t *testing.T) {
	a := NewAuthenticator("tenant-1", "rsk_bootstrap_12345", nil)
	for i := 0; i < 600; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
		req.RemoteAddr = "203.0.113.10:5555"
		req.Header.Set("X-Forwarded-For", "198.51.100."+string(rune('1'+(i%9))))
		if _, code, _ := a.AuthenticateRequest(req, false); code != 0 {
			t.Fatalf("unexpected early limit at %d: %d", i, code)
		}
	}
	reqBlocked := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	reqBlocked.RemoteAddr = "203.0.113.10:5555"
	reqBlocked.Header.Set("X-Forwarded-For", "8.8.8.8")
	if _, code, _ := a.AuthenticateRequest(reqBlocked, false); code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 despite rotated X-Forwarded-For, got %d", code)
	}
}
