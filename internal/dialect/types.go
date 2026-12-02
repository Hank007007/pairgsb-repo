// Package dialect implements the SQL-family specific parts of ddlsieve.
package dialect

import (
	"fmt"

	"ddlsieve/internal/schema"
)

// postgresTypes maps each portable column type onto its PostgreSQL spelling.
var postgresTypes = map[schema.ColumnType]string{
	schema.TypeText:      "TEXT",
	schema.TypeString:    "VARCHAR(255)",
	schema.TypeInteger:   "INTEGER",
	schema.TypeBigInt:    "BIGINT",
	schema.TypeBoolean:   "BOOLEAN",
	schema.TypeTimestamp: "TIMESTAMPTZ",
	schema.TypeJSON:      "JSONB",
	schema.TypeDecimal:   "NUMERIC(18,4)",
}

// mysqlTypes maps each portable column type onto its MySQL spelling.
var mysqlTypes = map[schema.ColumnType]string{
	schema.TypeText:      "TEXT",
	schema.TypeString:    "VARCHAR(255)",
	schema.TypeInteger:   "INTEGER",
	schema.TypeBigInt:    "BIGINT",
	schema.TypeBoolean:   "BOOLEAN",
	schema.TypeTimestamp: "TIMESTAMP",
	schema.TypeJSON:      "JSON",
	schema.TypeDecimal:   "NUMERIC(18,4)",
}

func lookupType(table map[schema.ColumnType]string, columnType schema.ColumnType) (string, error) {
	sqlType, ok := table[columnType]
	if !ok {
		return "", fmt.Errorf("unsupported column type %q", columnType)
	}
	return sqlType, nil
}
