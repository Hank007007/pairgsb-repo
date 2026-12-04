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
	key := removeMarks(NormalizeHandle(handle))
	_, ok := reservedHandles[key]
	return ok
}

func removeMarks(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.Is(unicode.M, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
