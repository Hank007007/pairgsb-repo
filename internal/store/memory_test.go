package store

import "testing"

func TestLookup(t *testing.T) {
	ix := New()
	ix.Put(Record{
		Tenant: "acme",
		Env:    "prod",
		ID:     "h7k2m9qz",
		Digest: "deadbeef",
		Scopes: []string{"read:orders"},
	})

	r, ok := ix.Lookup("prod", "h7k2m9qz")
	if !ok {
		t.Fatalf("record not found")
	}
	if r.Tenant != "acme" {
		t.Fatalf("tenant = %q", r.Tenant)
	}
	if _, ok := ix.Lookup("prod", "zzzzzzzz"); ok {
		t.Fatalf("unexpected record")
	}
}

func TestEpoch(t *testing.T) {
	ix := New()
	if got := ix.Epoch("acme"); got != 0 {
		t.Fatalf("fresh epoch = %d", got)
	}
	ix.Put(Record{Tenant: "acme", Env: "prod", ID: "h7k2m9qz"})
	ix.Revoke("prod", "h7k2m9qz")
	if ix.Epoch("acme") == 0 {
		t.Fatalf("epoch was not bumped by revoke")
	}
	if got := ix.Epoch("globex"); got != 0 {
		t.Fatalf("unrelated tenant epoch = %d", got)
	}
}
