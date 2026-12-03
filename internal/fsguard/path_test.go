package fsguard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsWithinRootUnderRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	if err := os.MkdirAll(filepath.Join(root, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if !IsWithinRoot(root, filepath.Join(root, "nested", "app.conf")) {
		t.Fatalf("expected %q to be under %q", filepath.Join(root, "nested", "app.conf"), root)
	}
}

func TestCheckPathAcceptsChild(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "app.conf")
	got, err := CheckPath(root, p)
	if err != nil {
		t.Fatalf("CheckPath: %v", err)
	}
	if got != p {
		t.Fatalf("CheckPath = %q, want %q", got, p)
	}
}
