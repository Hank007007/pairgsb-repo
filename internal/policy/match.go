package policy

import (
	"strings"
)

// matchGlob reports whether subject matches pattern. A '*' in the pattern
// matches any run of characters and '?' matches a single character. It is
// applied to single path segments, so its wildcards never span a separator.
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

// normalizeSegments splits path into its segments, removing "." segments,
// resolving ".." against the segments already seen, collapsing duplicate
// separators, and dropping any trailing separator.
func normalizeSegments(path string) []string {
	var out []string
	for _, seg := range strings.Split(path, "/") {
		switch seg {
		case "", ".":
			continue
		case "..":
			if len(out) > 0 {
				out = out[:len(out)-1]
			}
		default:
			out = append(out, seg)
		}
	}
	return out
}

// matchSegment reports whether one pattern segment matches one subject
// segment. A pattern segment of "*" matches any single segment; other
// wildcard segments are matched with matchGlob.
func matchSegment(pattern, segment string) bool {
	if pattern == "*" {
		return true
	}
	if strings.ContainsAny(pattern, "*?") {
		return matchGlob(pattern, segment)
	}
	return pattern == segment
}

// matchSegments reports whether pattern consumes the whole subject path. A
// "**" pattern segment matches zero or more consecutive subject segments.
func matchSegments(pattern, subject []string) bool {
	if len(pattern) == 0 {
		return len(subject) == 0
	}
	if pattern[0] == "**" {
		for i := 0; i <= len(subject); i++ {
			if matchSegments(pattern[1:], subject[i:]) {
				return true
			}
		}
		return false
	}
	if len(subject) == 0 {
		return false
	}
	return matchSegment(pattern[0], subject[0]) && matchSegments(pattern[1:], subject[1:])
}

// matchPrefix reports whether pattern consumes a leading portion of the
// subject path; the subject may continue below the matched point.
func matchPrefix(pattern, subject []string) bool {
	if len(pattern) == 0 {
		return true
	}
	if pattern[0] == "**" {
		for i := 0; i <= len(subject); i++ {
			if matchPrefix(pattern[1:], subject[i:]) {
				return true
			}
		}
		return false
	}
	if len(subject) == 0 {
		return false
	}
	return matchSegment(pattern[0], subject[0]) && matchPrefix(pattern[1:], subject[1:])
}

// MatchExe reports whether the executable path satisfies the rule's exe
// condition. Matching is by path segment and anchored at both ends.
func MatchExe(pattern, exe string) bool {
	if pattern == "" {
		return true
	}
	if exe == "" {
		return false
	}
	return matchSegments(normalizeSegments(pattern), normalizeSegments(exe))
}

// matchCgroup reports whether cgroup falls under pattern: the pattern must
// match a leading run of the cgroup's segments, so the cgroup may sit at or
// below the pattern's position, but a shared name prefix is not enough.
func matchCgroup(pattern, cgroup string) bool {
	if pattern == "" {
		return true
	}
	if cgroup == "" {
		return false
	}
	return matchPrefix(normalizeSegments(pattern), normalizeSegments(cgroup))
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
