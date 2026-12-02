// Package exec executes generated scripts statement by statement.
package exec

import (
	"fmt"
	"strings"
)

// SplitStatements divides a SQL script into the individual statements that
// should be sent to the server. A semicolon only separates statements outside
// string literals, quoted identifiers, line comments and block comments;
// doubled delimiters inside those contexts are literal characters.
func SplitStatements(script string) ([]string, error) {
	var statements []string
	start := 0
	i := 0
	for i < len(script) {
		var end int
		var err error
		switch script[i] {
		case '\'':
			end, err = scanSingleQuoted(script, i)
		case '"':
			end, err = scanDelimited(script, i, '"')
		case '`':
			end, err = scanDelimited(script, i, '`')
		case '-':
			if i+1 < len(script) && script[i+1] == '-' {
				end = scanLineComment(script, i)
			} else {
				end = i + 1
			}
		case '/':
			if i+1 < len(script) && script[i+1] == '*' {
				end, err = scanBlockComment(script, i)
			} else {
				end = i + 1
			}
		case ';':
			if statement := strings.TrimSpace(script[start:i]); statement != "" {
				statements = append(statements, statement)
			}
			i++
			start = i
			continue
		default:
			i++
			continue
		}
		if err != nil {
			return nil, err
		}
		i = end
	}
	if statement := strings.TrimSpace(script[start:]); statement != "" {
		statements = append(statements, statement)
	}
	return statements, nil
}

// scanSingleQuoted returns the index just past the string literal opening at
// start. A doubled quote (”) is a literal quote, not the end of the literal.
func scanSingleQuoted(s string, start int) (int, error) {
	i := start + 1
	for i < len(s) {
		if s[i] == '\'' {
			if i+1 < len(s) && s[i+1] == '\'' {
				i += 2
				continue
			}
			return i + 1, nil
		}
		i++
	}
	return 0, fmt.Errorf("unterminated string literal at offset %d", start)
}

// scanDelimited returns the index just past the quoted identifier opening at
// start with the given delimiter. A doubled delimiter is literal.
func scanDelimited(s string, start int, delimiter byte) (int, error) {
	i := start + 1
	for i < len(s) {
		if s[i] == delimiter {
			if i+1 < len(s) && s[i+1] == delimiter {
				i += 2
				continue
			}
			return i + 1, nil
		}
		i++
	}
	return 0, fmt.Errorf("unterminated quoted identifier at offset %d", start)
}

// scanLineComment returns the index just past a "--" line comment.
func scanLineComment(s string, start int) int {
	if i := strings.IndexByte(s[start:], '\n'); i >= 0 {
		return start + i + 1
	}
	return len(s)
}

// scanBlockComment returns the index just past a "/* ... */" block comment.
func scanBlockComment(s string, start int) (int, error) {
	if i := strings.Index(s[start+2:], "*/"); i >= 0 {
		return start + 2 + i + 2, nil
	}
	return 0, fmt.Errorf("unterminated block comment at offset %d", start)
}
