package session

import (
	"testing"
	"time"
)

// stubInvalidator records every session id whose downstream tokens were
// invalidated.
type stubInvalidator struct {
	revokedFor []string
}

func (s *stubInvalidator) RevokeForSession(sessionID string) {
	s.revokedFor = append(s.revokedFor, sessionID)
}

func newFixStore(t *testing.T, inv TokenInvalidator) (*Store, time.Time) {
	t.Helper()
	return NewStore(inv), time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
}

// INC-2231: revoking an asserted label must subtract it from the effective
// set on the very next reconciliation.
func TestRevokeRemovesAssertedLabel(t *testing.T) {
	st, now := newFixStore(t, nil)
	s := st.Create("u-4711", "acme", []string{"role=admin"}, now)

	if err := st.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	got, _ := st.Get(s.ID)
	labels := NewReconciler().Reconcile(got)

	if contains(labels, "role=admin") {
		t.Fatalf("effective labels %v still carry revoked role=admin", labels)
	}
}

// A grant must not resurrect a label that is explicitly revoked.
func TestGrantCannotResurrectRevokedLabel(t *testing.T) {
	st, now := newFixStore(t, nil)
	s := st.Create("u-1", "acme", []string{"role=agent"}, now)

	if err := st.Revoke(s.ID, "role=oncall"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if err := st.Grant(s.ID, "role=oncall"); err != nil {
		t.Fatalf("Grant: %v", err)
	}
	got, _ := st.Get(s.ID)
	labels := NewReconciler().Reconcile(got)

	if contains(labels, "role=oncall") {
		t.Fatalf("revoked label was resurrected by a grant: %v", labels)
	}
}

// INC-2318: switching tenant replaces the tenant label instead of appending.
func TestSetTenantReplacesTenantLabel(t *testing.T) {
	st, now := newFixStore(t, nil)
	s := st.Create("u-1", "acme", []string{"role=agent"}, now)

	if err := st.SetTenant(s.ID, "globex"); err != nil {
		t.Fatalf("SetTenant: %v", err)
	}
	got, _ := st.Get(s.ID)
	labels := NewReconciler().Reconcile(got)

	if contains(labels, "tenant:acme") {
		t.Fatalf("effective labels %v still carry the old tenant:acme", labels)
	}
	if !contains(labels, "tenant:globex") {
		t.Fatalf("effective labels %v missing tenant:globex", labels)
	}
	tenants := 0
	for _, l := range labels {
		if len(l) >= len("tenant:") && l[:len("tenant:")] == "tenant:" {
			tenants++
		}
	}
	if tenants != 1 {
		t.Fatalf("effective labels %v expose %d tenant labels, want 1", labels, tenants)
	}
}

// A revoked tenant: entry must not break the exactly-one-tenant invariant;
// the session's current tenant still appears.
func TestRevokedTenantEntryKeepsSingleTenant(t *testing.T) {
	st, now := newFixStore(t, nil)
	s := st.Create("u-1", "acme", []string{"role=agent"}, now)

	if err := st.Revoke(s.ID, "tenant:acme"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	got, _ := st.Get(s.ID)
	labels := NewReconciler().Reconcile(got)

	if !contains(labels, "tenant:acme") {
		t.Fatalf("effective labels %v lost the session's current tenant:acme", labels)
	}
}

// UpdateRole must advance Version so a memoised reconciler observes the new
// role on the next request instead of serving the cached set until restart.
func TestUpdateRoleBumpsVersionAndRefreshesReconciler(t *testing.T) {
	st, now := newFixStore(t, nil)
	s := st.Create("u-1", "acme", []string{"role=agent"}, now)
	r := NewReconciler()

	got, _ := st.Get(s.ID)
	if len(r.Reconcile(got)) == 0 {
		t.Fatal("sanity: initial reconcile returned no labels")
	}
	beforeVersion := got.Version

	if err := st.UpdateRole(s.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole admin: %v", err)
	}
	got, _ = st.Get(s.ID)
	if got.Version != beforeVersion+1 {
		t.Fatalf("Version after UpdateRole = %d, want %d", got.Version, beforeVersion+1)
	}
	after := r.Reconcile(got)
	if !contains(after, "role=admin") || contains(after, "role=agent") {
		t.Fatalf("labels after promotion = %v, want role=admin only among roles", after)
	}

	if err := st.UpdateRole(s.ID, ""); err != nil {
		t.Fatalf("UpdateRole empty: %v", err)
	}
	got, _ = st.Get(s.ID)
	if got.Version != beforeVersion+2 {
		t.Fatalf("Version after second UpdateRole = %d, want %d", got.Version, beforeVersion+2)
	}
	cleared := r.Reconcile(got)
	for _, l := range cleared {
		if len(l) >= len("role=") && l[:len("role=")] == "role=" {
			t.Fatalf("role labels survived role removal: %v", cleared)
		}
	}
}

// Every label-source or tenant mutation must invalidate the session's
// downstream tokens immediately (docs/reconcile.md section 5.3).
func TestMutationsInvalidateDownstreamTokens(t *testing.T) {
	inv := &stubInvalidator{}
	st, now := newFixStore(t, inv)
	s := st.Create("u-1", "acme", []string{"role=agent"}, now)

	mutations := map[string]func() error{
		"Grant":      func() error { return st.Grant(s.ID, "role=oncall") },
		"Revoke":     func() error { return st.Revoke(s.ID, "role=agent") },
		"SetTenant":  func() error { return st.SetTenant(s.ID, "globex") },
		"UpdateRole": func() error { return st.UpdateRole(s.ID, "admin") },
	}
	for name, mutate := range mutations {
		before := len(inv.revokedFor)
		if err := mutate(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(inv.revokedFor) != before+1 || inv.revokedFor[before] != s.ID {
			t.Fatalf("%s did not invalidate tokens for %s; calls=%v", name, s.ID, inv.revokedFor)
		}
	}
}
