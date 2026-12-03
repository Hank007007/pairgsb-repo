package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"foldlatch.example/ident/internal/store"
)

func TestBackfillKeepsCurrentKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "accounts.json")

	st := store.New()
	st.SetPath(path)
	if err := st.Put(&store.Account{
		Key:    "alice@accounts.foldlatch.test",
		Local:  "alice",
		Domain: "accounts.foldlatch.test",
		Handle: "alice",
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := st.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	var out bytes.Buffer
	if err := run(path, &out); err != nil {
		t.Fatalf("backfill: %v", err)
	}

	reloaded, err := store.LoadFile(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	keys := reloaded.Keys()
	if len(keys) != 1 || keys[0] != "alice@accounts.foldlatch.test" {
		t.Fatalf("keys = %v, want [alice@accounts.foldlatch.test]", keys)
	}
}

func TestBackfillMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "accounts.json")

	var out bytes.Buffer
	if err := run(path, &out); err != nil {
		t.Fatalf("backfill: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected index file to be created: %v", err)
	}
}
