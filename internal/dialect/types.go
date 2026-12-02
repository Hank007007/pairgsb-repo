// Package dialect implements the SQL-family specific parts of ddlsieve.
package dialect

import (
	"fmt"

	"ddlsieve/internal/schema"
)

// typeTable maps each portable column type onto the concrete spelling used by
// the supported dialects.
var typeTable = map[schema.ColumnType]string{
	schema.TypeText:      "TEXT",
	schema.TypeString:    "VARCHAR(255)",
	schema.TypeInteger:   "INTEGER",
	schema.TypeBigInt:    "BIGINT",
	schema.TypeBoolean:   "BOOLEAN",
	schema.TypeTimestamp: "TIMESTAMPTZ",
	schema.TypeJSON:      "JSONB",
	schema.TypeDecimal:   "NUMERIC(18,4)",
}

func lookupType(columnType schema.ColumnType) (string, error) {
	sqlType, ok := typeTable[columnType]
	if !ok {
		return "", fmt.Errorf("unsupported column type %q", columnType)
	}
	return sqlType, nil
}
