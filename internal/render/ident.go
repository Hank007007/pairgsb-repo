package render

// Kind identifies the SQL dialect that owns a script.
type Kind string

const (
	// Postgres is the PostgreSQL dialect.
	Postgres Kind = "postgres"
	// MySQL is the MySQL dialect.
	MySQL Kind = "mysql"
)

// QuoteIdent renders name as a quoted identifier for the given dialect.
func QuoteIdent(kind Kind, name string) string {
	return "`" + name + "`"
}
