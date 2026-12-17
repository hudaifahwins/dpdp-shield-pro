package db

import (
	"testing"
	"time"
)

func TestComputeRecordHashSurvivesPostgresMicrosecondTruncation(t *testing.T) {
	s := &Store{hmacSecret: []byte("test-hmac-secret-key-2026")}
	// Nanosecond timestamp (e.g., .123456789) vs Postgres TIMESTAMPTZ microsecond truncation (.123456000)
	tsNano := time.Date(2026, 12, 17, 12, 0, 0, 123456789, time.UTC)
	tsMicro := tsNano.Truncate(time.Microsecond)

	h1 := s.ComputeRecordHash("tenant-1", 1, "PAT-001", "GRANT", "LAB", 1, "en", "GENESIS", tsNano)
	h2 := s.ComputeRecordHash("tenant-1", 1, "PAT-001", "GRANT", "LAB", 1, "en", "GENESIS", tsMicro)
	if h1 != h2 {
		t.Fatalf("hash mismatch across Postgres microsecond truncation: %s != %s", h1, h2)
	}
}
