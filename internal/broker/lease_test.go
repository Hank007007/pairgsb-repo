package broker

import (
	"crypto/x509"
	"testing"
	"time"

	"credlease-vend/internal/policy"
	"credlease-vend/internal/store"
)

// fixture wires a broker over one primary adapter with a settable clock.
type fixture struct {
	broker   *Broker
	policies *policy.Store
	cache    *store.Cache
	adapter  *store.StubAdapter
	now      time.Time
}

func newFixture(t *testing.T, role *policy.Role) *fixture {
	t.Helper()
	f := &fixture{
		policies: policy.NewStore(),
		cache:    store.NewCache(),
		adapter:  store.NewStubAdapter("primary"),
		now:      time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	registry := store.NewRegistry()
	registry.Register(f.adapter)
	f.policies.Set(policy.NewSnapshot(role))
	f.broker = New(f.policies, registry, f.cache)
	f.broker.SetClock(func() time.Time { return f.now })
	f.cache.SetClock(func() time.Time { return f.now })
	return f
}

func (f *fixture) identity() Identity {
	return Identity{Workload: "db-readonly@ns", Source: "dns-san"}
}

func testRole(name string, maxTTL time.Duration) *policy.Role {
	return &policy.Role{
		Name:             name,
		Backend:          "primary",
		AllowedWorkloads: []string{"db-readonly@ns"},
		MaxTTL:           maxTTL,
		AllowRenew:       true,
		Revision:         "r-test",
	}
}

func TestIssueReturnsWorkingLease(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", 4*time.Hour))

	lease, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly", TTL: 30 * time.Minute, TTLSet: true})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if lease.Username == "" || lease.Password == "" {
		t.Fatal("lease is missing credentials")
	}
	if lease.ExpiresAt.Sub(lease.IssuedAt) != 30*time.Minute {
		t.Fatalf("lease lifetime = %s, want 30m", lease.ExpiresAt.Sub(lease.IssuedAt))
	}
	if got := f.adapter.Created(); len(got) != 1 {
		t.Fatalf("adapter created %d credentials, want 1", len(got))
	}
}

func TestIssueUsesRoleMaximumWhenTTLOmitted(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", 4*time.Hour))

	lease, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly"})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if lease.ExpiresAt.Sub(lease.IssuedAt) != 4*time.Hour {
		t.Fatalf("lease lifetime = %s, want 4h", lease.ExpiresAt.Sub(lease.IssuedAt))
	}
}

func TestIssueRejectsUnknownRole(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", time.Hour))
	if _, err := f.broker.Issue(f.identity(), Request{Role: "nope", TTL: time.Minute, TTLSet: true}); err != ErrRoleNotFound {
		t.Fatalf("Issue err = %v, want ErrRoleNotFound", err)
	}
}

func TestIssueHonoursPerIdentityLimit(t *testing.T) {
	role := testRole("db-readonly", time.Hour)
	role.MaxLeasesPerIdentity = 1
	f := newFixture(t, role)

	if _, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly", TTL: 10 * time.Minute, TTLSet: true}); err != nil {
		t.Fatalf("first Issue: %v", err)
	}
	if _, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly", TTL: 20 * time.Minute, TTLSet: true}); err != ErrQuotaExceeded {
		t.Fatalf("second Issue err = %v, want ErrQuotaExceeded", err)
	}
}

func TestRenewExtendsLease(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", 4*time.Hour))

	lease, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly", TTL: 30 * time.Minute, TTLSet: true})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	f.now = f.now.Add(10 * time.Minute)
	renewed, err := f.broker.Renew(lease.ID, RenewRequest{TTL: 30 * time.Minute, TTLSet: true})
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}
	if renewed.ExpiresAt.Sub(f.now) != 30*time.Minute {
		t.Fatalf("renewed lifetime = %s, want 30m", renewed.ExpiresAt.Sub(f.now))
	}
	if got := f.adapter.Extended(); len(got) != 1 || got[0] != lease.CredentialID {
		t.Fatalf("adapter extensions = %v, want [%s]", got, lease.CredentialID)
	}
}

func TestRenewRejectsDisabledRole(t *testing.T) {
	role := testRole("db-readonly", time.Hour)
	role.AllowRenew = false
	f := newFixture(t, role)

	lease, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly", TTL: 10 * time.Minute, TTLSet: true})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if _, err := f.broker.Renew(lease.ID, RenewRequest{}); err != ErrRenewDisabled {
		t.Fatalf("Renew err = %v, want ErrRenewDisabled", err)
	}
}

func TestRevokeRemovesLease(t *testing.T) {
	f := newFixture(t, testRole("db-readonly", time.Hour))

	lease, err := f.broker.Issue(f.identity(), Request{Role: "db-readonly", TTL: 10 * time.Minute, TTLSet: true})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if err := f.broker.Revoke(lease.ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if _, err := f.broker.Renew(lease.ID, RenewRequest{}); err != ErrLeaseNotFound {
		t.Fatalf("Renew after revoke err = %v, want ErrLeaseNotFound", err)
	}
	if err := f.broker.Revoke(lease.ID); err != ErrLeaseNotFound {
		t.Fatalf("second Revoke err = %v, want ErrLeaseNotFound", err)
	}
}

func TestIdentityFromCertDNS(t *testing.T) {
	cert := &x509.Certificate{DNSNames: []string{"db-readonly.ns"}}
	id, err := IdentityFromCert(cert)
	if err != nil {
		t.Fatalf("IdentityFromCert: %v", err)
	}
	if id.Workload != "db-readonly@ns" {
		t.Fatalf("Workload = %q, want db-readonly@ns", id.Workload)
	}
	if id.Source != "dns-san" {
		t.Fatalf("Source = %q, want dns-san", id.Source)
	}
}

func TestIdentityFromCertNoSANs(t *testing.T) {
	if _, err := IdentityFromCert(&x509.Certificate{}); err != ErrNoIdentity {
		t.Fatalf("IdentityFromCert err = %v, want ErrNoIdentity", err)
	}
}
