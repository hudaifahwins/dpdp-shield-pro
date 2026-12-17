package compliance

import (
	"context"
	"testing"
)

func TestSSRFBlocked(t *testing.T) {
	blocked := []string{
		"http://127.0.0.1:8080/hook",
		"http://localhost:9000/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.12/internal",
		"http://192.168.1.50/admin",
		"http://172.16.0.5/secret",
		"http://metadata.google.internal/computeMetadata/v1/",
		"http://service.corp.local/hook",
		"ftp://example.com/file",
	}
	for _, u := range blocked {
		if IsSafeWebhookURL(u) {
			t.Fatalf("expected SSRF block for %s", u)
		}
		status, _, err := SendSignedWebhook(context.Background(), u, []byte("secret"), []byte(`{}`))
		if err == nil || status != "BLOCKED (SSRF policy)" {
			t.Fatalf("expected SendSignedWebhook to block %s, got status=%q err=%v", u, status, err)
		}
	}

	if !IsSafeWebhookURL("https://hooks.slack.com/services/T000/B000/XXXX") {
		t.Fatal("expected valid public HTTPS webhook URL to pass IsSafeWebhookURL")
	}
}
