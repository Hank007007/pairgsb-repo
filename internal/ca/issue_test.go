package ca

import (
	"crypto/x509"
	"testing"
	"time"
)

func newTestCA(t *testing.T) *CA {
	t.Helper()
	authority, err := NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	return authority
}

func TestIssueExactAndWildcardNames(t *testing.T) {
	authority := newTestCA(t)
	whitelist := NewWhitelist("payments.corp.internal", "*.corp.internal")

	cases := []string{"payments.corp.internal", "api.corp.internal"}
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			leaf, err := authority.Issue(whitelist, Identity{DNSNames: []string{name}, TTL: time.Hour})
			if err != nil {
				t.Fatalf("Issue(%q): %v", name, err)
			}
			if leaf.Leaf == nil {
				t.Fatal("issued certificate has no parsed leaf")
			}
			if len(leaf.Certificate) != 2 {
				t.Fatalf("certificate chain length = %d, want 2 (leaf + CA)", len(leaf.Certificate))
			}
			if leaf.Leaf.Subject.CommonName != name {
				t.Errorf("common name = %q, want %q", leaf.Leaf.Subject.CommonName, name)
			}
			if len(leaf.Leaf.DNSNames) != 1 || leaf.Leaf.DNSNames[0] != name {
				t.Errorf("SANs = %v, want [%s]", leaf.Leaf.DNSNames, name)
			}
		})
	}
}

func TestIssueChainVerifiesAgainstCA(t *testing.T) {
	authority := newTestCA(t)
	whitelist := NewWhitelist("*.corp.internal")

	leaf, err := authority.Issue(whitelist, Identity{DNSNames: []string{"api.corp.internal"}, TTL: time.Hour})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	opts := x509.VerifyOptions{
		Roots:     authority.CertPool(),
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}
	if _, err := leaf.Leaf.Verify(opts); err != nil {
		t.Fatalf("leaf chain does not verify against CA: %v", err)
	}
}

func TestIssueRejectsUnlistedName(t *testing.T) {
	authority := newTestCA(t)
	whitelist := NewWhitelist("*.corp.internal")

	if _, err := authority.Issue(whitelist, Identity{DNSNames: []string{"api.example.com"}}); err == nil {
		t.Fatal("Issue accepted a name outside the whitelist")
	}
}

func TestIssueHonoursRequestedTTL(t *testing.T) {
	authority := newTestCA(t)
	whitelist := NewWhitelist("*.corp.internal")

	leaf, err := authority.Issue(whitelist, Identity{DNSNames: []string{"api.corp.internal"}, TTL: 15 * time.Minute})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	lifetime := leaf.Leaf.NotAfter.Sub(leaf.Leaf.NotBefore)
	if lifetime < 15*time.Minute || lifetime > 16*time.Minute {
		t.Errorf("lifetime = %v, want approximately 15m", lifetime)
	}
}
