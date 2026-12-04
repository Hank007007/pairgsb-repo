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

// NormalizeHandle returns the normalized form of a handle. The result is
// used both for display fallbacks and for deriving lookup keys. It applies
// the documented order: trim whitespace, remove format characters, full case
// fold, then NFKC.
func NormalizeHandle(handle string) string {
	handle = strings.TrimSpace(handle)
	handle = removeFormat(handle)
	handle = cases.Fold().String(handle)
	return norm.NFKC.String(handle)
}

func removeFormat(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.Is(unicode.Cf, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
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
