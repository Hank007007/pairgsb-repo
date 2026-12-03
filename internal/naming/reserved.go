package naming

import "strings"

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
	_, ok := reservedHandles[strings.ToLower(handle)]
	return ok
}
