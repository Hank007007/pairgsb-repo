package render

import (
	"fmt"
	"strings"

	"ddlsieve/internal/schema"
)

// Dialect is the part of SQL generation that varies between database
// families.
type Dialect interface {
	Kind() Kind
	TypeFor(schema.ColumnType) (string, error)
	RenderCheck(expression string, columns []string) (string, error)
}

// Generate turns a declarative schema into an executable SQL script.
func Generate(d Dialect, s *schema.Schema) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}

	kind := d.Kind()
	var statements []string

	for _, table := range s.Tables {
		if table.Name == "" {
			return "", fmt.Errorf("table name must not be empty")
		}
		tableIdent := QuoteIdent(kind, table.Name)
		columnNames := make([]string, 0, len(table.Columns))
		for _, column := range table.Columns {
			columnNames = append(columnNames, column.Name)
		}
		operation := table.Operation
		if operation == "" {
			operation = "alter"
		}

		switch operation {
		case "create":
			defs := make([]string, 0, len(table.Columns))
			for _, column := range table.Columns {
				def, err := columnDefinition(d, column)
				if err != nil {
					return "", fmt.Errorf("table %q column %q: %w", table.Name, column.Name, err)
				}
				defs = append(defs, def)
			}
			statements = append(statements, "CREATE TABLE "+tableIdent+" (\n  "+strings.Join(defs, ",\n  ")+"\n)")

			if kind == Postgres {
				for _, column := range table.Columns {
					if column.Comment != "" {
						statements = append(statements, commentStatement(d, tableIdent, column))
					}
				}
			}
			for _, column := range table.Columns {
				if column.Check == "" {
					continue
				}
				check, err := checkStatement(d, tableIdent, table.Name, column, columnNames)
				if err != nil {
					return "", fmt.Errorf("table %q column %q: %w", table.Name, column.Name, err)
				}
				statements = append(statements, check)
			}
		case "alter":
			for _, column := range table.Columns {
				def, err := columnDefinition(d, column)
				if err != nil {
					return "", fmt.Errorf("table %q column %q: %w", table.Name, column.Name, err)
				}
				statements = append(statements, "ALTER TABLE "+tableIdent+" ADD COLUMN "+def)
				if kind == Postgres && column.Comment != "" {
					statements = append(statements, commentStatement(d, tableIdent, column))
				}
				if column.Check != "" {
					check, err := checkStatement(d, tableIdent, table.Name, column, columnNames)
					if err != nil {
						return "", fmt.Errorf("table %q column %q: %w", table.Name, column.Name, err)
					}
					statements = append(statements, check)
				}
			}
		default:
			return "", fmt.Errorf("table %q: unknown operation %q", table.Name, operation)
		}
	}

	if len(statements) == 0 {
		return "", nil
	}
	return strings.Join(statements, ";\n") + ";\n", nil
}

func columnDefinition(d Dialect, column schema.Column) (string, error) {
	typ, err := d.TypeFor(column.Type)
	if err != nil {
		return "", err
	}
	parts := []string{QuoteIdent(d.Kind(), column.Name), typ}
	if column.NotNull {
		parts = append(parts, "NOT NULL")
	}
	if column.Default != nil {
		parts = append(parts, "DEFAULT "+RenderDefault(d.Kind(), *column.Default))
	}
	if d.Kind() == MySQL && column.Comment != "" {
		parts = append(parts, "COMMENT "+RenderDefault(d.Kind(), column.Comment))
	}
	return strings.Join(parts, " "), nil
}

func commentStatement(d Dialect, tableIdent string, column schema.Column) string {
	return "COMMENT ON COLUMN " + tableIdent + "." + QuoteIdent(d.Kind(), column.Name) +
		" IS " + RenderDefault(d.Kind(), column.Comment)
}

func checkStatement(d Dialect, tableIdent, tableName string, column schema.Column, columnNames []string) (string, error) {
	expr, err := d.RenderCheck(column.Check, columnNames)
	if err != nil {
		return "", err
	}
	constraint := QuoteIdent(d.Kind(), "ck_"+tableName+"_"+column.Name)
	return "ALTER TABLE " + tableIdent + " ADD CONSTRAINT " + constraint + " " + expr, nil
}
