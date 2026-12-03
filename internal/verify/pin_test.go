package verify

import (
	"crypto/tls"
	"crypto/x509"
	"testing"
	"time"

	"leafcustody/internal/ca"
)

func issueFor(t *testing.T, authority *ca.CA, name string) *tls.Certificate {
	t.Helper()
	leaf, err := authority.Issue(ca.NewWhitelist("*."+name), ca.Identity{DNSNames: []string{"api." + name}, TTL: time.Hour})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return leaf
}

func TestFingerprintIsStable(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	leaf := issueFor(t, authority, "corp.internal")

	first, err := Fingerprint(leaf.Leaf)
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	second, err := Fingerprint(leaf.Leaf)
	if err != nil {
		t.Fatalf("Fingerprint again: %v", err)
	}
	if first != second {
		t.Fatalf("fingerprint is not stable: %q != %q", first, second)
	}
	if len(first) != 64 {
		t.Fatalf("fingerprint length = %d, want 64 hex characters", len(first))
	}
}

func TestVerifyPeerAcceptsKnownPin(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	leaf := issueFor(t, authority, "corp.internal")
	pins := PinsFor(authority.Certificate(), leaf.Leaf)

	chain := []*x509.Certificate{leaf.Leaf, authority.Certificate()}
	if err := pins.VerifyPeer(chain, authority.CertPool()); err != nil {
		t.Fatalf("VerifyPeer rejected a pinned peer: %v", err)
	}
}

func TestVerifyPeerRejectsUnknownCA(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	rogue, err := ca.NewCA("leafcustody rogue CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	leaf := issueFor(t, rogue, "corp.internal")
	pins := PinsFor(authority.Certificate(), issueFor(t, authority, "corp.internal").Leaf)

	if err := pins.VerifyPeer([]*x509.Certificate{leaf.Leaf, rogue.Certificate()}, authority.CertPool()); err == nil {
		t.Fatal("VerifyPeer accepted a chain from an untrusted CA")
	}
}
