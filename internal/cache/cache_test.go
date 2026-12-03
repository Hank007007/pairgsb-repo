package cache

import (
	"testing"

	"dollarveil/internal/filter"
)

func canonical(t *testing.T, src string) *filter.Value {
	t.Helper()
	v, err := filter.DecodeFilter([]byte(src))
	if err != nil {
		t.Fatalf("DecodeFilter(%q): %v", src, err)
	}
	return filter.Canonical(v)
}

func TestKeyStableAcrossKeyOrder(t *testing.T) {
	a := Key("users", canonical(t, `{"a":1,"b":2}`))
	b := Key("users", canonical(t, `{"b":2,"a":1}`))
	if a != b {
		t.Fatalf("keys differ for reordered filter: %s vs %s", a, b)
	}
}

func TestKeyDiffersByCollection(t *testing.T) {
	f := canonical(t, `{"status":"active"}`)
	if Key("users", f) == Key("orders", f) {
		t.Fatal("keys collide across collections")
	}
}

func TestKeyDiffersByFilter(t *testing.T) {
	a := Key("users", canonical(t, `{"status":"active"}`))
	b := Key("users", canonical(t, `{"status":"blocked"}`))
	if a == b {
		t.Fatalf("keys collide for different filters: %s", a)
	}
}

func TestStoreGetPut(t *testing.T) {
	s := NewStore()
	if _, ok := s.Get("k"); ok {
		t.Fatal("empty store reported a hit")
	}
	s.Put("k", "Q")
	got, ok := s.Get("k")
	if !ok || got != "Q" {
		t.Fatalf("Get = %q, %v; want Q, true", got, ok)
	}
	if s.Len() != 1 {
		t.Fatalf("Len = %d, want 1", s.Len())
	}
}
