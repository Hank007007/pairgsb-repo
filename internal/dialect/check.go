package dialect

import (
	"sort"
	"strings"

	"ddlsieve/internal/render"
)

// renderCheck quotes every reference to a column of the table inside a check
// expression and wraps the result in CHECK (...). The rewriting is lexical:
// only whole identifier tokens are quoted, never text inside string literals
// or already-quoted identifiers, and never part of a longer identifier.
func renderCheck(kind render.Kind, expression string, columns []string) (string, error) {
	names := make([]string, 0, len(columns))
	seen := make(map[string]bool, len(columns))
	for _, name := range columns {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	// Longest names first so a name that is a prefix of another matches the
	// longer one.
	sort.Slice(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })

	var out strings.Builder
	pos := 0
	for pos < len(expression) {
		if name, ok := matchColumn(expression, pos, names); ok {
			out.WriteString(render.QuoteIdent(kind, name))
			pos += len(name)
			continue
		}
		switch c := expression[pos]; c {
		case '\'':
			end := scanSingleQuoted(expression, pos)
			out.WriteString(expression[pos:end])
			pos = end
		case '"', '`':
			end := scanDelimited(expression, pos, c)
			out.WriteString(expression[pos:end])
			pos = end
		default:
			out.WriteByte(c)
			pos++
		}
	}
	return "CHECK (" + out.String() + ")", nil
}

// matchColumn reports whether a column name occurs at pos as a whole token,
// not glued to identifier characters on either side.
func matchColumn(expression string, pos int, names []string) (string, bool) {
	if pos > 0 && isIdentChar(expression[pos-1]) {
		return "", false
	}
	for _, name := range names {
		if !strings.HasPrefix(expression[pos:], name) {
			continue
		}
		if after := pos + len(name); after < len(expression) && isIdentChar(expression[after]) {
			continue
		}
		return name, true
	}
	return "", false
}

func isIdentChar(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// scanSingleQuoted returns the index just past the string literal that opens
// at start. A doubled quote (”) is a literal quote, not the end.
func scanSingleQuoted(s string, start int) int {
	i := start + 1
	for i < len(s) {
		if s[i] == '\'' {
			if i+1 < len(s) && s[i+1] == '\'' {
				i += 2
				continue
			}
			return i + 1
		}
		i++
	}
	return len(s)
}

// scanDelimited returns the index just past the quoted identifier that opens
// at start with the given delimiter. A doubled delimiter is literal.
func scanDelimited(s string, start int, delimiter byte) int {
	i := start + 1
	for i < len(s) {
		if s[i] == delimiter {
			if i+1 < len(s) && s[i+1] == delimiter {
				i += 2
				continue
			}
			return i + 1
		}
		i++
	}
	return len(s)
}
