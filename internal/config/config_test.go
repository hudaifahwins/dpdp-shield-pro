package config

import "testing"

func TestProductionRejectsWeakDefaults(t *testing.T) {
	cfg := &Config{
		Env:               "production",
		DevEmbedded:       false,
		DatabaseURL:       "postgres://u:p@db:5432/rakshak",
		MasterKEKHex:      "a7f3c91d4e8b206f5c1a9d3e7b4f8201c6d9e2a4b7f0135892a4c6e8d0f1b3a5",
		HMACSecret:        "super-strong-prod-hmac-secret-key-9999",
		SessionSecret:     "super-strong-prod-session-secret-key-9999",
		AdminBootstrapKey: "rsk_live_prod_key_9999999999999",
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected production validation to reject default MasterKEKHex")
	}

	cfg.MasterKEKHex = "f0e1d2c3b4a5968778695a4b3c2d1e0ff0e1d2c3b4a5968778695a4b3c2d1e0f"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid production config to pass, got %v", err)
	}

	cfg.DevEmbedded = true
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected production validation to reject DevEmbedded=true")
	}
}
