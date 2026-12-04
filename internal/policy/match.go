package policy

import (
	"path"
	"regexp"
	"strings"
)

// normalizePath prepares a request path for policy matching.
func normalizePath(raw string) (string, error) {
	if raw == "" {
		return "/", nil
	}
	if !strings.HasPrefix(raw, "/") {
		raw = "/" + raw
	}
	return path.Clean(raw), nil
}

// NormalizePath exposes the normalized form of raw for callers that need to
// use the same value the matcher sees.
func NormalizePath(raw string) (string, error) {
	return normalizePath(raw)
}

// Match returns the first rule whose method and path match method and path.
func (s *Snapshot) Match(method, path string) (*CompiledRule, bool) {
	for i := range s.Rules {
		rule := &s.Rules[i]
		if !methodMatches(rule.Method, method) {
			continue
		}
		if patternMatches(rule.pattern, path) {
			return rule, true
		}
	}
	return nil, false
}

func methodMatches(pattern, method string) bool {
	if pattern == "*" {
		return true
	}
	return strings.EqualFold(pattern, method)
}

func patternMatches(pattern, value string) bool {
	return compilePattern(pattern).MatchString(value)
}

func compilePattern(pattern string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	for _, r := range pattern {
		if r == '*' {
			b.WriteString(".*")
			continue
		}
		b.WriteString(regexp.QuoteMeta(string(r)))
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}
