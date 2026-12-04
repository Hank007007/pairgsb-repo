package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatchExactPathAllow(t *testing.T) {
	store, err := NewStore([]Rule{
		{ID: "health", Method: "GET", Path: "/healthz", Effect: "allow"},
		{ID: "orders", Method: "GET", Path: "/api/orders", Effect: "allow"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rule, ok := store.Snapshot().Match("GET", "/api/orders")
	if !ok {
		t.Fatal("expected a match for GET /api/orders")
	}
	if rule.ID != "orders" {
		t.Fatalf("matched rule %q, want %q", rule.ID, "orders")
	}
	if rule.Effect != "allow" {
		t.Fatalf("effect = %q, want allow", rule.Effect)
	}
}

func TestMatchNothing(t *testing.T) {
	store, err := NewStore([]Rule{
		{ID: "health", Method: "GET", Path: "/healthz", Effect: "allow"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Snapshot().Match("GET", "/nope"); ok {
		t.Fatal("did not expect a match for GET /nope")
	}
}

func TestLoadDirStartsAtVersionOne(t *testing.T) {
	dir := t.TempDir()
	writePolicy(t, dir, "routes.json", `{"rules":[{"id":"health","method":"GET","path":"/healthz","effect":"allow"}]}`)

	store, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Version(); got != 1 {
		t.Fatalf("Version = %d, want 1", got)
	}
	if _, ok := store.Snapshot().Match("GET", "/healthz"); !ok {
		t.Fatal("expected the loaded rule to match")
	}
}

func TestReloadAdvancesVersion(t *testing.T) {
	dir := t.TempDir()
	writePolicy(t, dir, "routes.json", `{"rules":[{"id":"health","method":"GET","path":"/healthz","effect":"allow"}]}`)

	store, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if got := store.Version(); got != 2 {
		t.Fatalf("Version after reload = %d, want 2", got)
	}
}

func writePolicy(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
