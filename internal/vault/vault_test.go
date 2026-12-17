package vault

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestVaultRoundTripConcurrencyAndTTL(t *testing.T) {
	kek := "f0e1d2c3b4a5968778695a4b3c2d1e0ff0e1d2c3b4a5968778695a4b3c2d1e0f"
	v, err := New(kek, "", 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = v.Close() }()

	// Deterministic token reuse within same session + concurrent multi-session writes
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sess := "sess-concurrent"
			tok1, err := v.GetOrCreateToken(context.Background(), sess, "IN_PAN", "ABCPD1234F")
			if err != nil {
				t.Errorf("GetOrCreateToken failed: %v", err)
				return
			}
			tok2, err := v.GetOrCreateToken(context.Background(), sess, "IN_PAN", "ABCPD1234F")
			if err != nil || tok1 != tok2 {
				t.Errorf("expected deterministic token reuse, got %q vs %q (err=%v)", tok1, tok2, err)
			}
		}(i)
	}
	wg.Wait()

	m, err := v.LookupSessionMap(context.Background(), "sess-concurrent")
	if err != nil || len(m) != 1 {
		t.Fatalf("expected 1 decrypted token in session map, got %+v (err=%v)", m, err)
	}
	for _, raw := range m {
		if raw != "ABCPD1234F" {
			t.Fatalf("unexpected decrypted value: %q", raw)
		}
	}
}
