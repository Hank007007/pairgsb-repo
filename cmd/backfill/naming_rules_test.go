package main

import (
	"bytes"
	"strings"
	"testing"

	"foldlatch.example/ident/internal/naming"
	"foldlatch.example/ident/internal/store"
)

func TestBackfillRewritesToSharedKey(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/accounts.json"

	raw := "\uff21\uff2c\uff29\uff23\uff25"   // full-width ＡＬＩＣＥ
	stale := "\uff41\uff4c\uff49\uff43\uff45" // old lowercased full-width key
	st := store.New()
	st.SetPath(path)
	if err := st.Put(&store.Account{
		Key:    stale + "@" + naming.AccountDomain,
		Local:  raw,
		Domain: naming.AccountDomain,
		Handle: raw,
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
	if !strings.Contains(out.String(), "1 keys rewritten") {
		t.Errorf("output = %q, want 1 keys rewritten", out.String())
	}

	reloaded, err := store.LoadFile(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	want := "alice@" + naming.AccountDomain
	keys := reloaded.Keys()
	if len(keys) != 1 || keys[0] != want {
		t.Fatalf("keys = %v, want [%s]", keys, want)
	}

	out.Reset()
	if err := run(path, &out); err != nil {
		t.Fatalf("second backfill: %v", err)
	}
	if !strings.Contains(out.String(), "0 keys rewritten") {
		t.Errorf("second output = %q, want 0 keys rewritten", out.String())
	}
}
