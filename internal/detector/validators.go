package detector

import (
	"errors"
	"regexp"
	"sort"
	"strings"
)

// Span represents a detected PII or secret entity in the original text.
type Span struct {
	Start      int     `json:"start"`
	End        int     `json:"end"`
	EntityType string  `json:"entity_type"`
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	ChecksumOK bool    `json:"checksum_ok"`
	Source     string  `json:"source"` // deterministic | ner
}

var (
	reAadhaarCand = regexp.MustCompile(`\b[2-9]\d{3}[\s-]?\d{4}[\s-]?\d{4}\b`)
	reVIDCand     = regexp.MustCompile(`\b\d{4}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`)
	rePANCand     = regexp.MustCompile(`\b[A-Z]{3}[PCHABGJLFT][A-Z][0-9]{4}[A-Z]\b`)
	reABHA        = regexp.MustCompile(`\b\d{2}-\d{4}-\d{4}-\d{4}\b`)
	reABHAHandle  = regexp.MustCompile(`\b[a-zA-Z0-9._-]{3,32}@(?:abdm|sbx)\b`)
	reGSTINCand   = regexp.MustCompile(`\b[0-3][0-9][A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]\b`)
	reIFSC        = regexp.MustCompile(`\b[A-Z]{4}0[A-Z0-9]{6}\b`)
	reUPI         = regexp.MustCompile(`\b[a-zA-Z0-9._-]{2,48}@(?:okicici|okhdfcbank|okaxis|oksbi|ybl|ibl|axl|paytm|ptyes|ptaxis|upi|icici|hdfcbank|sbi|axisbank|kotak|apl|abfspay|freecharge|airtel|jio|slice|jupiteraxis|fam)\b`)
	reMobile      = regexp.MustCompile(`(?:^|[^0-9A-Za-z])((?:\+91[\s-]?|0)?[6-9]\d{9})(?:$|[^0-9A-Za-z])`)
	reCardCand    = regexp.MustCompile(`\b(?:\d[ -]*?){13,19}\b`)
	reIBANCand    = regexp.MustCompile(`\b[A-Z]{2}\d{2}[A-Z0-9]{11,30}\b`)
	reEmail       = regexp.MustCompile(`\b[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}\b`)
	rePassport    = regexp.MustCompile(`\b[A-PR-WYa-pr-wy][1-9]\d{6}\b`)
)

type secretRule struct {
	name string
	re   *regexp.Regexp
}

