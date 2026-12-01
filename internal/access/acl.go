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
		if _, ok := allowed[r]; !ok {
			return false
		}
	}
	return true
}

// Mask returns a display form of value that keeps only its shape: the length
// band and the first two characters, with the remainder replaced by '*'.
func Mask(value string) string {
	runes := []rune(value)
	n := len(runes)
	keep := 2
	if n < keep {
		keep = n
	}
	return fmt.Sprintf("%d-%d chars %s%s", n, n+3, string(runes[:keep]), strings.Repeat("*", n-keep))
}
