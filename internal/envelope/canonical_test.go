package envelope

import (
	"bytes"
	"testing"
)

func TestCanonicalizeSortsMembers(t *testing.T) {
	a, err := Canonicalize([]byte(`{"kind":"order.created","id":"a","ts":1,"body":{"b":2,"a":1}}`))
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	b, err := Canonicalize([]byte(`{
		"body": { "a": 1, "b": 2 },
		"ts": 1,
		"id": "a",
		"kind": "order.created"
	}`))
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("canonical forms differ:\n a=%s\n b=%s", a, b)
	}
	want := `{"body":{"a":1,"b":2},"id":"a","kind":"order.created","ts":1}`
	if string(a) != want {
		t.Fatalf("canonical = %s, want %s", a, want)
	}
}

func TestCanonicalizeKeepsArrayOrder(t *testing.T) {
	got, err := Canonicalize([]byte(`{"list":[3,1,2]}`))
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	if string(got) != `{"list":[3,1,2]}` {
		t.Fatalf("canonical = %s", got)
	}
}

func TestCanonicalizeRejectsMalformed(t *testing.T) {
	if _, err := Canonicalize([]byte(`{"a":`)); err == nil {
		t.Fatal("Canonicalize accepted truncated input")
	}
}

func TestCanonicalDigestIsStable(t *testing.T) {
	x, err := CanonicalDigest([]byte(`{"id":"a","kind":"order.created","ts":1}`))
	if err != nil {
		t.Fatalf("CanonicalDigest: %v", err)
	}
	y, err := CanonicalDigest([]byte(`{"ts":1,"kind":"order.created","id":"a"}`))
	if err != nil {
		t.Fatalf("CanonicalDigest: %v", err)
	}
	if x != y {
		t.Fatalf("digests differ: %s vs %s", x, y)
	}
	if len(x) != 64 {
		t.Fatalf("digest length = %d, want 64", len(x))
	}
}
