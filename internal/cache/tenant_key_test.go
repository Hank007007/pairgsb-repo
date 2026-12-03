package cache

import (
	"strings"
	"testing"

	"dollarveil/internal/filter"
)

func mustCanonical(t *testing.T, src string) *filter.Value {
	t.Helper()
	v, err := filter.DecodeFilter([]byte(src))
	if err != nil {
		t.Fatalf("DecodeFilter(%q): %v", src, err)
	}
	return filter.Canonical(v)
}

func TestTenantKeyIncludesTenantAndCollection(t *testing.T) {
	c := mustCanonical(t, `{"status":"active"}`)

	acmeUsers := TenantKey("acme", "users", c)
	betaUsers := TenantKey("beta", "users", c)
	acmeOrders := TenantKey("acme", "orders", c)

	if acmeUsers == betaUsers {
		t.Fatalf("keys for different tenants collide: %s", acmeUsers)
	}
	if acmeUsers == acmeOrders {
		t.Fatalf("keys for different collections collide: %s", acmeUsers)
	}
	if !strings.HasPrefix(acmeUsers, "acme:") {
		t.Errorf("tenant key %q must start with the tenant id", acmeUsers)
	}
	if !strings.HasSuffix(acmeUsers, Key("users", c)) {
		t.Errorf("tenant key %q must embed the collection-scoped key %q", acmeUsers, Key("users", c))
	}

	// The collection-scoped Key contract used by the demo helper and the
	// existing tests stays stable and order-independent.
	if Key("users", c) != Key("users", mustCanonical(t, `{"status":"active"}`)) {
		t.Fatal("Key is not stable for the same canonical filter")
	}
	if Key("users", c) == Key("orders", c) {
		t.Fatal("collection-scoped keys collide across collections")
	}
}

func TestStoreKeepsTenantEntriesSeparate(t *testing.T) {
	store := NewStore()
	filterValue := mustCanonical(t, `{"a":1}`)
	keyA := TenantKey("tenant-a", "users", filterValue)
	keyB := TenantKey("tenant-b", "users", filterValue)

	store.Put(keyA, `tenant-a compiled query`)
	store.Put(keyB, `tenant-b compiled query`)

	gotA, ok := store.Get(keyA)
	if !ok || gotA != `tenant-a compiled query` {
		t.Fatalf("tenant A lookup = %q, %v", gotA, ok)
	}
	gotB, ok := store.Get(keyB)
	if !ok || gotB != `tenant-b compiled query` {
		t.Fatalf("tenant B lookup = %q, %v", gotB, ok)
	}
	if store.Len() != 2 {
		t.Fatalf("Len = %d, want 2 tenant-scoped entries", store.Len())
	}
}
