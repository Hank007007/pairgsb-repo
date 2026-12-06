package server

import (
	"testing"
	"time"
)

const adminPermitPolicy = `permit(principal, action, resource) when { principal.roles.contains("role=admin") };`

// INC-2231 through the full request path: the request immediately after a
// revocation is denied, and the result labels no longer contain the revoked
// label. No re-login is needed.
func TestRevocationTakesEffectOnNextRequest(t *testing.T) {
	mw, store, _, now := newFixture(t, adminPermitPolicy)
	s := store.Create("u-4711", "acme", []string{"role=admin"}, now)

	if res := mw.Handle(s.ID, "approve", "refund:1", now.Add(time.Minute)); !res.Allowed {
		t.Fatalf("admin request before revocation denied: %s", res.Reason)
	}

	if err := store.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	res := mw.Handle(s.ID, "approve", "refund:2", now.Add(2*time.Minute))
	if res.Allowed {
		t.Fatal("admin request after revocation was allowed")
	}
	for _, l := range res.Labels {
		if l == "role=admin" {
			t.Fatalf("decision labels %v still carry revoked role=admin", res.Labels)
		}
	}
}

// The console's role change goes through UpdateRole and must be visible on
// every later request, including repeated changes on one long-lived session.
func TestUpdateRoleChangesFlowThroughHandle(t *testing.T) {
	mw, store, _, now := newFixture(t, adminPermitPolicy)
	s := store.Create("u-role-flow", "acme", []string{"role=agent"}, now)

	if err := store.UpdateRole(s.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole admin: %v", err)
	}
	if res := mw.Handle(s.ID, "approve", "refund:1", now.Add(time.Minute)); !res.Allowed {
		t.Fatalf("promoted admin denied: %s", res.Reason)
	}

	if err := store.UpdateRole(s.ID, ""); err != nil {
		t.Fatalf("UpdateRole clear: %v", err)
	}
	if res := mw.Handle(s.ID, "approve", "refund:2", now.Add(2*time.Minute)); res.Allowed {
		t.Fatal("request after role removal still allowed")
	}

	if err := store.UpdateRole(s.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole re-admin: %v", err)
	}
	res := mw.Handle(s.ID, "approve", "refund:3", now.Add(3*time.Minute))
	if !res.Allowed {
		t.Fatalf("re-promoted admin denied: %s", res.Reason)
	}
	if !hasLabel(res.Labels, "role=admin") {
		t.Fatalf("allowed result labels %v missing role=admin", res.Labels)
	}
}

// INC-2318 through the full request path: a tenant switch replaces the tenant
// label on the effective set used for evaluation and reported on the result.
func TestTenantSwitchReplacesEffectiveTenant(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { principal.tenant == "globex" };`)
	s := store.Create("u-tenant-flow", "acme", []string{"role=agent"}, now)

	if res := mw.Handle(s.ID, "read", "ticket:1", now.Add(time.Minute)); res.Allowed {
		t.Fatal("globex-only policy matched while session was in acme")
	}

	if err := store.SetTenant(s.ID, "globex"); err != nil {
		t.Fatalf("SetTenant: %v", err)
	}

	res := mw.Handle(s.ID, "read", "ticket:2", now.Add(2*time.Minute))
	if !res.Allowed {
		t.Fatalf("request after switch to globex denied: %s", res.Reason)
	}
	if res.Tenant != "globex" {
		t.Fatalf("result tenant = %q, want globex", res.Tenant)
	}
	if hasLabel(res.Labels, "tenant:acme") || !hasLabel(res.Labels, "tenant:globex") {
		t.Fatalf("effective labels after switch = %v, want only tenant:globex", res.Labels)
	}
}

// A request on an already-expired session is rejected and does not refresh
// LastSeenAt (docs/reconcile.md section 4.5).
func TestExpiredRequestIsRejectedAndDoesNotExtend(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { true };`)
	s := store.Create("u-expired", "acme", []string{"role=agent"}, now)

	later := now.Add(12 * time.Hour)
	res := mw.Handle(s.ID, "read", "ticket:1", later)
	if res.Allowed {
		t.Fatal("request on an expired session was admitted")
	}

	got, _ := store.Get(s.ID)
	if !got.LastSeenAt.Equal(now) {
		t.Fatalf("rejected request moved LastSeenAt to %v, want %v", got.LastSeenAt, now)
	}
}

// Revoking a label kills tokens already minted for the session on the very
// next check, before their natural expiry.
func TestRevocationInvalidatesMintedTokenImmediately(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { true };`)
	s := store.Create("u-token-flow", "acme", []string{"role=admin"}, now)

	tok := mw.MintToken(s.ID, now.Add(time.Minute))
	if tok == nil {
		t.Fatal("MintToken returned nil for a live session")
	}
	if !mw.AcceptToken(tok.ID, now.Add(2*time.Minute)) {
		t.Fatal("freshly minted token not accepted")
	}

	if err := store.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	if mw.AcceptToken(tok.ID, now.Add(3*time.Minute)) {
		t.Fatal("token stayed accepted after the label change")
	}

	next := mw.MintToken(s.ID, now.Add(4*time.Minute))
	if next == nil || !mw.AcceptToken(next.ID, now.Add(5*time.Minute)) {
		t.Fatal("token minted after the change should be usable")
	}
	if hasLabel(next.Labels, "role=admin") {
		t.Fatalf("new token snapshot %v still carries revoked role=admin", next.Labels)
	}
}

func hasLabel(labels []string, want string) bool {
	for _, l := range labels {
		if l == want {
			return true
		}
	}
	return false
}
