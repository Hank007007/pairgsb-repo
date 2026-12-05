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
	return segmentMatch(normalizeSegments(pattern), normalizeSegments(exe), false)
}

// normalizeSegments splits a path into segments and normalizes them before
// comparison: empty segments from duplicate or leading/trailing separators
// are dropped, "." segments are removed, and ".." removes the preceding
// segment (clamped at the root so ".." cannot escape above an absolute
// path's parent). Normalization happens before any matching.
func normalizeSegments(path string) []string {
	segments := make([]string, 0, len(path))
	for _, segment := range strings.Split(path, "/") {
		switch segment {
		case "", ".":
			continue
		case "..":
			if len(segments) > 0 {
				segments = segments[:len(segments)-1]
			}
		default:
			segments = append(segments, segment)
		}
	}
	return segments
}

// segmentMatch compares path segments. A pattern segment equal to "**"
// matches zero or more consecutive subject segments; any other pattern
// segment is matched against one subject segment with matchGlob, so "*" and
// "?" never cross a separator. When subtree is false the whole subject must
// be consumed by the whole pattern (exe anchoring); when subtree is true the
// pattern only has to match a leading run of subject segments (cgroup
// hierarchy descent).
func segmentMatch(pattern, subject []string, subtree bool) bool {
	patternCount, subjectCount := len(pattern), len(subject)

	// dp[i][j] is true when pattern[:i] matches subject[:j].
	dp := make([][]bool, patternCount+1)
	for i := range dp {
		dp[i] = make([]bool, subjectCount+1)
	}
	dp[0][0] = true

	for i := 1; i <= patternCount; i++ {
		if pattern[i-1] == "**" {
			for j := 0; j <= subjectCount; j++ {
				dp[i][j] = dp[i-1][j] // "**" matches zero segments
				if j > 0 {
					dp[i][j] = dp[i][j] || dp[i][j-1] // consume one more segment
				}
			}
			continue
		}
		for j := 1; j <= subjectCount; j++ {
			dp[i][j] = dp[i-1][j-1] && matchGlob(pattern[i-1], subject[j-1])
		}
	}

	if subtree {
		for j := 0; j <= subjectCount; j++ {
			if dp[patternCount][j] {
				return true
			}
		}
		return false
	}
	return dp[patternCount][subjectCount]
}

// matchCgroup reports whether cgroup is the named cgroup or sits beneath it.
// Comparison is segment-wise: a pattern matches a leading run of whole
// segments, so "/system.slice/tooling" covers "/system.slice/tooling/x" but
// never the sibling "/system.slice/tooling-evil".
func matchCgroup(pattern, cgroup string) bool {
	if pattern == "" {
		return true
	}
	if cgroup == "" {
		return false
	}
	return segmentMatch(normalizeSegments(pattern), normalizeSegments(cgroup), true)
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
