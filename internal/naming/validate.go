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
	if handle == "" || strings.TrimSpace(handle) == "" {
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
		}
	}
	return nil
}

// ErrEmailDomainNotAllowed is returned when an email domain is not on the
// partner allowlist.
var ErrEmailDomainNotAllowed = errors.New("email domain is not an approved partner domain")

// ValidateEmailDomain reports whether domain belongs to one of the approved
// partner domains. Both sides are canonicalized to their A-label form and
// compared by whole name.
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

// CanonicalDomain returns the A-label form of a domain for use in lookup keys.
func CanonicalDomain(domain string) string {
	canonical, err := canonicalDomain(domain)
	if err != nil {
		return ""
	}
	return canonical
}

func canonicalDomain(domain string) (string, error) {
	domain = strings.TrimSpace(domain)
	domain = strings.TrimSuffix(domain, ".")
	if strings.HasSuffix(domain, ".") {
		return "", errors.New("domain has multiple trailing dots")
	}
	domain = strings.ToLower(domain)
	if domain == "" {
		return "", errors.New("domain must not be empty")
	}
	ascii, err := idna.Lookup.ToASCII(domain)
	if err != nil {
		return "", err
	}
	if ascii == "" {
		return "", errors.New("domain must not be empty")
	}
	return ascii, nil
}

// Email is a normalized email address.
type Email struct {
	Local  string
	Domain string
}

// String returns the normalized address.
func (e Email) String() string {
	return e.Local + "@" + e.Domain
}

// ParseEmail validates the shape of an email address and returns its
// normalized form. The local part uses handle normalization and the domain
// uses the same A-label canonicalization as the account index.
func ParseEmail(email string) (Email, error) {
	email = strings.TrimSpace(email)
	if strings.Count(email, "@") != 1 {
		return Email{}, invalid("email", "must contain exactly one @")
	}
	local, domain, _ := strings.Cut(email, "@")
	if strings.TrimSpace(local) == "" {
		return Email{}, invalid("email", "local part must not be empty")
	}
	if strings.TrimSpace(domain) == "" {
		return Email{}, invalid("email", "domain must not be empty")
	}
	canonical, err := canonicalDomain(domain)
	if err != nil {
		return Email{}, invalid("email", "domain is not valid")
	}
	return Email{Local: NormalizeHandle(local), Domain: canonical}, nil
}
