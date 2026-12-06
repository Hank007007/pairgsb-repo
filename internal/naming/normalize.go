// Package naming holds the identity rules shared by every entry point:
// normalization, handle validation, partner-domain validation, and the
// lookup key used by the account index.
package naming

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// AccountDomain is the domain under which platform handles are registered.
const AccountDomain = "accounts.foldlatch.test"

var foldCaser = cases.Fold()

// NormalizeHandle returns the normalized form of a handle. The result is
// used both for display fallbacks and for deriving lookup keys.
func NormalizeHandle(handle string) string {
	handle = strings.TrimSpace(handle)
	handle = removeFormatChars(handle)
	handle = foldCaser.String(handle)
	return norm.NFKC.String(handle)
}

// removeFormatChars drops Unicode format characters (category Cf), which
// includes zero-width spaces, joiners, byte-order marks, soft hyphens, and
// bidi controls.
func removeFormatChars(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
}

// LookupKey builds the index key for a local part and domain pair.
func LookupKey(local, domain string) string {
	localKey := NormalizeHandle(local)
	domainKey := CanonicalDomain(domain)
	if domainKey == "" {
		return localKey
	}
	return localKey + "@" + domainKey
}
