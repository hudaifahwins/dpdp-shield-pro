package proxy

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/rakshak-ai/rakshak-dpdp/internal/detector"
)

const DefaultHoldBackBytes = 96

var reTokenPlaceholder = regexp.MustCompile(`\[[A-Z0-9_]+:tok_[a-f0-9]{12}\]`)

// StreamFilter implements a bounded sliding hold-back buffer for SSE / text streams.
// It redacts/tokenizes newly generated PII AND re-hydrates [TYPE:tok_...] placeholders
// identically to full-string batch filtering, even at 1-byte chunk sizes.
type StreamFilter struct {
	holdBack   int
	rehydrate  bool
	tokenMap   map[string]string
	allowlist  []*regexp.Regexp
	pending    string
	redactMode string // "redact" | "tokenize"
}

func NewStreamFilter(holdBack int, rehydrate bool, tokenMap map[string]string, allowlist []*regexp.Regexp) *StreamFilter {
	if holdBack < 64 {
		holdBack = DefaultHoldBackBytes
	}
	return &StreamFilter{
		holdBack:   holdBack,
		rehydrate:  rehydrate,
		tokenMap:   tokenMap,
		allowlist:  allowlist,
		redactMode: "redact",
	}
}

// FilterBatch applies deterministic PII redaction + optional token re-hydration on a complete string.
func (sf *StreamFilter) FilterBatch(text string) string {
	out, _ := sf.processPrefix(text, len(text))
	return out
}

// WriteChunk ingests an arbitrary-length chunk and returns the confirmed-safe transformed prefix.
func (sf *StreamFilter) WriteChunk(chunk string) string {
	sf.pending += chunk
	if len(sf.pending) <= sf.holdBack {
		return ""
	}
	safeCutoff := len(sf.pending) - sf.holdBack
	// Align safeCutoff to a valid UTF-8 rune boundary.
	for safeCutoff > 0 && !utf8.RuneStart(sf.pending[safeCutoff]) {
		safeCutoff--
	}
	if safeCutoff <= 0 {
		return ""
	}
	emitted, consumed := sf.processPrefix(sf.pending, safeCutoff)
	sf.pending = sf.pending[consumed:]
	return emitted
}

// Flush processes and returns all remaining buffered bytes at end-of-stream.
func (sf *StreamFilter) Flush() string {
	if sf.pending == "" {
		return ""
	}
	emitted, _ := sf.processPrefix(sf.pending, len(sf.pending))
	sf.pending = ""
	return emitted
}

type replacement struct {
	start int
	end   int
	value string
}

func (sf *StreamFilter) processPrefix(buf string, limit int) (string, int) {
	if limit <= 0 || buf == "" {
		return "", 0
	}

	var reps []replacement

	// 1. Detect raw PII spans in buf
	spans := detector.DetectDeterministic(buf, sf.allowlist)
	for _, sp := range spans {
		reps = append(reps, replacement{
			start: sp.Start,
			end:   sp.End,
			value: "[REDACTED_" + sp.EntityType + "]",
		})
	}

	// 2. Detect [TYPE:tok_...] placeholders for re-hydration if enabled
	if sf.rehydrate && len(sf.tokenMap) > 0 {
		for _, loc := range reTokenPlaceholder.FindAllStringIndex(buf, -1) {
			tok := buf[loc[0]:loc[1]]
			if raw, ok := sf.tokenMap[tok]; ok {
				reps = append(reps, replacement{
					start: loc[0],
					end:   loc[1],
					value: raw,
				})
			}
		}
	}

	// Sort replacements by start offset; non-overlapping (deterministic spans & token placeholders are disjoint)
	for i := 1; i < len(reps); i++ {
		for j := i; j > 0 && reps[j].start < reps[j-1].start; j-- {
			reps[j], reps[j-1] = reps[j-1], reps[j]
		}
	}

	// If any replacement starts before limit and ends after limit, stop before it so we don't split it.
	effectiveLimit := limit
	for _, r := range reps {
		if r.start < effectiveLimit && r.end > effectiveLimit {
			effectiveLimit = r.start
			break
		}
	}

	var b strings.Builder
	cursor := 0
	for _, r := range reps {
		if r.start >= effectiveLimit {
			break
		}
		if r.start < cursor {
			continue
		}
		b.WriteString(buf[cursor:r.start])
		b.WriteString(r.value)
		cursor = r.end
	}
	if cursor < effectiveLimit {
		b.WriteString(buf[cursor:effectiveLimit])
		cursor = effectiveLimit
	}
	return b.String(), cursor
}