// 35+ Secret / Credential patterns so agentic tools cannot leak environment variables.
var secretRules = []secretRule{
	{"SECRET_OPENAI_KEY", regexp.MustCompile(`\bsk-(?:proj-|svcacct-|admin-)?[A-Za-z0-9_-]{20,}\b`)},
	{"SECRET_ANTHROPIC_KEY", regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`)},
	{"SECRET_AWS_ACCESS_KEY", regexp.MustCompile(`\b(?:AKIA|ASIA|AROA|AIDA)[0-9A-Z]{16}\b`)},
	{"SECRET_AWS_SECRET_KEY", regexp.MustCompile(`(?i)aws_secret_access_key\s*[:=]\s*[A-Za-z0-9/+=]{40}`)},
	{"SECRET_STRIPE_LIVE", regexp.MustCompile(`\b(?:sk|rk|pk)_live_[0-9a-zA-Z]{16,}\b`)},
	{"SECRET_STRIPE_TEST", regexp.MustCompile(`\b(?:sk|rk)_test_[0-9a-zA-Z]{16,}\b`)},
	{"SECRET_GITHUB_PAT", regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{30,}\b`)},
	{"SECRET_GITHUB_FINE_PAT", regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{30,}\b`)},
	{"SECRET_GITLAB_PAT", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}\b`)},
	{"SECRET_GOOGLE_API_KEY", regexp.MustCompile(`\bAIza[0-9A-Za-z\-_]{35}\b`)},
	{"SECRET_GCP_OAUTH", regexp.MustCompile(`\bya29\.[0-9A-Za-z\-_]{20,}\b`)},
	{"SECRET_SLACK_BOT", regexp.MustCompile(`\bxoxb-[0-9]{8,}-[0-9]{8,}-[A-Za-z0-9]{16,}\b`)},
	{"SECRET_SLACK_USER", regexp.MustCompile(`\bxoxp-[0-9]{8,}-[0-9]{8,}-[A-Za-z0-9]{16,}\b`)},
	{"SECRET_SLACK_WEBHOOK", regexp.MustCompile(`https://hooks\.slack\.com/services/T[A-Z0-9]+/B[A-Z0-9]+/[A-Za-z0-9]+`)},
	{"SECRET_TWILIO_KEY", regexp.MustCompile(`\bSK[0-9a-fA-F]{32}\b`)},
	{"SECRET_SENDGRID_KEY", regexp.MustCompile(`\bSG\.[A-Za-z0-9_-]{16,}\.[A-Za-z0-9_-]{16,}\b`)},
	{"SECRET_MAILGUN_KEY", regexp.MustCompile(`\bkey-[0-9a-zA-Z]{32}\b`)},
	{"SECRET_RAZORPAY_KEY", regexp.MustCompile(`\brzp_(?:live|test)_[A-Za-z0-9]{14,}\b`)},
	{"SECRET_CASHFREE_KEY", regexp.MustCompile(`\bCF[A-Z0-9]{24,}\b`)},
	{"SECRET_HF_TOKEN", regexp.MustCompile(`\bhf_[A-Za-z0-9]{24,}\b`)},
	{"SECRET_REPLICATE_TOKEN", regexp.MustCompile(`\br8_[A-Za-z0-9]{24,}\b`)},
	{"SECRET_GROQ_KEY", regexp.MustCompile(`\bgsk_[A-Za-z0-9]{24,}\b`)},
	{"SECRET_PERPLEXITY_KEY", regexp.MustCompile(`\bpplx-[A-Za-z0-9]{24,}\b`)},
	{"SECRET_SUPABASE_KEY", regexp.MustCompile(`\bsbp_[A-Za-z0-9]{24,}\b`)},
	{"SECRET_VERCEL_TOKEN", regexp.MustCompile(`\bvercel_[A-Za-z0-9]{20,}\b`)},
	{"SECRET_NPM_TOKEN", regexp.MustCompile(`\bnpm_[A-Za-z0-9]{30,}\b`)},
	{"SECRET_PYPI_TOKEN", regexp.MustCompile(`\bpypi-[A-Za-z0-9_-]{30,}\b`)},
	{"SECRET_DOCKER_PAT", regexp.MustCompile(`\bdckr_pat_[A-Za-z0-9_-]{24,}\b`)},
	{"SECRET_DATADOG_KEY", regexp.MustCompile(`(?i)dd_api_key\s*[:=]\s*[a-f0-9]{32}`)},
	{"SECRET_SENTRY_DSN", regexp.MustCompile(`https://[a-f0-9]{32}@[a-z0-9.]*sentry\.io/[0-9]+`)},
	{"SECRET_POSTGRES_URI", regexp.MustCompile(`postgres(?:ql)?://[^:\s]+:[^@\s]+@[^\s]+`)},
	{"SECRET_REDIS_URI", regexp.MustCompile(`rediss?://[^:\s]*:[^@\s]+@[^\s]+`)},
	{"SECRET_BEARER_JWT", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`)},
	{"SECRET_PEM_PRIVATE_KEY", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`)},
	{"SECRET_SSH_RSA", regexp.MustCompile(`ssh-rsa AAAA[0-9A-Za-z+/]{40,}`)},
}

