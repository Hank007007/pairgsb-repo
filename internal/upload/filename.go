package upload

import "strings"

// Sanitize turns a client-suggested file name into a form that can be used
// as one component of a storage key. It preserves Unicode and replaces path
// separators.
func Sanitize(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		switch r {
		case '"', '<', '>', ':', '|', '?', '*':
			return '_'
		}
		return r
	}, name)
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.TrimSpace(name)
	name = strings.TrimLeft(name, ".")
	return name
}

// IsSafeName reports whether name is acceptable as a single storage path
// component under the rules in docs/tenant-limits.md §6.1.
func IsSafeName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.HasPrefix(name, ".") {
		return false
	}
	for _, r := range name {
		if r == '/' || r == '\\' || r == 0 || r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// Placeholder is used when a suggested file name normalises to nothing.
const Placeholder = "upload"
