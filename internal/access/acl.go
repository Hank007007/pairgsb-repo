package access

import (
	"fmt"
	"strings"
)

// Subset reports whether reader is allowed by the tenant ACL.
func Subset(reader, tenantACL []string) bool {
	allowed := make(map[string]struct{}, len(tenantACL))
	for _, a := range tenantACL {
		allowed[a] = struct{}{}
	}
	for _, r := range reader {
		if _, ok := allowed[r]; ok {
			return true
		}
	}
	return false
}

// Mask returns a display form of value that keeps only its shape: the length
// band and the first two characters, with the remainder replaced by '*'.
func Mask(value string) string {
	if len(value) <= 2 {
		return value
	}
	n := len(value)
	return fmt.Sprintf("%d-%d chars %s%s", n, n+3, value[:2], strings.Repeat("*", n-2))
}
