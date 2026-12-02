package store

import (
	"testing"
	"time"
)

func TestCachePutLookupRemove(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewCache()
	c.SetClock(func() time.Time { return now })

	cred := Credential{ID: "c1", Username: "crl_u", Password: "pw", Created: now, TTL: time.Hour}
	c.Put("db-readonly", "primary", "r1", time.Hour, cred)

	got, ok := c.Lookup("db-readonly", "primary", "r1", time.Hour)
	if !ok {
		t.Fatal("Lookup missed a live credential")
	}
	if got.Username != "crl_u" || got.Password != "pw" {
		t.Fatalf("Lookup returned %+v, want the stored credential", got)
	}

	c.Remove("db-readonly", "primary", "r1", time.Hour)
	if _, ok := c.Lookup("db-readonly", "primary", "r1", time.Hour); ok {
		t.Fatal("Lookup hit after Remove")
	}
}

func TestCacheExpiresStaleEntries(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewCache()
	c.SetClock(func() time.Time { return now })

	cred := Credential{ID: "c1", Created: now, TTL: time.Minute}
	c.Put("role", "primary", "r1", time.Minute, cred)

	now = now.Add(2 * time.Minute)
	if _, ok := c.Lookup("role", "primary", "r1", time.Minute); ok {
		t.Fatal("Lookup hit an expired credential")
	}
	if c.Len() != 0 {
		t.Fatalf("Len = %d, want 0 after expiry", c.Len())
	}
}

func TestCacheRemoveCredential(t *testing.T) {
	now := time.Now().UTC()
	c := NewCache()
	c.SetClock(func() time.Time { return now })

	cred := Credential{ID: "c9", Created: now, TTL: time.Hour}
	c.Put("a", "primary", "r1", time.Hour, cred)
	c.Put("b", "primary", "r1", time.Hour, cred)
	c.RemoveCredential("c9")
	if c.Len() != 0 {
		t.Fatalf("Len = %d, want 0", c.Len())
	}
}

func TestReclaimCredential(t *testing.T) {
	a := NewStubAdapter("primary")
	cred, err := a.CreateCredential(CreateSpec{Role: "db-readonly", TTL: time.Hour})
	if err != nil {
		t.Fatalf("CreateCredential: %v", err)
	}
	c := NewCache()
	c.Put("db-readonly", "primary", "r1", time.Hour, cred)

	if err := ReclaimCredential(a, c, cred.ID); err != nil {
		t.Fatalf("ReclaimCredential: %v", err)
	}
	if a.Has(cred.ID) {
		t.Fatal("adapter still holds the credential")
	}
	if _, ok := c.Lookup("db-readonly", "primary", "r1", time.Hour); ok {
		t.Fatal("cache still serves the credential")
	}
}

func TestStubAdapterLifecycle(t *testing.T) {
	a := NewStubAdapter("primary")
	cred, err := a.CreateCredential(CreateSpec{Role: "db-readonly", TTL: time.Hour})
	if err != nil {
		t.Fatalf("CreateCredential: %v", err)
	}
	if !a.Has(cred.ID) {
		t.Fatal("adapter does not hold the new credential")
	}
	if err := a.ExtendCredential(cred.ID, 2*time.Hour); err != nil {
		t.Fatalf("ExtendCredential: %v", err)
	}
	if err := a.DropCredential(cred.ID); err != nil {
		t.Fatalf("DropCredential: %v", err)
	}
	if a.Has(cred.ID) {
		t.Fatal("adapter still holds a dropped credential")
	}
	if len(a.Created()) != 1 || len(a.Extended()) != 1 || len(a.Dropped()) != 1 {
		t.Fatalf("recorded calls = %d/%d/%d, want 1/1/1", len(a.Created()), len(a.Extended()), len(a.Dropped()))
	}
	if err := a.DropCredential("missing"); err == nil {
		t.Fatal("DropCredential(missing) = nil, want error")
	}
}
