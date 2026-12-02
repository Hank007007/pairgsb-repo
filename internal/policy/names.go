// Package policy holds tenant-facing naming rules.
package policy

import (
	"fmt"
	"strings"
)

// forbiddenSequences lists character sequences that may not appear in a
// tenant-supplied field name.
var forbiddenSequences = []string{";", " ", "--"}

// ValidateName reports whether name is acceptable for a tenant-defined field.
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("field name must not be empty")
	}
	for _, seq := range forbiddenSequences {
		if strings.Contains(name, seq) {
			return fmt.Errorf("field name %q contains forbidden sequence %q", name, seq)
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
