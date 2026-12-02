package render

import "strings"

// Kind identifies the SQL dialect that owns a script.
type Kind string

const (
	// Postgres is the PostgreSQL dialect.
	Postgres Kind = "postgres"
	// MySQL is the MySQL dialect.
	MySQL Kind = "mysql"
)

// QuoteIdent renders name as a quoted identifier for the given dialect.
// Each dialect uses its own delimiter, and a delimiter embedded in the name
// is written twice so the quoted identifier cannot terminate early.
func QuoteIdent(kind Kind, name string) string {
	if kind == MySQL {
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
