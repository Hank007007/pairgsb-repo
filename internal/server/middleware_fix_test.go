package server

import (
	"testing"
	"time"
)

const adminPermit = `permit(principal, action, resource) when { principal.roles.contains("role=admin") };`

// INC-2231 end to end: the request immediately after a revocation is denied
// and reports the reconciled labels without the revoked role.
func TestHandleDeniesRevokedAdminOnNextRequest(t *testing.T) {
	mw, store, _, now := newFixture(t, adminPermit)
	s := store.Create("u-4711", "acme", []string{"role=admin"}, now)

	if r := mw.Handle(s.ID, "approve", "refund:1", now.Add(time.Minute)); !r.Allowed {
		t.Fatalf("admin request before revocation denied: %s", r.Reason)
	}

	if err := store.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	r := mw.Handle(s.ID, "approve", "refund:2", now.Add(2*time.Minute))
	if r.Allowed {
		t.Fatal("admin request after revocation was allowed")
	}
	if r.Reason != "denied by policy" {
		t.Fatalf("reason = %q, want denied by policy", r.Reason)
	}
	for _, l := range r.Labels {
		if l == "role=admin" {
			t.Fatalf("result labels %v still contain revoked role=admin", r.Labels)
		}
	}
}

// INC-2318 end to end: after a tenant switch the acme-scoped policy stops
// matching and the effective set exposes only the new tenant.
func TestHandleTenantSwitchReplacesTenant(t *testing.T) {
	mw, store, _, now := newFixture(
		t,
		`permit(principal, action, resource) when { principal.tenant == "acme" && action == "read" };`,
	)
	s := store.Create("u-1", "acme", []string{"role=agent"}, now)

	if r := mw.Handle(s.ID, "read", "ticket:1", now.Add(time.Minute)); !r.Allowed {
		t.Fatalf("acme read before switch denied: %s", r.Reason)
	}

	if err := store.SetTenant(s.ID, "globex"); err != nil {
		t.Fatalf("SetTenant: %v", err)
	}

	r := mw.Handle(s.ID, "read", "ticket:2", now.Add(2*time.Minute))
	if r.Allowed {
		t.Fatal("acme-scoped read allowed after switching to globex")
	}
	if r.Tenant != "globex" {
		t.Fatalf("result tenant = %q, want globex", r.Tenant)
	}
	if containsString(r.Labels, "tenant:acme") || !containsString(r.Labels, "tenant:globex") {
		t.Fatalf("result labels = %v, want globex only", r.Labels)
	}
}

// Repeated console role changes on one session must all be observed by the
// request path without restarting the process.
func TestHandleRepeatedRoleChangesObserved(t *testing.T) {
	mw, store, _, now := newFixture(t, adminPermit)
	s := store.Create("u-1", "acme", []string{"role=agent"}, now)

	if r := mw.Handle(s.ID, "approve", "refund:1", now.Add(time.Minute)); r.Allowed {
		t.Fatal("agent approved before promotion")
	}
	if err := store.UpdateRole(s.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole admin: %v", err)
	}
	if r := mw.Handle(s.ID, "approve", "refund:2", now.Add(2*time.Minute)); !r.Allowed {
		t.Fatalf("admin request after promotion denied: %s", r.Reason)
	}
	if err := store.UpdateRole(s.ID, ""); err != nil {
		t.Fatalf("UpdateRole empty: %v", err)
	}
	if r := mw.Handle(s.ID, "approve", "refund:3", now.Add(3*time.Minute)); r.Allowed {
		t.Fatal("request allowed after the role was removed")
	}
	if err := store.UpdateRole(s.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole admin again: %v", err)
	}
	if r := mw.Handle(s.ID, "approve", "refund:4", now.Add(4*time.Minute)); !r.Allowed {
		t.Fatalf("admin request after re-promotion denied: %s", r.Reason)
	}
}

// A request on an expired session is rejected and must not refresh
// LastSeenAt (docs/reconcile.md section 4.5).
func TestHandleExpiredRequestDoesNotTouch(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { true };`)
	s := store.Create("u-1", "acme", []string{"role=agent"}, now)

	later := now.Add(24 * time.Hour)
	if r := mw.Handle(s.ID, "read", "ticket:1", later); r.Allowed {
		t.Fatal("expired session was admitted")
	}

	got, ok := store.Get(s.ID)
	if !ok {
		t.Fatal("session disappeared")
	}
	if !got.LastSeenAt.Equal(now) {
		t.Fatalf("LastSeenAt = %v, want unchanged %v", got.LastSeenAt, now)
	}
}

// Tokens minted through the middleware carry current effective labels, and a
// token issued before a revocation is refused by the middleware afterwards.
func TestMintTokenReflectsRevocationAndOldTokenDies(t *testing.T) {
	mw, store, _, now := newFixture(t, adminPermit)
	s := store.Create("u-4711", "acme", []string{"role=admin"}, now)

	old := mw.MintToken(s.ID, now.Add(time.Minute))
	if old == nil || !containsString(old.Labels, "role=admin") {
		t.Fatalf("token before revocation = %v", old)
	}

	if err := store.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	if mw.AcceptToken(old.ID, now.Add(2*time.Minute)) {
		t.Fatal("pre-revocation token still accepted through middleware")
	}

	fresh := mw.MintToken(s.ID, now.Add(3*time.Minute))
	if fresh == nil {
		t.Fatal("MintToken returned nil for a live session")
	}
	if containsString(fresh.Labels, "role=admin") {
		t.Fatalf("token minted after revocation carries role=admin: %v", fresh.Labels)
	}
	if !mw.AcceptToken(fresh.ID, now.Add(4*time.Minute)) {
		t.Fatal("freshly minted token not accepted")
	}
}

func containsString(labels []string, want string) bool {
	for _, l := range labels {
		if l == want {
			return true
		}
	}
	return false
}
