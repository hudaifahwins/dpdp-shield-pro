package policy

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
	"github.com/rakshak-ai/rakshak-dpdp/internal/detector"
	"gopkg.in/yaml.v3"
)

// Rule represents a compiled declarative route policy.
type Rule struct {
	Policy            db.ProxyPolicy
	CompiledAllowlist []*regexp.Regexp
}

// ParseDSL parses YAML or JSON route policies and validates allowlist regexes.
func ParseDSL(raw string) ([]db.ProxyPolicy, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("empty policy DSL")
	}
	var policies []db.ProxyPolicy
	if strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{") {
		if strings.HasPrefix(trimmed, "{") {
			var single db.ProxyPolicy
			if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
				return nil, err
			}
			policies = []db.ProxyPolicy{single}
		} else {
			if err := json.Unmarshal([]byte(trimmed), &policies); err != nil {
				return nil, err
			}
		}
	} else {
		if err := yaml.Unmarshal([]byte(trimmed), &policies); err != nil {
			return nil, err
		}
	}
	for _, p := range policies {
		if _, err := Compile(p); err != nil {
			return nil, err
		}
	}
	return policies, nil
}

// Compile validates a ProxyPolicy and compiles safe allowlist regexes.
func Compile(p db.ProxyPolicy) (*Rule, error) {
	switch p.Mode {
	case "essential", "strict":
	default:
		return nil, errors.New("invalid policy mode: must be essential or strict")
	}
	switch p.Action {
	case "tokenize", "redact", "block", "shadow_audit":
	default:
		return nil, errors.New("invalid policy action: must be tokenize, redact, block, or shadow_audit")
	}
	switch p.FailMode {
	case "closed", "open":
	default:
		return nil, errors.New("invalid fail_mode: must be closed or open")
	}
	compiled, err := detector.ValidateAllowlistRegexes(p.AllowlistRegexes)
	if err != nil {
		return nil, err
	}
	return &Rule{
		Policy:            p,
		CompiledAllowlist: compiled,
	}, nil
}

// MatchRoute selects the active policy matching a request route path.
func MatchRoute(policies []db.ProxyPolicy, route string) db.ProxyPolicy {
	for _, p := range policies {
		if !p.Active {
			continue
		}
		if p.RoutePattern == route || p.RoutePattern == "*" || strings.HasPrefix(route, strings.TrimSuffix(p.RoutePattern, "*")) {
			return p
		}
	}
	return db.ProxyPolicy{
		Version:      1,
		Name:         "Default Essential Guard",
		RoutePattern: "*",
		Mode:         "essential",
		Action:       "tokenize",
		FailMode:     "closed",
	}
}
