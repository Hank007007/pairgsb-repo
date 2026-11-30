package policy

import "testing"

func TestAllows(t *testing.T) {
	if !Allows([]string{"read:orders"}, nil, []string{"read:orders"}) {
		t.Fatalf("read:orders should be granted by read:orders")
	}
	if Allows([]string{"read:orders"}, nil, []string{"write:orders"}) {
		t.Fatalf("write:orders should not be granted by read:orders")
	}
}

func TestSegmentMatch(t *testing.T) {
	if !segmentMatch(nil, "read:orders", "read:orders") {
		t.Fatalf("identical scopes should match")
	}
	if segmentMatch(nil, "read:orders", "read:orders:admin") {
		t.Fatalf("a two segment grant is not a three segment grant")
	}
	if segmentMatch(nil, "read", "read:orders") {
		t.Fatalf("a one segment grant is not a two segment grant")
	}
	if segmentMatch(nil, "read:orders:*", "read:orders:admin") {
		t.Fatalf("an unregistered wildcard should be inert")
	}
	if !segmentMatch([]string{"read:orders:*"}, "read:orders:*", "read:orders:admin") {
		t.Fatalf("a registered wildcard should cover nested scopes")
	}
}
