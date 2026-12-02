package acl

import "testing"

// Baseline coverage for direct entry lookups and the permission helpers.
func TestPermStringRoundTrip(t *testing.T) {
	for _, p := range []Perm{0, Read, Write, Exec, Read | Write | Exec} {
		got, err := ParsePerm(p.String())
		if err != nil {
			t.Fatalf("ParsePerm(%q): %v", p.String(), err)
		}
		if got != p {
			t.Fatalf("round trip %v -> %q -> %v", p, p.String(), got)
		}
	}
}

func TestParseRejectsBadPerm(t *testing.T) {
	if _, err := ParsePerm("rw"); err == nil {
		t.Fatal("expected error for a two-character permission")
	}
	if _, err := ParsePerm("rwz"); err == nil {
		t.Fatal("expected error for an unknown permission character")
	}
}
