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
		case unicode.Is(unicode.Cf, r):
			return invalid("handle", fmt.Sprintf("contains format character %U", r))
		case unicode.Is(unicode.Zl, r):
			return invalid("handle", fmt.Sprintf("contains line separator %U", r))
		case unicode.Is(unicode.Zp, r):
			return invalid("handle", fmt.Sprintf("contains paragraph separator %U", r))
		case isBidiControl(r):
			return invalid("handle", fmt.Sprintf("contains bidi control %U", r))
		}
	}
	return nil
}

// isBidiControl reports whether r is one of the explicit bidirectional
// control characters.
func isBidiControl(r rune) bool {
	switch r {
	case 0x200E, 0x200F, 0x202A, 0x202B, 0x202C, 0x202D, 0x202E,
		0x2066, 0x2067, 0x2068, 0x2069:
		return true
	}
	return false
}

// ErrEmailDomainNotAllowed is returned when an email domain is not on the
// partner allowlist.
var ErrEmailDomainNotAllowed = errors.New("email domain is not an approved partner domain")

// ValidateEmailDomain reports whether domain belongs to one of the approved
// partner domains.
func ValidateEmailDomain(domain string, partners []string) error {
	domainKey, err := canonicalDomain(domain)
	if err != nil || domainKey == "" {
		return ErrEmailDomainNotAllowed
	}
	for _, partner := range partners {
		partnerKey, err := canonicalDomain(partner)
		if err != nil || partnerKey == "" {
			continue
		}
		if domainKey == partnerKey {
			return nil
		}
	}
	return ErrEmailDomainNotAllowed
}

// SplitEmail checks the email shape: exactly one @ with a non-empty local
// part and a non-empty domain part.
func SplitEmail(email string) (local, domain string, err error) {
	email = strings.TrimSpace(email)
	if strings.Count(email, "@") != 1 {
		return "", "", errors.New("email must contain exactly one @")
	}
	local, domain, _ = strings.Cut(email, "@")
	if local == "" {
		return "", "", errors.New("email local part must not be empty")
	}
	if domain == "" {
		return "", "", errors.New("email domain must not be empty")
	}
	return local, domain, nil
}

// ValidateEmail applies the email shape and partner-domain rules and returns
// the stored normalized form.
func ValidateEmail(email string, partners []string) (string, error) {
	local, domain, err := SplitEmail(email)
	if err != nil {
		return "", err
	}
	if err := ValidateEmailDomain(domain, partners); err != nil {
		return "", err
	}
	return local + "@" + CanonicalDomain(domain), nil
}

// CanonicalDomain returns the A-label form of a domain for use in lookup keys.
func CanonicalDomain(domain string) string {
	canonical, err := canonicalDomain(domain)
	if err != nil {
		return ""
	}
	return canonical
}

// canonicalDomain trims surrounding whitespace, removes one trailing dot,
// converts the domain to its A-label form, and lowercases it.
func canonicalDomain(domain string) (string, error) {
	domain = strings.TrimSpace(domain)
	domain = strings.TrimSuffix(domain, ".")
	if domain == "" {
		return "", ErrEmailDomainNotAllowed
	}
	ascii, err := idna.Lookup.ToASCII(domain)
	if err != nil {
		return "", err
	}
	return strings.ToLower(strings.TrimSuffix(ascii, ".")), nil
}
