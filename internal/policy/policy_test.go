package policy

import "testing"

func TestParseDSLAndRejectBroadAllowlist(t *testing.T) {
	validJSON := `[{"name":"NBFC","route_pattern":"/v1/chat/completions","mode":"essential","action":"tokenize","fail_mode":"closed","entities":["IN_PAN"],"allowlist_regexes":["^TEST-[0-9]{4}$"]}]`
	pols, err := ParseDSL(validJSON)
	if err != nil || len(pols) != 1 {
		t.Fatalf("expected valid DSL to parse, got len=%d err=%v", len(pols), err)
	}
	if _, err := Compile(pols[0]); err != nil {
		t.Fatalf("expected valid allowlist to compile, got %v", err)
	}

	// Overly broad allowlist that matches real PAN/Aadhaar must be rejected at parse time
	badJSON := `[{"name":"Unsafe","route_pattern":"/v1/chat/completions","mode":"essential","action":"tokenize","fail_mode":"closed","entities":["IN_PAN"],"allowlist_regexes":[".*"]}]`
	if _, err := ParseDSL(badJSON); err == nil {
		t.Fatal("expected overly broad allowlist '.*' to be rejected by ParseDSL")
	}
}
