package render

import (
	"fmt"
	"regexp"
	"strings"
)

// namePattern is the shape a variable name must have in an env file.
var namePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Entry is one NAME=VALUE pair destined for an env file.
type Entry struct {
	Name  string
	Value string
}

// validateName reports whether name is a legal env variable name.
func validateName(name string) error {
	if !namePattern.MatchString(name) {
		return fmt.Errorf("render: illegal variable name %q", name)
	}
	return nil
}

// validateValue reports whether value can be written on a single env line.
func validateValue(name, value string) error {
	if strings.ContainsAny(value, "\n\r\x00") {
		return fmt.Errorf("render: value of %s contains a control character", name)
	}
	return nil
}

// Render turns a manifest's entries into env file content, one NAME=VALUE per
// line. The output order follows the order names first appear.
func Render(entries []Entry) (string, error) {
	seen := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		if err := validateName(e.Name); err != nil {
			return "", err
		}
		if err := validateValue(e.Name, e.Value); err != nil {
			return "", err
		}
		if _, ok := seen[e.Name]; ok {
			return "", fmt.Errorf("render: duplicate variable name %q", e.Name)
		}
		seen[e.Name] = struct{}{}
	}
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, "%s=%s\n", e.Name, e.Value)
	}
	return b.String(), nil
}
