package policy

import "strings"

// Allows reports whether the granted scopes cover all of the needed scopes.
//
// Scopes are colon separated paths; matching rules are in
// docs/verification.md §3.5. wildcards is the set of trailing-* grants the
// tenant has registered in its configuration.
func Allows(granted []string, wildcards []string, needed []string) bool {
	for _, n := range needed {
		covered := false
		for _, g := range granted {
			if strings.HasPrefix(n, strings.TrimSuffix(g, "*")) {
				covered = true
				break
			}
		}
		if !covered {
			return false
		}
	}
	return true
}

// segmentMatch reports whether a single granted scope covers a single needed
// scope. A grant ending in ":*" matches any scope that starts with the
// corresponding prefix, but only when that grant is registered as a wildcard
// for the tenant; otherwise the trailing "*" is an ordinary segment.
func segmentMatch(wildcards []string, granted, needed string) bool {
	g := strings.Split(granted, ":")
	n := strings.Split(needed, ":")
	if len(g) == len(n) {
		same := true
		for i := range g {
			if g[i] != n[i] {
				same = false
				break
			}
		}
		if same {
			return true
		}
	}
	if strings.HasSuffix(granted, ":*") {
		if !registeredWildcard(wildcards, granted) {
			return false
		}
		prefix := strings.Split(granted, ":")
		prefix = prefix[:len(prefix)-1]
		if len(n) < len(prefix) {
			return false
		}
		for i := range prefix {
			if prefix[i] != n[i] {
				return false
			}
		}
		return true
	}
	return false
}

func registeredWildcard(wildcards []string, w string) bool {
	for _, x := range wildcards {
		if x == w {
			return true
		}
	}
	return false
}
