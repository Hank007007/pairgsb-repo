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
	if strings.ContainsRune(value, '\n') {
		return fmt.Errorf("render: value of %s contains a line break", name)
	}
	return nil
}

// Render turns a manifest's entries into env file content, one NAME=VALUE per
// line. The output order follows the order names first appear.
func Render(entries []Entry) (string, error) {
	values := make(map[string]string, len(entries))
	order := make([]string, 0, len(entries))
	for _, e := range entries {
		if _, ok := values[e.Name]; !ok {
			order = append(order, e.Name)
		}
		values[e.Name] = e.Value
	}
	var b strings.Builder
	for _, name := range order {
		fmt.Fprintf(&b, "%s=%s\n", name, values[name])
	}
	return b.String(), nil
}
