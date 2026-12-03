package naming

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// MaxHandleRunes is the maximum length of a handle, measured in runes.
const MaxHandleRunes = 64

// ValidationError reports an input that violates a naming rule.
type ValidationError struct {
	Field  string
	Detail string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Detail
	}
	return e.Field + ": " + e.Detail
}

func invalid(field, detail string) error {
	return &ValidationError{Field: field, Detail: detail}
}

// ValidateHandle applies the handle character rules.
func ValidateHandle(handle string) error {
	if handle == "" {
		return invalid("handle", "must not be empty")
	}
	if !utf8.ValidString(handle) {
		return invalid("handle", "must be valid UTF-8")
	}
	if utf8.RuneCountInString(handle) > MaxHandleRunes {
		return invalid("handle", fmt.Sprintf("must be at most %d characters", MaxHandleRunes))
	}
	for _, r := range handle {
		switch {
		case unicode.Is(unicode.Cc, r):
			return invalid("handle", fmt.Sprintf("contains control character %U", r))
		case unicode.Is(unicode.Zl, r):
			return invalid("handle", fmt.Sprintf("contains line separator %U", r))
		case unicode.Is(unicode.Zp, r):
			return invalid("handle", fmt.Sprintf("contains paragraph separator %U", r))
		}
	}
	return nil
}

// ErrEmailDomainNotAllowed is returned when an email domain is not on the
// partner allowlist.
var ErrEmailDomainNotAllowed = errors.New("email domain is not an approved partner domain")

// ValidateEmailDomain reports whether domain belongs to one of the approved
// partner domains.
func ValidateEmailDomain(domain string, partners []string) error {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if domain == "" {
		return ErrEmailDomainNotAllowed
	}
	for _, partner := range partners {
		partner = strings.ToLower(strings.TrimSpace(partner))
		if partner == "" {
			continue
		}
		if strings.HasSuffix(domain, partner) {
			return nil
		}
	}
	return ErrEmailDomainNotAllowed
}

// CanonicalDomain returns the A-label form of a domain for use in lookup keys.
func CanonicalDomain(domain string) string {
	domain = strings.TrimSpace(domain)
	domain = strings.TrimSuffix(domain, ".")
	domain = strings.ToLower(domain)
	if domain == "" {
		return ""
	}
	ascii, err := idna.Lookup.ToASCII(domain)
	if err != nil {
		return domain
	}
	return strings.TrimSuffix(ascii, ".")
}
