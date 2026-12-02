// Package schema contains the declarative model accepted by ddlsieve.
package schema

import (
	"bytes"
	"encoding/json"
	"fmt"

	"ddlsieve/internal/policy"
)

// ColumnType names a portable column type. The concrete SQL type is chosen by
// the dialect renderer.
type ColumnType string

const (
	TypeText      ColumnType = "text"
	TypeString    ColumnType = "string"
	TypeInteger   ColumnType = "integer"
	TypeBigInt    ColumnType = "bigint"
	TypeBoolean   ColumnType = "boolean"
	TypeTimestamp ColumnType = "timestamp"
	TypeJSON      ColumnType = "json"
	TypeDecimal   ColumnType = "decimal"
)

// Column is one field declared by a tenant.
type Column struct {
	Name    string     `json:"name"`
	Type    ColumnType `json:"type"`
	Default *string    `json:"default,omitempty"`
	NotNull bool       `json:"not_null,omitempty"`
	Comment string     `json:"comment,omitempty"`
	Check   string     `json:"check,omitempty"`
}

// Table groups columns that belong to the same relation.
//
// Operation is either "create" (emit CREATE TABLE) or "alter" (emit
// ALTER TABLE ... ADD COLUMN for each column). An empty operation means
// "alter".
type Table struct {
	Name      string   `json:"name"`
	Operation string   `json:"operation,omitempty"`
	Columns   []Column `json:"columns"`
}

// Schema is a complete migration request.
type Schema struct {
	Name   string  `json:"name,omitempty"`
	Tables []Table `json:"tables"`

	// Strict enables policy checks on tenant-supplied names before any SQL is
	// generated. Embedders decide whether to enable it.
	Strict bool `json:"-"`
}

// Validate applies the configured policy to the schema.
func (s *Schema) Validate() error {
	if !s.Strict {
		return nil
	}
	for _, table := range s.Tables {
		if table.Name == "" {
			return fmt.Errorf("table name must not be empty")
		}
		for _, column := range table.Columns {
			if err := policy.ValidateName(column.Name); err != nil {
				return fmt.Errorf("table %q: %w", table.Name, err)
			}
		}
	}
	return nil
}

// Parse decodes a JSON schema document. Strict mode is never enabled by the
// document itself; it is a property of the embedding application.
func Parse(data []byte) (*Schema, error) {
	var s Schema
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	return &s, nil
}
