package store

import "testing"

func TestRevokeKeepsRecordAndInvalidatesCache(t *testing.T) {
	ix := New()
	ix.Put(Record{Tenant: "acme", Env: "prod", ID: "abcdefgh"})

	if _, ok := ix.Lookup("prod", "abcdefgh"); !ok {
		t.Fatalf("record not found before revoke")
	}

	ix.Revoke("prod", "abcdefgh")

	r, ok := ix.Lookup("prod", "abcdefgh")
	if !ok {
		t.Fatalf("revoked record must stay in the index")
	}
	if !r.Revoked {
		t.Fatalf("record not marked revoked")
	}
	if ix.Epoch("acme") == 0 {
		t.Fatalf("tenant epoch not bumped")
	}

	ix.Revoke("prod", "abcdefgh")
	if got := ix.Epoch("acme"); got != 1 {
		t.Fatalf("repeated revoke bumped epoch again: %d", got)
	}
}

func TestCacheServesFreshRecordAfterRevoke(t *testing.T) {
	ix := New()
	ix.Put(Record{Tenant: "acme", Env: "prod", ID: "abcdefgh"})

	cached, ok := ix.Lookup("prod", "abcdefgh")
	if !ok || cached.Revoked {
		t.Fatalf("expected a live cached record")
	}

	ix.Revoke("prod", "abcdefgh")

	got, ok := ix.Lookup("prod", "abcdefgh")
	if !ok {
		t.Fatalf("record vanished after revoke")
	}
	if !got.Revoked {
		t.Fatalf("stale non-revoked record served from cache")
	}
}
