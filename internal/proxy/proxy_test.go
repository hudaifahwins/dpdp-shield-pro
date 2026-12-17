package proxy

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/rakshak-ai/rakshak-dpdp/internal/detector"
)

func findValidVerhoeffTest(prefix string) string {
	for d := '0'; d <= '9'; d++ {
		cand := prefix + string(d)
		if detector.VerifyVerhoeff(cand) {
			return cand
		}
	}
	return prefix + "0"
}

func TestSSESplitChunkByteIdenticalProperty(t *testing.T) {
	aadhaar := findValidVerhoeffTest("23456789123")
	payload := "Customer Aadhaar is " + aadhaar + " and PAN is ABCPD1234F, callback [IN_MOBILE:tok_a1b2c3d4e5f6] now."
	tokenMap := map[string]string{
		"[IN_MOBILE:tok_a1b2c3d4e5f6]": "+91 9876543210",
	}

	batchSF := NewStreamFilter(DefaultHoldBackBytes, true, tokenMap, nil)
	expected := batchSF.FilterBatch(payload)

	if strings.Contains(expected, aadhaar) || strings.Contains(expected, "ABCPD1234F") {
		t.Fatalf("raw PII leaked in batch output: %s", expected)
	}
	if !strings.Contains(expected, "+91 9876543210") {
		t.Fatalf("expected token re-hydration in output: %s", expected)
	}

	chunkSizes := []int{1, 2, 3, 5, 7, 13, 32}
	for _, sz := range chunkSizes {
		sf := NewStreamFilter(DefaultHoldBackBytes, true, tokenMap, nil)
		var out strings.Builder
		for i := 0; i < len(payload); i += sz {
			end := i + sz
			if end > len(payload) {
				end = len(payload)
			}
			out.WriteString(sf.WriteChunk(payload[i:end]))
		}
		out.WriteString(sf.Flush())

		if out.String() != expected {
			t.Fatalf("chunk size %d mismatch:\ngot:  %q\nwant: %q", sz, out.String(), expected)
		}
	}
}

func TestToolCallJSONPreservation(t *testing.T) {
	rawToolArgs := `{"customer_pan":"ABCPD1234F","mobile":"+91 9876543210","amount":50000}`
	var obj map[string]any
	if err := json.Unmarshal([]byte(rawToolArgs), &obj); err != nil {
		t.Fatal(err)
	}
	tokMap := map[string]string{
		"[IN_PAN:tok_112233445566]":    "ABCPD1234F",
		"[IN_MOBILE:tok_665544332211]": "+91 9876543210",
	}
	tokenized := `{"customer_pan":"[IN_PAN:tok_112233445566]","mobile":"[IN_MOBILE:tok_665544332211]","amount":50000}`
	sf := NewStreamFilter(DefaultHoldBackBytes, true, tokMap, nil)
	rehydrated := sf.FilterBatch(tokenized)

	var decoded map[string]any
	if err := json.Unmarshal([]byte(rehydrated), &decoded); err != nil {
		t.Fatalf("rehydrated tool-call JSON invalid: %v (%s)", err, rehydrated)
	}
	if decoded["customer_pan"] != "ABCPD1234F" || decoded["mobile"] != "+91 9876543210" {
		t.Fatalf("unexpected rehydrated tool-call values: %+v", decoded)
	}
}

func TestSSEPayloadHoldBackSplitPII(t *testing.T) {
	sf := NewStreamFilter(DefaultHoldBackBytes, false, nil, nil)
	chunks := []string{
		`{"object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"Customer PAN: ABCPD"}}]}`,
		`{"object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"1234F is verified."}}]}`,
	}
	var assembled strings.Builder
	for _, c := range chunks {
		if out, emit := filterSSEPayload(sf, c); emit {
			assembled.WriteString(out)
		}
	}
	if flushed := sf.Flush(); flushed != "" {
		assembled.WriteString(flushed)
	}
	res := assembled.String()
	if strings.Contains(res, "ABCPD1234F") {
		t.Fatalf("split PAN leaked across SSE chunks: %s", res)
	}
	if !strings.Contains(res, "[REDACTED_IN_PAN]") {
		t.Fatalf("expected redacted PAN token in SSE stream output, got: %s", res)
	}
}

func TestGeminiAndToolCallSSESplitPII(t *testing.T) {
	// 1. Gemini split-chunk PAN
	sfG := NewStreamFilter(DefaultHoldBackBytes, false, nil, nil)
	gemChunks := []string{
		`{"candidates":[{"content":{"parts":[{"text":"Borrower PAN is ABCPD"}]}}]}`,
		`{"candidates":[{"content":{"parts":[{"text":"1234F approved."}]}}]}`,
	}
	var outG strings.Builder
	for _, c := range gemChunks {
		if o, emit := filterSSEPayload(sfG, c); emit {
			outG.WriteString(o)
		}
	}
	outG.WriteString(sfG.Flush())
	if strings.Contains(outG.String(), "ABCPD1234F") || !strings.Contains(outG.String(), "[REDACTED_IN_PAN]") {
		t.Fatalf("Gemini SSE split PAN failed: %s", outG.String())
	}

	// 2. OpenAI tool_calls.function.arguments split-chunk PAN
	sfT := NewStreamFilter(DefaultHoldBackBytes, false, nil, nil)
	toolChunks := []string{
		`{"choices":[{"delta":{"tool_calls":[{"function":{"arguments":"{\"pan\":\"ABCPD"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"function":{"arguments":"1234F\"}"}}]}}]}`,
	}
	var outT strings.Builder
	for _, c := range toolChunks {
		if o, emit := filterSSEPayload(sfT, c); emit {
			outT.WriteString(o)
		}
	}
	outT.WriteString(sfT.Flush())
	if strings.Contains(outT.String(), "ABCPD1234F") || !strings.Contains(outT.String(), "[REDACTED_IN_PAN]") {
		t.Fatalf("OpenAI tool-call SSE split PAN failed: %s", outT.String())
	}
}
