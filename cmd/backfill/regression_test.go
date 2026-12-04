package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"foldlatch.example/ident/internal/naming"
	"foldlatch.example/ident/internal/store"
)

func TestBackfillUsesSharedLookupKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "accounts.json")

	domain := naming.AccountDomain
	oldKey := "\uFF41\uFF4C\uFF49\uFF43\uFF45@" + domain
	st := store.New()
	st.SetPath(path)
	if err := st.Put(&store.Account{
		Key:    oldKey,
		Local:  "\uFF21\uFF2C\uFF29\uFF23\uFF25",
		Domain: domain,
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

	wantKey := naming.LookupKey("\uFF21\uFF2C\uFF29\uFF23\uFF25", domain)
	reloaded, err := store.LoadFile(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	keys := reloaded.Keys()
	if len(keys) != 1 || keys[0] != wantKey {
		t.Fatalf("keys = %v, want [%s]", keys, wantKey)
	}

	out.Reset()
	if err := run(path, &out); err != nil {
		t.Fatalf("second backfill: %v", err)
	}
	if !strings.Contains(out.String(), "0 keys rewritten") {
		t.Fatalf("second run output = %q, want 0 keys rewritten", out.String())
	}
}

func TestBackfillDerivesIdentityFromOldKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "accounts.json")

	oldKey := "\uFF41\uFF4C\uFF49\uFF43\uFF45@" + naming.AccountDomain
	st := store.New()
	st.SetPath(path)
	if err := st.Put(&store.Account{Key: oldKey}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := st.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	var out bytes.Buffer
	if err := run(path, &out); err != nil {
		t.Fatalf("backfill: %v", err)
	}

	wantKey := naming.LookupKey("alice", naming.AccountDomain)
	reloaded, err := store.LoadFile(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	keys := reloaded.Keys()
	if len(keys) != 1 || keys[0] != wantKey {
		t.Fatalf("keys = %v, want [%s]", keys, wantKey)
	}
}
