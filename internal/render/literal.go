package render

import "strings"

// RenderDefault renders value as a string literal for the given dialect.
// A single quote is written twice for both dialects. MySQL additionally
// treats backslash as an escape introducer, so backslashes and the control
// bytes it would otherwise swallow are written as escape sequences to keep
// the tenant's value unchanged after the server parses it.
func RenderDefault(kind Kind, value string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range value {
		switch r {
		case '\'':
			b.WriteString("''")
		case '\\':
			if kind == MySQL {
				b.WriteString(`\\`)
			} else {
				b.WriteRune(r)
			}
		case '\n':
			if kind == MySQL {
				b.WriteString(`\n`)
			} else {
				b.WriteRune(r)
			}
		case '\r':
			if kind == MySQL {
				b.WriteString(`\r`)
			} else {
				b.WriteRune(r)
			}
		case '\f':
			if kind == MySQL {
				b.WriteString(`\f`)
			} else {
				b.WriteRune(r)
			}
		case '\b':
			if kind == MySQL {
				b.WriteString(`\b`)
			} else {
				b.WriteRune(r)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('\'')
	return b.String()
}
