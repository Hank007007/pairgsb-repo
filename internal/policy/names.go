// Package policy holds tenant-facing naming rules.
package policy

import (
	"fmt"
	"unicode/utf8"
)

// maxNameLength is the longest acceptable tenant-supplied field name.
const maxNameLength = 63

// ValidateName reports whether name is acceptable for a tenant-defined field.
// A valid name matches the grammar in ddl-spec.md section 1.2: an ASCII
// letter or underscore followed by ASCII letters, digits and underscores.
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("field name must not be empty")
	}
	if len(name) > maxNameLength {
		return fmt.Errorf("field name %q is longer than %d characters", name, maxNameLength)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_':
		case i > 0 && c >= '0' && c <= '9':
		default:
			r, _ := utf8.DecodeRuneInString(name[i:])
			return fmt.Errorf("field name %q contains invalid character %q", name, r)
		}
	}
	return nil
}

// ValidateNames checks every name in the slice and returns the first failure.
func ValidateNames(names []string) error {
	for _, name := range names {
		if err := ValidateName(name); err != nil {
			return err
		}
	}
	return nil
}
