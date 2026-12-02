package dialect

import (
	"strings"
	"testing"

	"ddlsieve/internal/schema"
)

func TestTypeForKnownTypes(t *testing.T) {
	pg := NewPostgres()
	got, err := pg.TypeFor(schema.TypeString)
	if err != nil {
		t.Fatalf("TypeFor(string): %v", err)
	}
	if got != "VARCHAR(255)" {
		t.Fatalf("TypeFor(string) = %q, want VARCHAR(255)", got)
	}
}

func TestTypeForUnknownType(t *testing.T) {
	if _, err := NewMySQL().TypeFor(schema.ColumnType("blob")); err == nil {
		t.Fatal("TypeFor(blob) = nil error, want error")
	}
}

func TestRenderCheckWrapsExpression(t *testing.T) {
	for _, d := range []interface {
		RenderCheck(string, []string) (string, error)
	}{NewPostgres(), NewMySQL()} {
		got, err := d.RenderCheck("qty > 0", []string{"qty"})
		if err != nil {
			t.Fatalf("RenderCheck: %v", err)
		}
		if !strings.HasPrefix(got, "CHECK (") || !strings.HasSuffix(got, ")") {
			t.Fatalf("RenderCheck = %q, want CHECK (...) wrapper", got)
		}
		if !strings.Contains(got, "qty") || !strings.Contains(got, "> 0") {
			t.Fatalf("RenderCheck = %q, want expression preserved", got)
		}
	}
}
