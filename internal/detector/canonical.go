package detector

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// CanonicalView maps a canonicalized ASCII-friendly string back to exact UTF-8 byte offsets
// in the original input string.
type CanonicalView struct {
	Original  string
	Canonical string
	// origStart[i] is the UTF-8 byte offset in Original corresponding to Canonical[i].
	// origEnd[i] is the exclusive UTF-8 byte offset in Original of the rune(s) at Canonical[i].
	origStart []int
	origEnd   []int
}

// BuildCanonicalView strips zero-width joiners/spaces, normalizes fullwidth/confusable digits
// and non-breaking spaces to ASCII, and records exact UTF-8 byte offsets back to Original.
func BuildCanonicalView(input string) CanonicalView {
	var b strings.Builder
	b.Grow(len(input))
	starts := make([]int, 0, len(input))
	ends := make([]int, 0, len(input))

	for i := 0; i < len(input); {
		r, width := utf8.DecodeRuneInString(input[i:])
		next := i + width

		if isZeroWidthOrInvisible(r) {
			i = next
			continue
		}

		mapped := mapConfusableRune(r)
		if mapped != 0 {
			for k := 0; k < utf8.RuneLen(mapped); k++ {
				starts = append(starts, i)
				ends = append(ends, next)
			}
			b.WriteRune(mapped)
			i = next
			continue
		}

		// NFKC normalize individual rune if non-ASCII
		if r > 127 {
			nfkc := norm.NFKC.String(string(r))
			for _, nr := range nfkc {
				if isZeroWidthOrInvisible(nr) {
					continue
				}
				if m := mapConfusableRune(nr); m != 0 {
					nr = m
				}
				for k := 0; k < utf8.RuneLen(nr); k++ {
					starts = append(starts, i)
					ends = append(ends, next)
				}
				b.WriteRune(nr)
			}
		} else {
			starts = append(starts, i)
			ends = append(ends, next)
			b.WriteByte(byte(r))
		}
		i = next
	}

	return CanonicalView{
		Original:  input,
		Canonical: b.String(),
		origStart: starts,
		origEnd:   ends,
	}
}

// MapSpan converts a [start, end) byte span in Canonical to [origStart, origEnd) in Original.
func (cv CanonicalView) MapSpan(cStart, cEnd int) (int, int) {
	if cStart < 0 || cEnd <= cStart || cEnd > len(cv.origEnd) {
		return 0, 0
	}
	return cv.origStart[cStart], cv.origEnd[cEnd-1]
}

func isZeroWidthOrInvisible(r rune) bool {
	switch r {
	case '\u200B', '\u200C', '\u200D', '\u200E', '\u200F',
		'\u2060', '\uFEFF', '\u00AD':
		return true
	}
	return unicode.Is(unicode.Cf, r)
}

func mapConfusableRune(r rune) rune {
	// Fullwidth digits ０-９ -> '0'-'9'
	if r >= '０' && r <= '９' {
		return '0' + (r - '０')
	}
	// Fullwidth uppercase/lowercase ASCII
	if r >= 'Ａ' && r <= 'Ｚ' {
		return 'A' + (r - 'Ａ')
	}
	if r >= 'ａ' && r <= 'ｚ' {
		return 'a' + (r - 'ａ')
	}
	// Mathematical bold/monospace digits & Devanagari digits ०-९
	if r >= '०' && r <= '९' {
		return '0' + (r - '०')
	}
	// Non-breaking / thin / em spaces -> ASCII space
	switch r {
	case '\u00A0', '\u2000', '\u2001', '\u2002', '\u2003',
		'\u2004', '\u2005', '\u2006', '\u2007', '\u2008',
		'\u2009', '\u200A', '\u202F', '\u205F', '\u3000':
		return ' '
	case '‐', '‑', '‒', '–', '—', '−':
		return '-'
	}
	return 0
}
