package approval

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"
)

func testKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestSignAndVerify(t *testing.T) {
	pub, priv := testKey(t)
	r := NewRoster()
	r.Add("alice", pub)

	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	a := Sign(Approval{
		Approver:     "alice",
		RequestID:    "req-1",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now,
	}, priv)

	if err := r.VerifyApproval(a, now); err != nil {
		t.Fatalf("VerifyApproval() = %v; want nil", err)
	}
}

func TestVerifyRejectsTamperedSignature(t *testing.T) {
	pub, priv := testKey(t)
	r := NewRoster()
	r.Add("alice", pub)

	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	a := Sign(Approval{
		Approver:     "alice",
		RequestID:    "req-1",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now,
	}, priv)
	a.RequestID = "req-2"

	if err := r.VerifyApproval(a, now); err == nil {
		t.Fatal("expected tampered approval to be rejected")
	}
}

func TestVerifyRejectsUnknownApprover(t *testing.T) {
	_, priv := testKey(t)
	r := NewRoster()
	now := time.Now()
	a := Sign(Approval{
		Approver:     "mallory",
		RequestID:    "req-1",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now,
	}, priv)
	if err := r.VerifyApproval(a, now); err != ErrUnknownApprover {
		t.Fatalf("VerifyApproval() = %v; want %v", err, ErrUnknownApprover)
	}
}

func TestBindCredentialDistinguishesVersions(t *testing.T) {
	if bindCredential("db-root", 1) == bindCredential("db-root", 2) {
		t.Fatal("versions of the same credential must bind differently")
	}
	if bindCredential("db-root", 1) == bindCredential("db-other", 1) {
		t.Fatal("different credentials must bind differently")
	}
	if got, want := bindCredential("db-root", 3), "db-root#3"; got != want {
		t.Fatalf("bindCredential() = %q; want %q", got, want)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	_, priv := testKey(t)
	a := Sign(Approval{
		Approver:     "alice",
		RequestID:    "req-1",
		CredentialID: "db-root",
		Version:      4,
		IssuedAt:     time.Now().UTC(),
	}, priv)
	tok, err := Encode(a)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(tok)
	if err != nil {
		t.Fatal(err)
	}
	if got.Approver != a.Approver || got.RequestID != a.RequestID ||
		got.CredentialID != a.CredentialID || got.Version != a.Version {
		t.Fatalf("round trip mismatch: got %+v want %+v", got, a)
	}
}

func TestDecodeRejectsMalformed(t *testing.T) {
	cases := []string{
		"not-base64!!",
		base64Of(t, `{"approver":"alice"}`),
		base64Of(t, `{"approver":"alice","request_id":"r","credential_id":"c","version":0}`),
	}
	for _, c := range cases {
		if _, err := Decode(c); err == nil {
			t.Fatalf("Decode(%q) = nil error; want failure", c)
		}
	}
}
