package scan

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile creates dir/name with the given content.
func writeFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestWalkFindsGoSourceAndSkipsExcluded(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", []byte("package main\n"))
	writeFile(t, dir, "nested/util.go", []byte("package nested\n"))
	writeFile(t, dir, "vendor/lib/lib.go", []byte("package lib\n"))
	writeFile(t, dir, "node_modules/pkg/index.js", []byte("export {}\n"))

	opts := DefaultOptions(dir)
	refs, err := Walk(opts)
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]bool)
	for _, r := range refs {
		got[r.Path] = true
	}
	if !got["main.go"] || !got["nested/util.go"] {
		t.Errorf("missing expected files: %v", got)
	}
	if got["vendor/lib/lib.go"] || got["node_modules/pkg/index.js"] {
		t.Errorf("excluded directories were walked: %v", got)
	}
}

func TestWalkSkipsBinaryFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "bin.js", []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08})
	writeFile(t, dir, "text.js", []byte("const x = 1;\n"))

	refs, err := Walk(DefaultOptions(dir))
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]bool)
	for _, r := range refs {
		got[r.Path] = true
	}
	if got["bin.js"] {
		t.Error("binary file should not be scanned")
	}
	if !got["text.js"] {
		t.Error("text file should be scanned")
	}
}

func TestRunReadsSmallFileVerbatim(t *testing.T) {
	dir := t.TempDir()
	content := []byte("line one\nline two\n")
	path := writeFile(t, dir, "a.txt", content)

	opts := DefaultOptions(dir)
	results, err := Run([]FileRef{{Path: "a.txt", Abs: path}}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if string(results[0].Data) != string(content) {
		t.Errorf("data = %q, want %q", results[0].Data, content)
	}
}
