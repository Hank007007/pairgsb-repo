package render

import "strings"

// RenderDefault renders value as a string literal for the given dialect.
func RenderDefault(kind Kind, value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
