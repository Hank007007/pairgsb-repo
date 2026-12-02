package render_test

import (
	"strings"
	"testing"

	"ddlsieve/internal/dialect"
	"ddlsieve/internal/render"
	"ddlsieve/internal/schema"
)

func ptr(value string) *string { return &value }

func TestGenerateAlterSimpleColumn(t *testing.T) {
	s := &schema.Schema{Tables: []schema.Table{{
		Name: "customers",
		Columns: []schema.Column{{
			Name:    "customer_id",
			Type:    schema.TypeString,
			NotNull: true,
		}},
	}}}

	got, err := render.Generate(dialect.NewPostgres(), s)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, fragment := range []string{"ALTER TABLE", "customers", "ADD COLUMN", "customer_id", "VARCHAR(255)", "NOT NULL"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Generate output missing %q:\n%s", fragment, got)
		}
	}
	if strings.Count(got, ";") != 1 {
		t.Fatalf("want one statement, got:\n%s", got)
	}
}

func TestGenerateCreateWithDefault(t *testing.T) {
	s := &schema.Schema{Tables: []schema.Table{{
		Name:      "orders",
		Operation: "create",
		Columns: []schema.Column{
			{Name: "order_id", Type: schema.TypeBigInt, NotNull: true},
			{Name: "note", Type: schema.TypeText, Default: ptr("hello")},
		},
	}}}

	got, err := render.Generate(dialect.NewMySQL(), s)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, fragment := range []string{
		"CREATE TABLE `orders` (",
		"`order_id` BIGINT NOT NULL",
		"`note` TEXT DEFAULT 'hello'",
	} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Generate output missing %q:\n%s", fragment, got)
		}
	}
}

func TestGenerateEmitsCheckAndCommentStatements(t *testing.T) {
	s := &schema.Schema{Tables: []schema.Table{{
		Name: "items",
		Columns: []schema.Column{{
			Name:    "qty",
			Type:    schema.TypeInteger,
			Comment: "count on hand",
			Check:   "qty > 0",
		}},
	}}}

	got, err := render.Generate(dialect.NewPostgres(), s)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	statements, err := splitForTest(got)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	// ADD COLUMN, COMMENT ON COLUMN, ADD CONSTRAINT
	if len(statements) != 3 {
		t.Fatalf("got %d statements, want 3:\n%s", len(statements), got)
	}
	if !strings.Contains(got, "COMMENT ON COLUMN") {
		t.Fatalf("missing comment statement:\n%s", got)
	}
	if !strings.Contains(got, "CHECK (") {
		t.Fatalf("missing check constraint:\n%s", got)
	}
}

func TestGenerateRejectsUnknownType(t *testing.T) {
	s := &schema.Schema{Tables: []schema.Table{{
		Name:    "t",
		Columns: []schema.Column{{Name: "c", Type: schema.ColumnType("money")}},
	}}}
	if _, err := render.Generate(dialect.NewPostgres(), s); err == nil {
		t.Fatal("Generate with unknown type = nil error, want error")
	}
}

func splitForTest(script string) ([]string, error) {
	var out []string
	for _, part := range strings.Split(script, ";\n") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out, nil
}
