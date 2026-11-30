package policy

import "strings"

// MatchAction reports whether want (a concrete action name) is covered by
// action pattern.
func MatchAction(pattern, want string) bool {
	p := NormalizeAction(pattern)
	if !strings.ContainsAny(p, "*?") {
		return strings.EqualFold(p, want)
	}
	if strings.HasPrefix(p, "*") && strings.HasSuffix(p, "*") && len(p) >= 2 {
		return strings.Contains(want, strings.Trim(p, "*"))
	}
	if strings.HasSuffix(p, "*") {
		return strings.HasPrefix(want, strings.TrimSuffix(p, "*"))
	}
	if strings.HasPrefix(p, "*") {
		return strings.HasSuffix(want, strings.TrimPrefix(p, "*"))
	}
	return p == want
}

// MatchResource reports whether resource is matched by the resource pattern.
func MatchResource(pattern, resource string) bool {
	p := strings.TrimSpace(pattern)
	r := strings.TrimSpace(resource)
	if p == "*" {
		return true
	}

	pp := strings.SplitN(p, "/", 2)
	rp := strings.SplitN(r, "/", 2)
	if len(pp) != len(rp) {
		return false
	}
	if !globMatch(pp[0], rp[0]) {
		return false
	}
	if len(pp) == 2 {
		return globMatch(pp[1], rp[1])
	}
	return true
}

// globMatch matches s against pattern. A '*' stands for a run of characters
// and a '?' for one character.
func globMatch(pattern, s string) bool {
	if !strings.Contains(pattern, "*") && !strings.Contains(pattern, "?") {
		return pattern == s
	}
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") && len(pattern) >= 2 {
		return strings.Contains(s, strings.Trim(pattern, "*"))
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(s, strings.TrimSuffix(pattern, "*"))
	}
	if strings.HasPrefix(pattern, "*") {
		return strings.HasSuffix(s, strings.TrimPrefix(pattern, "*"))
	}
	return pattern == s
}
