package dialect

import (
	"ddlsieve/internal/render"
	"ddlsieve/internal/schema"
)

// MySQL renders SQL for MySQL.
type MySQL struct{}

// NewMySQL returns the MySQL dialect.
func NewMySQL() MySQL { return MySQL{} }

// Kind implements render.Dialect.
func (MySQL) Kind() render.Kind { return render.MySQL }

// TypeFor implements render.Dialect.
func (MySQL) TypeFor(columnType schema.ColumnType) (string, error) {
	return lookupType(mysqlTypes, columnType)
}

// RenderCheck implements render.Dialect.
func (MySQL) RenderCheck(expression string, columns []string) (string, error) {
	return renderCheck(render.MySQL, expression, columns)
}
