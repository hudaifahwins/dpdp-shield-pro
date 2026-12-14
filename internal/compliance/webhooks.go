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

// IsSafeWebhookURL blocks SSRF targets (cloud metadata 169.254.169.254, loopback, non-HTTP(S)).
func IsSafeWebhookURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "metadata.google.internal" || strings.HasSuffix(host, ".local") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return false
		}
	}
	return true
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
	sig := SignWebhookPayload(secret, payload)

	client := &http.Client{
		Timeout: 3 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return errors.New("webhook redirects disabled to prevent SSRF")
		},
	}
	for _, p := range procs {
		if !p.Active || !IsSafeWebhookURL(p.WebhookURL) {
			continue
		}
		proc := p
		go func() {
			status := "200 OK (simulated)"
			backoffs := []time.Duration{100 * time.Millisecond, 300 * time.Millisecond}
			for attempt := 0; attempt <= len(backoffs); attempt++ {
				req, _ := http.NewRequest(http.MethodPost, proc.WebhookURL, bytes.NewReader(payload))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Rakshak-Signature", sig)
				resp, err := client.Do(req)
				if err == nil {
					_ = resp.Body.Close()
					status = fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
					if resp.StatusCode < 500 {
						break
					}
				} else {
					status = "UNREACHABLE (" + err.Error() + ")"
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