// Verhoeff tables for Aadhaar (12-digit) and VID (16-digit) validation.
var verhoeffD = [10][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 2, 3, 4, 0, 6, 7, 8, 9, 5},
	{2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
	{3, 4, 0, 1, 2, 8, 9, 5, 6, 7},
	{4, 0, 1, 2, 3, 9, 5, 6, 7, 8},
	{5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
	{6, 5, 9, 8, 7, 1, 0, 4, 3, 2},
	{7, 6, 5, 9, 8, 2, 1, 0, 4, 3},
	{8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
	{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
}

var verhoeffP = [8][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 5, 7, 6, 2, 8, 3, 0, 9, 4},
	{5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
	{8, 9, 1, 6, 0, 4, 3, 5, 2, 7},
	{9, 4, 5, 3, 1, 2, 6, 8, 7, 0},
	{4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
	{2, 7, 9, 3, 8, 0, 6, 4, 1, 5},
	{7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
}

// VerifyVerhoeff validates a numeric string against the Verhoeff checksum.
func VerifyVerhoeff(num string) bool {
	c := 0
	n := len(num)
	for i := 0; i < n; i++ {
		ch := num[n-1-i]
		if ch < '0' || ch > '9' {
			return false
		}
		c = verhoeffD[c][verhoeffP[i%8][int(ch-'0')]]
	}
	return c == 0
}

// VerifyLuhn validates payment card numbers using the Luhn algorithm.
func VerifyLuhn(num string) bool {
	if len(num) < 13 || len(num) > 19 {
		return false
	}
	sum := 0
	alt := false
	for i := len(num) - 1; i >= 0; i-- {
		ch := num[i]
		if ch < '0' || ch > '9' {
			return false
		}
		n := int(ch - '0')
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}

// VerifyGSTIN validates a 15-character Indian GSTIN using Mod-36 checksum.
func VerifyGSTIN(gstin string) bool {
	if len(gstin) != 15 {
		return false
	}
	const charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	factor := 2
	sum := 0
	for i := 13; i >= 0; i-- {
		idx := strings.IndexByte(charset, gstin[i])
		if idx < 0 {
			return false
		}
		add := factor * idx
		if factor == 2 {
			factor = 1
		} else {
			factor = 2
		}
		add = (add / 36) + (add % 36)
		sum += add
	}
	rem := sum % 36
	checkCode := (36 - rem) % 36
	return gstin[14] == charset[checkCode]
}

// VerifyIBAN validates an IBAN using Mod-97.
func VerifyIBAN(iban string) bool {
	if len(iban) < 15 || len(iban) > 34 {
		return false
	}
	rearranged := iban[4:] + iban[:4]
	rem := 0
	for i := 0; i < len(rearranged); i++ {
		ch := rearranged[i]
		if ch >= '0' && ch <= '9' {
			rem = (rem*10 + int(ch-'0')) % 97
		} else if ch >= 'A' && ch <= 'Z' {
			val := int(ch-'A') + 10
			rem = (rem*10 + val/10) % 97
			rem = (rem*10 + val%10) % 97
		} else {
			return false
		}
	}
	return rem == 1
}

func digitsOnly(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// ValidateAllowlistRegexes rejects overly broad regexes that could whitelist real Aadhaar or email patterns.
func ValidateAllowlistRegexes(patterns []string) ([]*regexp.Regexp, error) {
	compiled := make([]*regexp.Regexp, 0, len(patterns))
	probes := []string{
		"234567891230",
		"5432 1098 7654",
		"rahul.sharma@hdfcbank.co.in",
		"ABCDE1234F",
	}
	for _, p := range patterns {
		if p == "" || p == ".*" || p == ".+" || p == `[\s\S]*` {
			return nil, errors.New("overly broad allowlist regex rejected")
		}
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, err
		}
		for _, probe := range probes {
			if re.MatchString(probe) {
				return nil, errors.New("allowlist regex matches protected PII probe: " + p)
			}
		}
		compiled = append(compiled, re)
	}
	return compiled, nil
}

// DetectDeterministic runs Unicode canonicalization + all deterministic Indian PII & secret validators.
func DetectDeterministic(input string, allowlist []*regexp.Regexp) []Span {
	if input == "" {
		return nil
	}
	cv := BuildCanonicalView(input)
	c := cv.Canonical
	var spans []Span

	add := func(cs, ce int, entityType string, conf float64, checksumOK bool) {
		os, oe := cv.MapSpan(cs, ce)
		if oe <= os {
			return
		}
		txt := input[os:oe]
		for _, re := range allowlist {
			if re.MatchString(txt) {
				return
			}
		}
		spans = append(spans, Span{
			Start:      os,
			End:        oe,
			EntityType: entityType,
			Text:       txt,
			Confidence: conf,
			ChecksumOK: checksumOK,
			Source:     "deterministic",
		})
	}

	// 1. Secrets first (highest priority, PEM/JWT/API keys)
	for _, sr := range secretRules {
		for _, loc := range sr.re.FindAllStringIndex(c, -1) {
			add(loc[0], loc[1], "SECRET", 0.99, true)
		}
	}

	// 2. 16-digit Aadhaar VID (Verhoeff)
	for _, loc := range reVIDCand.FindAllStringIndex(c, -1) {
		d := digitsOnly(c[loc[0]:loc[1]])
		if len(d) == 16 && VerifyVerhoeff(d) {
			add(loc[0], loc[1], "IN_VID", 0.99, true)
		}
	}

	// 3. 12-digit Aadhaar (Verhoeff)
	for _, loc := range reAadhaarCand.FindAllStringIndex(c, -1) {
		d := digitsOnly(c[loc[0]:loc[1]])
		if len(d) == 12 && VerifyVerhoeff(d) {
			add(loc[0], loc[1], "IN_AADHAAR", 0.99, true)
		}
	}

	// 4. ABHA 14-digit & @abdm/@sbx
	for _, loc := range reABHA.FindAllStringIndex(c, -1) {
		add(loc[0], loc[1], "IN_ABHA", 0.97, true)
	}
	for _, loc := range reABHAHandle.FindAllStringIndex(c, -1) {
		add(loc[0], loc[1], "IN_ABHA", 0.96, true)
	}

	// 5. GSTIN (Mod-36)
	for _, loc := range reGSTINCand.FindAllStringIndex(c, -1) {
		if VerifyGSTIN(c[loc[0]:loc[1]]) {
			add(loc[0], loc[1], "IN_GSTIN", 0.99, true)
		}
	}

	// 6. PAN (4th-char entity class)
	for _, loc := range rePANCand.FindAllStringIndex(c, -1) {
		add(loc[0], loc[1], "IN_PAN", 0.98, true)
	}

	// 7. IFSC
	for _, loc := range reIFSC.FindAllStringIndex(c, -1) {
		add(loc[0], loc[1], "IN_IFSC", 0.92, false)
	}

	// 8. UPI VPA
	for _, loc := range reUPI.FindAllStringIndex(c, -1) {
		add(loc[0], loc[1], "IN_UPI", 0.96, true)
	}

	// 9. Payment Card (Luhn)
	for _, loc := range reCardCand.FindAllStringIndex(c, -1) {
		d := digitsOnly(c[loc[0]:loc[1]])
		if VerifyLuhn(d) {
			add(loc[0], loc[1], "CREDIT_CARD", 0.99, true)
		}
	}

	// 10. IBAN (Mod-97)
	for _, loc := range reIBANCand.FindAllStringIndex(c, -1) {
		if VerifyIBAN(c[loc[0]:loc[1]]) {
			add(loc[0], loc[1], "IBAN", 0.99, true)
		}
	}

	// 11. Indian Mobile
	for _, sub := range reMobile.FindAllStringSubmatchIndex(c, -1) {
		if len(sub) >= 4 {
			add(sub[2], sub[3], "IN_MOBILE", 0.93, false)
		}
	}

	// 12. Email
	for _, loc := range reEmail.FindAllStringIndex(c, -1) {
		add(loc[0], loc[1], "EMAIL", 0.94, false)
	}

	// 13. Indian Passport
	for _, loc := range rePassport.FindAllStringIndex(c, -1) {
		add(loc[0], loc[1], "IN_PASSPORT", 0.85, false)
	}

	return MergeSpans(spans)
}

// MergeSpans resolves overlaps using strict precedence:
// Checksum-verified deterministic hits > non-checksum deterministic > higher confidence > longer span.
func MergeSpans(spans []Span) []Span {
	if len(spans) == 0 {
		return nil
	}
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].ChecksumOK != spans[j].ChecksumOK {
			return spans[i].ChecksumOK
		}
		if spans[i].Source != spans[j].Source {
			return spans[i].Source == "deterministic"
		}
		if spans[i].Confidence != spans[j].Confidence {
			return spans[i].Confidence > spans[j].Confidence
		}
		li, lj := spans[i].End-spans[i].Start, spans[j].End-spans[j].Start
		if li != lj {
			return li > lj
		}
		return spans[i].Start < spans[j].Start
	})

	var accepted []Span
	for _, s := range spans {
		overlap := false
		for _, a := range accepted {
			if s.Start < a.End && s.End > a.Start {
				overlap = true
				break
			}
		}
		if !overlap {
			accepted = append(accepted, s)
		}
	}
	sort.Slice(accepted, func(i, j int) bool {
		return accepted[i].Start < accepted[j].Start
	})
	return accepted
}
