package policy

import (
	"strings"

	"iamweave/internal/arn"
)

// MatchAction reports whether want (a concrete action name) is covered by
// action pattern. Action names are compared case-insensitively.
func MatchAction(pattern, want string) bool {
	return globMatch(NormalizeAction(pattern), NormalizeAction(want))
}

// MatchResource reports whether resource is matched by the resource pattern.
// Resource ARNs are compared case-sensitively.
func MatchResource(pattern, resource string) bool {
	p := strings.TrimSpace(pattern)
	r := strings.TrimSpace(resource)
	if p == "*" {
		return true
	}

	pa, perr := arn.Parse(p)
	ra, rerr := arn.Parse(r)
	if perr == nil && rerr == nil {
		return arnSegmentsMatch(pa, ra)
	}

	// A pattern that is not a valid ARN falls back to a whole-string match.
	return globMatch(p, r)
}

// arnSegmentsMatch compares the five ARN fields. Empty fields only match
// empty fields; wildcards follow the normal glob rules within one field.
func arnSegmentsMatch(pattern, value arn.ARN) bool {
	return globMatch(pattern.Partition, value.Partition) &&
		globMatch(pattern.Service, value.Service) &&
		globMatch(pattern.Region, value.Region) &&
		globMatch(pattern.Account, value.Account) &&
		globMatch(pattern.Resource, value.Resource)
}

// globMatch matches s against pattern. A '*' stands for zero or more
// characters, a '?' for exactly one character, and '**' is equivalent to '*'.
func globMatch(pattern, s string) bool {
	pidx, sidx := 0, 0
	star := -1
	starMatch := 0

	for sidx < len(s) {
		switch {
		case pidx < len(pattern) && (pattern[pidx] == '?' || pattern[pidx] == s[sidx]):
			pidx++
			sidx++
		case pidx < len(pattern) && pattern[pidx] == '*':
			star = pidx
			pidx++
			starMatch = sidx
		case star >= 0:
			pidx = star + 1
			starMatch++
			sidx = starMatch
		default:
			return false
		}
	}

	for pidx < len(pattern) && pattern[pidx] == '*' {
		pidx++
	}
	return pidx == len(pattern)
}
