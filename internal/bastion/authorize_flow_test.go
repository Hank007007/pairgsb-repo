package bastion

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"testing"
	"time"

	"gatepost/internal/ca"
	"gatepost/internal/role"
)

type harness struct {
	ca     *ca.Authority
	table  *role.Table
	trust  *ca.TrustStore
	revoke *RevokedSet
	bast   *Bastion
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	a, err := ca.New(2 * time.Hour)
	if err != nil {
		t.Fatalf("new ca: %v", err)
	}
	table := role.NewTable(map[string]role.Role{
		"developer": {
			PrincipalTemplates: []string{"{user}", "team-{group}"},
			AllowedHosts:       []string{"dev-*:22"},
			MaxTTL:             "1h",
			AllowPTY:           true,
			SourceCIDRs:        []string{"10.20.0.0/16"},
		},
	})
	trust := ca.NewTrustStore(a.PublicKey())
	rev := NewRevokedSet()
	index := NewCertificateIndex()
	b := New(Options{Roles: table, Trust: trust, Revoked: rev, Index: index})
	return &harness{ca: a, table: table, trust: trust, revoke: rev, bast: b}
}

func (h *harness) issue(t *testing.T, user, group, host string, now time.Time) *ca.SignedCert {
	t.Helper()
	r, ok := h.table.Get("developer")
	if !ok {
		t.Fatalf("role developer missing")
	}
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("user key: %v", err)
	}
	signed, err := h.ca.SignUserCert(ca.SignRequest{
		User:      user,
		Groups:    []string{group},
		RoleName:  "developer",
		Role:      r,
		PublicKey: pub,
		TTL:       10 * time.Minute,
		Now:       now,
	})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signed
}

func TestAuthorizeAllowsPermittedHost(t *testing.T) {
	h := newHarness(t)
	now := time.Now()
	signed := h.issue(t, "alice", "payments", "dev-db", now)

	res := h.bast.Authorize(Request{
		Certificate: signed.Wire,
		Host:        "dev-db",
		SourceIP:    net.ParseIP("10.20.1.5"),
		Now:         now,
	})
	if !res.Allowed {
		t.Fatalf("expected access to be allowed, got %q", res.Reason)
	}
	if res.Role != "developer" {
		t.Fatalf("role = %q, want developer", res.Role)
	}
	if res.Serial != signed.Serial {
		t.Fatalf("serial = %d, want %d", res.Serial, signed.Serial)
	}
}

func TestAuthorizeRejectsExpiredCertificate(t *testing.T) {
	h := newHarness(t)
	issuedAt := time.Now().Add(-2 * time.Hour)
	signed := h.issue(t, "alice", "payments", "dev-db", issuedAt)

	res := h.bast.Authorize(Request{
		Certificate: signed.Wire,
		Host:        "dev-db",
		SourceIP:    net.ParseIP("10.20.1.5"),
		Now:         time.Now(),
	})
	if res.Allowed {
		t.Fatalf("expired certificate was accepted")
	}
}

func TestHostAllowedConfiguredHost(t *testing.T) {
	patterns := []string{"dev-db", "dev-cache"}
	if !hostAllowed("dev-db", patterns) {
		t.Fatalf("dev-db should match a pattern that names it")
	}
	if !hostAllowed("dev-cache", patterns) {
		t.Fatalf("dev-cache should match a pattern that names it")
	}
}
