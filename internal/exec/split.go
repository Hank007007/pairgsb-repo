// Package exec executes generated scripts statement by statement.
package exec

import "strings"

// SplitStatements divides a SQL script into the individual statements that
// should be sent to the server.
func SplitStatements(script string) ([]string, error) {
	parts := strings.Split(script, ";")
	statements := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		statements = append(statements, trimmed)
	}
	return statements, nil
}
