package naming

import (
	"strings"
	"unicode"
)

var reservedHandles = map[string]struct{}{
	"abuse":         {},
	"admin":         {},
	"administrator": {},
	"foldlatch":     {},
	"help":          {},
	"hostmaster":    {},
	"postmaster":    {},
	"root":          {},
	"security":      {},
	"support":       {},
	"system":        {},
	"webmaster":     {},
}

// IsReserved reports whether a handle is on the reserved-name list.
func IsReserved(handle string) bool {
	key := removeCombiningMarks(NormalizeHandle(handle))
	_, ok := reservedHandles[key]
	return ok
}

// removeCombiningMarks drops combining marks so reserved-name matching is
// insensitive to marks introduced by case folding, such as the dot that
// follows the dotted capital I.
func removeCombiningMarks(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsMark(r) {
			return -1
		}
		return r
	}, s)
}
