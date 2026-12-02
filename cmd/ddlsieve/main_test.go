package main

import (
	"os"
	"path/filepath"
	"testing"

	"ddlsieve/internal/dialect"
	"ddlsieve/internal/exec"
	"ddlsieve/internal/render"
	"ddlsieve/internal/schema"
)

// generateFromFile loads a JSON fixture and renders it with the given dialect.
func generateFromFile(t *testing.T, path, dialectName string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	s, err := schema.Parse(data)
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	var d render.Dialect
	switch dialectName {
	case "postgres":
		d = dialect.NewPostgres()
	case "mysql":
		d = dialect.NewMySQL()
	default:
		t.Fatalf("unknown dialect %s", dialectName)
	}
	script, err := render.Generate(d, s)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	return script
}

func TestFixtureCustomersRendersForBothDialects(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "customers.json")
	for _, name := range []string{"postgres", "mysql"} {
		script := generateFromFile(t, path, name)
		statements, err := exec.SplitStatements(script)
		if err != nil {
			t.Fatalf("%s: split: %v", name, err)
		}
		if len(statements) == 0 {
			t.Fatalf("%s: no statements generated", name)
		}
	}
}

func TestFixtureOrdersRendersForBothDialects(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "orders.json")
	for _, name := range []string{"postgres", "mysql"} {
		script := generateFromFile(t, path, name)
		if script == "" {
			t.Fatalf("%s: empty script", name)
		}
	}
}
