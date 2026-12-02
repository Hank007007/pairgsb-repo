package store

import (
	"testing"
	"time"
)

func TestCacheSeparatesPolicyRevisions(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewCache()
	c.SetClock(func() time.Time { return now })

	r1Cred := Credential{ID: "r1-cred", Username: "r1-user", Password: "r1-pass", Created: now, TTL: time.Hour}
	r2Cred := Credential{ID: "r2-cred", Username: "r2-user", Password: "r2-pass", Created: now, TTL: time.Hour}
	c.Put("db-readonly", "primary", "r1", time.Hour, r1Cred)
	c.Put("db-readonly", "primary", "r2", time.Hour, r2Cred)

	if got := c.Len(); got != 2 {
		t.Fatalf("Len = %d, want 2 independent revision entries", got)
	}
	if got, ok := c.Lookup("db-readonly", "primary", "r1", time.Hour); !ok || got.ID != r1Cred.ID {
		t.Fatalf("r1 Lookup = %+v, %v, want %+v", got, ok, r1Cred)
	}
	if got, ok := c.Lookup("db-readonly", "primary", "r2", time.Hour); !ok || got.ID != r2Cred.ID {
		t.Fatalf("r2 Lookup = %+v, %v, want %+v", got, ok, r2Cred)
	}
	if _, ok := c.Lookup("db-readonly", "primary", "r3", time.Hour); ok {
		t.Fatal("Lookup hit a credential from a different revision")
	}
}

func TestCacheSeparatesTTLsWithinRevision(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewCache()
	c.SetClock(func() time.Time { return now })

	short := Credential{ID: "short", Created: now, TTL: 10 * time.Minute}
	long := Credential{ID: "long", Created: now, TTL: time.Hour}
	c.Put("db-readonly", "primary", "r1", 10*time.Minute, short)
	c.Put("db-readonly", "primary", "r1", time.Hour, long)

	if got, ok := c.Lookup("db-readonly", "primary", "r1", 10*time.Minute); !ok || got.ID != short.ID {
		t.Fatalf("short TTL Lookup = %+v, %v", got, ok)
	}
	if got, ok := c.Lookup("db-readonly", "primary", "r1", time.Hour); !ok || got.ID != long.ID {
		t.Fatalf("long TTL Lookup = %+v, %v", got, ok)
	}
}
