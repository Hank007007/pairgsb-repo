package keys

import (
	"errors"
	"testing"

	"claimthaw/internal/envelope"
)

func TestResolveSingleIssuer(t *testing.T) {
	r := New()
	k1 := envelope.Key{Issuer: "acme", KID: "v1", Alg: "HS256", Secret: []byte("one")}
	k2 := envelope.Key{Issuer: "acme", KID: "v2", Alg: "HS256", Secret: []byte("two")}
	if err := r.Add(k1); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := r.Add(k2); err != nil {
		t.Fatalf("Add: %v", err)
	}
	got, err := r.Resolve("acme", "v2")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.KID != "v2" || string(got.Secret) != "two" {
		t.Fatalf("got %+v", got)
	}
}

func TestResolveMissing(t *testing.T) {
	r := New()
	if err := r.Add(envelope.Key{Issuer: "acme", KID: "v1", Secret: []byte("one")}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, err := r.Resolve("acme", "nope"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("got %v, want ErrKeyNotFound", err)
	}
}

func TestAddRejectsDuplicate(t *testing.T) {
	r := New()
	k := envelope.Key{Issuer: "acme", KID: "v1", Secret: []byte("one")}
	if err := r.Add(k); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := r.Add(k); !errors.Is(err, ErrDuplicateKey) {
		t.Fatalf("got %v, want ErrDuplicateKey", err)
	}
}

func TestAddRejectsIncompleteKey(t *testing.T) {
	r := New()
	if err := r.Add(envelope.Key{KID: "v1"}); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("got %v, want ErrInvalidKey", err)
	}
}
