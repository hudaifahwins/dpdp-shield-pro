package detector

import (
	"testing"
)

func TestIndianPIIAndSecrets(t *testing.T) {
	// Valid Verhoeff Aadhaar: 2345 6789 1230 (check: let's verify via VerifyVerhoeff or construct valid one)
	// Let's assert VerifyVerhoeff on a known valid 12-digit Aadhaar starting with 2-9
	validAadhaar := findValidVerhoeff("23456789123")
	validVID := findValidVerhoeff("912345678901234")
	invalidAadhaar := "234567891239"
	if VerifyVerhoeff(invalidAadhaar) {
		invalidAadhaar = "234567891238"
	}

	// Valid PAN: ABCDE1234F (4th char 'P' or 'C' etc; wait: 'D' is not in PCHABGJLFT, 'P' is!)
	validPAN := "ABCPD1234F"
	invalidPAN := "ABCDD1234F" // 4th char D not in PCHABGJLFT

	// Valid GSTIN: 27AABCU9603R1ZM (computed Mod-36)
	validGSTIN := makeValidGSTIN("27AABCU9603R1Z")

	sample := "Aadhaar: " + validAadhaar +
		" BadAadhaar: " + invalidAadhaar +
		" VID: " + validVID +
		" PAN: " + validPAN +
		" BadPAN: " + invalidPAN +
		" ABHA: 12-3456-7890-1234 patient@abdm" +
		" GSTIN: " + validGSTIN +
		" IFSC: HDFC0001234" +
		" UPI: ramesh@okicici" +
		" Mobile: +91 9876543210" +
		" Card: 4532015112830366" +
		" IBAN: DE89370400440532013000" +
		" OpenAI: sk-proj-abcdef1234567890abcdef123456" +
		" AWS: AKIAIOSFODNN7EXAMPLE" +
		" GitHub: ghp_1234567890abcdef1234567890abcdef1234"

	spans := DetectDeterministic(sample, nil)
	found := map[string]bool{}
	for _, s := range spans {
		found[s.EntityType] = true
		if s.Text == invalidAadhaar {
			t.Fatalf("invalid Aadhaar %s was falsely detected", invalidAadhaar)
		}
		if s.Text == invalidPAN {
			t.Fatalf("invalid PAN %s was falsely detected", invalidPAN)
		}
	}

	required := []string{"IN_AADHAAR", "IN_VID", "IN_PAN", "IN_ABHA", "IN_GSTIN", "IN_IFSC", "IN_UPI", "IN_MOBILE", "CREDIT_CARD", "IBAN", "SECRET"}
	for _, r := range required {
		if !found[r] {
			t.Fatalf("expected entity %s to be detected, got: %+v", r, found)
		}
	}
}

func TestUnicodeFullwidthAndZeroWidthEvasion(t *testing.T) {
	validAadhaar := findValidVerhoeff("49123456789")
	// Inject fullwidth digits and zero-width spaces
	evasive := "ID: ４９１２\u200B３４５６\u200C７８９" + string('０'+rune(validAadhaar[11]-'0'))
	spans := DetectDeterministic(evasive, nil)
	if len(spans) == 0 || spans[0].EntityType != "IN_AADHAAR" {
		t.Fatalf("failed to catch Unicode fullwidth/zero-width Aadhaar evasion: %+v", spans)
	}
}

func TestAllowlistRejectsOverlyBroadRegex(t *testing.T) {
	if _, err := ValidateAllowlistRegexes([]string{`^\d+$`}); err == nil {
		t.Fatal("expected overly broad allowlist regex to be rejected")
	}
	if _, err := ValidateAllowlistRegexes([]string{`^LOAN-\d{6}$`}); err != nil {
		t.Fatalf("expected safe loan ID allowlist to be accepted: %v", err)
	}
}

func findValidVerhoeff(prefix string) string {
	for d := '0'; d <= '9'; d++ {
		cand := prefix + string(d)
		if VerifyVerhoeff(cand) {
			return cand
		}
	}
	return prefix + "0"
}

func makeValidGSTIN(prefix14 string) string {
	const charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for i := 0; i < len(charset); i++ {
		cand := prefix14 + string(charset[i])
		if VerifyGSTIN(cand) {
			return cand
		}
	}
	return prefix14 + "0"
}
