package policy

import (
	"strings"
)

// matchGlob reports whether subject matches pattern. A '*' in the pattern
// matches any run of characters and '?' matches a single character.
func matchGlob(pattern, subject string) bool {
	pi, si := 0, 0
	starPi, starSi := -1, -1
	for si < len(subject) {
		if pi < len(pattern) && (pattern[pi] == '?' || pattern[pi] == subject[si]) {
			pi++
			si++
			continue
		}
		if pi < len(pattern) && pattern[pi] == '*' {
			starPi = pi
			starSi = si
			pi++
			continue
		}
		if starPi >= 0 {
			pi = starPi + 1
			starSi++
			si = starSi
			continue
		}
		return false
	}
	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}
	return pi == len(pattern)
}

// MatchExe reports whether the executable path satisfies the rule's exe
// condition.
func MatchExe(pattern, exe string) bool {
	if pattern == "" {
		return true
	}
	if exe == "" {
		return false
	}
	return matchGlob(pattern, exe)
}

// matchCgroup reports whether cgroup falls under pattern.
func matchCgroup(pattern, cgroup string) bool {
	if pattern == "" {
		return true
	}
	if cgroup == "" {
		return false
	}
	return strings.HasPrefix(strings.TrimSuffix(cgroup, "/"), strings.TrimSuffix(pattern, "/"))
}

// MatchCgroup reports whether the cgroup path satisfies the rule's cgroup
// condition.
func MatchCgroup(pattern, cgroup string) bool {
	return matchCgroup(pattern, cgroup)
}

// MatchGroups reports whether any of the rule's groups is held by the
// subject.
func MatchGroups(want []uint32, have []uint32) bool {
	if len(want) == 0 {
		return true
	}
	for _, w := range want {
		for _, h := range have {
			if w == h {
				return true
			}
		}
	}
	return false
}
