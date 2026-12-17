package compliance

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
)

func isBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified()
}

// IsSafeWebhookURL blocks SSRF targets (cloud metadata 169.254.169.254, RFC1918 private networks, loopback, non-HTTP(S)).
func IsSafeWebhookURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "metadata.google.internal" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		if isBlockedIP(ip) {
			return false
		}
	}
	return true
}

func safeWebhookClient() *http.Client {
	dialer := &net.Dialer{Timeout: 3 * time.Second}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return nil, errors.New("webhook DNS resolution failed")
			}
			for _, ip := range ips {
				if isBlockedIP(ip.IP) {
					return nil, fmt.Errorf("SSRF blocked: %s resolves to restricted IP %s", host, ip.IP.String())
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	}
	return &http.Client{
		Timeout:   3 * time.Second,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return errors.New("webhook redirects disabled to prevent SSRF")
		},
	}
}

// SendSignedWebhook performs an SSRF-safe, HMAC-SHA256 signed POST to webhookURL.
func SendSignedWebhook(ctx context.Context, webhookURL string, secret []byte, payload []byte) (string, int, error) {
	if !IsSafeWebhookURL(webhookURL) {
		return "BLOCKED (SSRF policy)", 0, errors.New("unsafe webhook URL blocked by SSRF policy")
	}
	sig := SignWebhookPayload(secret, payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(payload))
	if err != nil {
		return "INVALID_URL", 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Rakshak-Signature", sig)

	resp, err := safeWebhookClient().Do(req)
	if err != nil {
		return "UNREACHABLE (" + err.Error() + ")", 0, err
	}
	_ = resp.Body.Close()
	return fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode)), resp.StatusCode, nil
}

// SignWebhookPayload computes X-Rakshak-Signature: sha256=<hex> over payload bytes.
func SignWebhookPayload(secret []byte, payload []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature verifies X-Rakshak-Signature in constant time.
func VerifyWebhookSignature(secret []byte, payload []byte, header string) bool {
	expected := SignWebhookPayload(secret, payload)
	return hmac.Equal([]byte(expected), []byte(header))
}

// DispatchProcessorWebhooks fans out HMAC-SHA256 signed erasure/withdrawal webhooks with exponential backoff.
func DispatchProcessorWebhooks(ctx context.Context, store *db.Store, secret []byte, tenantID, eventType, principalID, purposeCode string) {
	procs, err := store.ListProcessors(ctx, tenantID)
	if err != nil {
		return
	}
	payloadMap := map[string]any{
		"event":        eventType,
		"tenant_id":    tenantID,
		"principal_id": principalID,
		"purpose_code": purposeCode,
		"timestamp":    time.Now().UTC().Format(time.RFC3339),
	}
	payload, _ := json.Marshal(payloadMap)
	for _, p := range procs {
		if !p.Active || !IsSafeWebhookURL(p.WebhookURL) {
			continue
		}
		proc := p
		go func() {
			status := "UNREACHABLE"
			backoffs := []time.Duration{100 * time.Millisecond, 300 * time.Millisecond}
			for attempt := 0; attempt <= len(backoffs); attempt++ {
				ctxPing, cancel := context.WithTimeout(context.Background(), 4*time.Second)
				st, code, err := SendSignedWebhook(ctxPing, proc.WebhookURL, secret, payload)
				cancel()
				status = st
				if err == nil && code < 500 {
					break
				}
				if attempt < len(backoffs) {
					time.Sleep(backoffs[attempt])
				}
			}
			now := time.Now().UTC()
			proc.LastPingStatus = status
			proc.LastPingAt = &now
			_ = store.UpsertProcessor(context.Background(), proc)
		}()
	}
}
