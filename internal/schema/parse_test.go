package schema_test

import (
	"os"
	"path/filepath"
	"testing"

	"grantmesh/internal/schema"
)

func loadRepo(t *testing.T) *schema.Schema {
	t.Helper()
	path := filepath.Join("..", "..", "schema", "grants.schema")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	s, err := schema.Parse(string(b))
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return s
}

func TestParseRepoSchema(t *testing.T) {
	s := loadRepo(t)
	for _, name := range []string{"user", "group", "folder", "document", "project"} {
		if _, ok := s.Type(name); !ok {
			t.Fatalf("type %q missing", name)
		}
	}
	if s.MaxDepth != 64 {
		t.Fatalf("maxDepth = %d, want 64", s.MaxDepth)
	}
	if s.Version == "" {
		t.Fatal("schema version is empty")
	}

	doc, _ := s.Type("document")
	if _, ok := doc.Permissions["view"]; !ok {
		t.Fatal("document.view missing")
	}
	if _, ok := doc.Permissions["edit"]; !ok {
		t.Fatal("document.edit missing")
	}
	rel, ok := doc.Relations["viewer"]
	if !ok {
		t.Fatal("document.viewer missing")
	}
	if len(rel.Allowed) != 4 {
		t.Fatalf("document.viewer allows %d subject forms, want 4", len(rel.Allowed))
	}
}

func TestParseRejectsUnknownRelationInPermission(t *testing.T) {
	src := `type document
{
    relation owner: user
    permission view: owner + missing
}`
	if _, err := schema.Parse(src); err == nil {
		t.Fatal("expected error for unknown relation reference")
	}
}

func TestParseDefaultMaxDepth(t *testing.T) {
	src := `type user
{
    relation manager: user
}`
	s, err := schema.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if s.MaxDepth != schema.DefaultMaxDepth {
		t.Fatalf("maxDepth = %d, want default %d", s.MaxDepth, schema.DefaultMaxDepth)
	}
}
