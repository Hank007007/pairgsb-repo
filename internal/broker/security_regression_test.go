package broker

import (
	"crypto/x509"
	"net/url"
	"testing"
	"time"

	"credlease-vend/internal/policy"
)

func TestIssueCapsRequestedTTLToRoleMaximum(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", 4*time.Hour))

	lease, err := f.broker.Issue(f.identity(), Request{
		Role:   "db-readonly",
		TTL:    12 * time.Hour,
		TTLSet: true,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if lease.TTL != 4*time.Hour {
		t.Fatalf("TTL = %s, want 4h", lease.TTL)
	}
	if got := lease.ExpiresAt.Sub(lease.IssuedAt); got != 4*time.Hour {
		t.Fatalf("lease lifetime = %s, want 4h", got)
	}
}

func TestRenewUsesCurrentPolicyMaximum(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", 4*time.Hour))

	lease, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly"})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if lease.TTL != 4*time.Hour {
		t.Fatalf("issued TTL = %s, want 4h", lease.TTL)
	}

	tightened := testRole("db-readonly", 90*time.Minute)
	tightened.Revision = "r-tightened"
	f.policies.Set(policy.NewSnapshot(tightened))

	f.now = f.now.Add(10 * time.Minute)
	renewed, err := f.broker.Renew(lease.ID, RenewRequest{})
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}
	if renewed.TTL != 90*time.Minute {
		t.Fatalf("renewed TTL = %s, want 90m", renewed.TTL)
	}
	if got := renewed.ExpiresAt.Sub(f.now); got != 90*time.Minute {
		t.Fatalf("renewed lifetime = %s, want 90m", got)
	}
}

func TestRevokeDropsCredentialAndNextIssueCreatesFreshOne(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", time.Hour))

	lease, err := f.broker.Issue(f.identity(), Request{
		Role:   "db-readonly",
		TTL:    10 * time.Minute,
		TTLSet: true,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	oldCredentialID := lease.CredentialID
	oldUsername := lease.Username
	oldPassword := lease.Password

	if err := f.broker.Revoke(lease.ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if f.adapter.Has(oldCredentialID) {
		t.Fatal("adapter still holds the revoked credential")
	}
	if got := f.adapter.Dropped(); len(got) != 1 || got[0] != oldCredentialID {
		t.Fatalf("adapter dropped = %v, want [%s]", got, oldCredentialID)
	}
	if f.cache.Len() != 0 {
		t.Fatalf("cache Len = %d, want 0 after revoke", f.cache.Len())
	}

	fresh, err := f.broker.Issue(f.identity(), Request{
		Role:   "db-readonly",
		TTL:    10 * time.Minute,
		TTLSet: true,
	})
	if err != nil {
		t.Fatalf("Issue after revoke: %v", err)
	}
	if fresh.CredentialID == oldCredentialID || fresh.Username == oldUsername || fresh.Password == oldPassword {
		t.Fatalf("new lease reused revoked credential: %+v", fresh)
	}
	if got := f.adapter.Created(); len(got) != 2 {
		t.Fatalf("adapter created %d credentials, want 2", len(got))
	}
}

func TestAuthorizationRequiresExactWorkloadIdentity(t *testing.T) {
	role := testRole("db-readonly", time.Hour)
	role.AllowedWorkloads = []string{"db-readonly@ns"}
	f := newFixture(t, role)

	for _, identity := range []string{"db-readonly@ns-x", "db-readonly@ns.x", "db-readonly@n"} {
		_, err := f.broker.Issue(Identity{Workload: identity}, Request{
			Role:   "db-readonly",
			TTL:    time.Minute,
			TTLSet: true,
		})
		if err != ErrNotAuthorized {
			t.Fatalf("Issue(%q) err = %v, want ErrNotAuthorized", identity, err)
		}
	}
}

func TestAuthorizationWildcardAllowsRecognizedIdentity(t *testing.T) {
	role := testRole("db-readonly", time.Hour)
	role.AllowedWorkloads = []string{"*"}
	f := newFixture(t, role)

	if _, err := f.broker.Issue(Identity{Workload: "anything@somewhere"}, Request{
		Role:   "db-readonly",
		TTL:    time.Minute,
		TTLSet: true,
	}); err != nil {
		t.Fatalf("Issue with wildcard: %v", err)
	}
}

func TestIdentityFromCertPrefersSPIFFEURISAN(t *testing.T) {
	spiffe, err := url.Parse("spiffe://prod/db/db-readonly@ns")
	if err != nil {
		t.Fatalf("parse URI: %v", err)
	}
	cert := &x509.Certificate{
		URIs:     []*url.URL{spiffe},
		DNSNames: []string{"other.ns"},
	}
	id, err := IdentityFromCert(cert)
	if err != nil {
		t.Fatalf("IdentityFromCert: %v", err)
	}
	if id.Workload != "db-readonly@ns" {
		t.Fatalf("Workload = %q, want db-readonly@ns", id.Workload)
	}
	if id.Source != "uri-san" {
		t.Fatalf("Source = %q, want uri-san", id.Source)
	}
	if id.SPIFFE != spiffe.String() {
		t.Fatalf("SPIFFE = %q, want %q", id.SPIFFE, spiffe.String())
	}
}

func TestIdentityFromCertURIWithoutDNS(t *testing.T) {
	spiffe, err := url.Parse("spiffe://prod/db/readonly/path/db-readonly@ns")
	if err != nil {
		t.Fatalf("parse URI: %v", err)
	}
	id, err := IdentityFromCert(&x509.Certificate{URIs: []*url.URL{spiffe}})
	if err != nil {
		t.Fatalf("IdentityFromCert: %v", err)
	}
	if id.Workload != "db-readonly@ns" {
		t.Fatalf("Workload = %q, want last URI path segment", id.Workload)
	}
}

func TestIdentityFromCertRejectsUnusableURIWithoutDNSFallback(t *testing.T) {
	unusable, err := url.Parse("spiffe://prod/db/not-an-workload")
	if err != nil {
		t.Fatalf("parse URI: %v", err)
	}
	cert := &x509.Certificate{
		URIs:     []*url.URL{unusable},
		DNSNames: []string{"db-readonly.ns"},
	}
	if _, err := IdentityFromCert(cert); err != ErrNoIdentity {
		t.Fatalf("IdentityFromCert err = %v, want ErrNoIdentity", err)
	}
}

func TestIdentityFromCertUsesFirstValidDNSSAN(t *testing.T) {
	cert := &x509.Certificate{DNSNames: []string{"not-an-identity", "db-readonly.ns"}}
	id, err := IdentityFromCert(cert)
	if err != nil {
		t.Fatalf("IdentityFromCert: %v", err)
	}
	if id.Workload != "db-readonly@ns" {
		t.Fatalf("Workload = %q, want db-readonly@ns", id.Workload)
	}
}
