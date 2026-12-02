package dialect

import (
	"ddlsieve/internal/render"
	"ddlsieve/internal/schema"
)

// Postgres renders SQL for PostgreSQL.
type Postgres struct{}

// NewPostgres returns the PostgreSQL dialect.
func NewPostgres() Postgres { return Postgres{} }

// Kind implements render.Dialect.
func (Postgres) Kind() render.Kind { return render.Postgres }

// TypeFor implements render.Dialect.
func (Postgres) TypeFor(columnType schema.ColumnType) (string, error) {
	return lookupType(postgresTypes, columnType)
}

// RenderCheck implements render.Dialect.
func (Postgres) RenderCheck(expression string, columns []string) (string, error) {
	return renderCheck(render.Postgres, expression, columns)
}
