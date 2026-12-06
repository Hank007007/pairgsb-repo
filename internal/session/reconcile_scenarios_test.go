package session

import (
	"testing"
	"time"
)

func scenarioBaseTime() time.Time {
	return time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
}

func tenantLabels(labels []string) []string {
	var out []string
	for _, l := range labels {
		if len(l) >= len("tenant:") && l[:len("tenant:")] == "tenant:" {
			out = append(out, l)
		}
	}
	return out
}

// INC-2231: a revoked label is subtracted from the effective set no matter
// which source introduced it, and a grant cannot resurrect it.
func TestRevocationOutranksAssertionAndGrant(t *testing.T) {
	now := scenarioBaseTime()
	st := NewStore(nil)
	s := st.Create("u-rev", "acme", []string{"role=admin", "role=agent"}, now)

	if err := st.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	got, _ := st.Get(s.ID)
	labels := NewReconciler().Reconcile(got)

	if contains(labels, "role=admin") {
		t.Fatalf("effective labels %v still carry revoked role=admin", labels)
	}
	if !contains(labels, "role=agent") {
		t.Fatalf("effective labels %v lost unrelated role=agent", labels)
	}

	if err := st.Grant(s.ID, "role=admin"); err != nil {
		t.Fatalf("Grant: %v", err)
	}
	got, _ = st.Get(s.ID)
	labels = NewReconciler().Reconcile(got)
	if contains(labels, "role=admin") {
		t.Fatalf("grant resurrected revoked role=admin: %v", labels)
	}
}

// Reconciliation stays deterministic after a mutation: repeated runs on the
// same sources return the same set (docs/reconcile.md section 2.3).
func TestReconcileStableAfterRevocation(t *testing.T) {
	now := scenarioBaseTime()
	st := NewStore(nil)
	s := st.Create("u-stable", "acme", []string{"role=admin"}, now)
	if err := st.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	got, _ := st.Get(s.ID)

	r := NewReconciler()
	first := Sorted(r.Reconcile(got))
	second := Sorted(r.Reconcile(got))
	if len(first) != len(second) {
		t.Fatalf("reconcile not stable: %v vs %v", first, second)
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("reconcile not stable: %v vs %v", first, second)
		}
	}
}

// INC-2318: switching tenant replaces the tenant label; the effective set
// exposes exactly one tenant even though the asserted list keeps the old one.
func TestSetTenantReplacesTenantLabel(t *testing.T) {
	now := scenarioBaseTime()
	st := NewStore(nil)
	s := st.Create("u-tenant", "acme", []string{"role=agent"}, now)

	if err := st.SetTenant(s.ID, "globex"); err != nil {
		t.Fatalf("SetTenant: %v", err)
	}
	got, _ := st.Get(s.ID)

	if !contains(got.Asserted, "tenant:acme") {
		t.Fatalf("asserted list %v unexpectedly lost tenant:acme", got.Asserted)
	}
	if got.Tenant != "globex" {
		t.Fatalf("session tenant = %q, want globex", got.Tenant)
	}

	labels := NewReconciler().Reconcile(got)
	if contains(labels, "tenant:acme") {
		t.Fatalf("effective labels %v still carry old tenant:acme", labels)
	}
	if !contains(labels, "tenant:globex") {
	t.Fatalf("effective labels %v missing tenant:globex", labels)
	}
	if tenants := tenantLabels(labels); len(tenants) != 1 {
		t.Fatalf("effective labels %v expose %d tenant labels, want 1", labels, len(tenants))
	}
	if got := Tenant(labels); got != "globex" {
		t.Fatalf("Tenant(effective) = %q, want globex", got)
	}
}

// The "frozen labels" defect: UpdateRole must advance Version so a long-lived
// reconciler observes every subsequent role change without a process restart.
func TestUpdateRoleChangesAreObservedByCachedReconciler(t *testing.T) {
	now := scenarioBaseTime()
	st := NewStore(nil)
	s := st.Create("u-role", "acme", []string{"role=agent"}, now)
	r := NewReconciler()

	got, _ := st.Get(s.ID)
	r.Reconcile(got)
	if got.Version != 1 {
		t.Fatalf("initial version = %d, want 1", got.Version)
	}

	if err := st.UpdateRole(s.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole admin: %v", err)
	}
	got, _ = st.Get(s.ID)
	if got.Version != 2 {
		t.Fatalf("version after first UpdateRole = %d, want 2", got.Version)
	}
	if labels := r.Reconcile(got); !contains(labels, "role=admin") {
		t.Fatalf("after promotion effective labels %v missing role=admin", labels)
	}

	if err := st.UpdateRole(s.ID, ""); err != nil {
		t.Fatalf("UpdateRole clear: %v", err)
	}
	got, _ = st.Get(s.ID)
	if got.Version != 3 {
		t.Fatalf("version after second UpdateRole = %d, want 3", got.Version)
	}
	if labels := r.Reconcile(got); contains(labels, "role=admin") {
		t.Fatalf("after removal effective labels %v still carry role=admin", labels)
	}

	if err := st.UpdateRole(s.ID, "oncall"); err != nil {
		t.Fatalf("UpdateRole oncall: %v", err)
	}
	got, _ = st.Get(s.ID)
	if got.Version != 4 {
		t.Fatalf("version after third UpdateRole = %d, want 4", got.Version)
	}
	if labels := r.Reconcile(got); !contains(labels, "role=oncall") || contains(labels, "role=admin") {
		t.Fatalf("re-promotion effective labels %v wrong", labels)
	}
}

// recordingInvalidator captures the sessions whose downstream tokens were
// dropped so the store wiring can be asserted.
type recordingInvalidator struct {
	calls []string
}

func (f *recordingInvalidator) RevokeForSession(sessionID string) {
	f.calls = append(f.calls, sessionID)
}

// Every label-source or tenant mutation invalidates that session's tokens
// (docs/reconcile.md section 5.3).
func TestMutationsInvalidateDownstreamTokens(t *testing.T) {
	now := scenarioBaseTime()
	inv := &recordingInvalidator{}
	st := NewStore(inv)
	s := st.Create("u-tokens", "acme", []string{"role=agent"}, now)

	steps := []struct {
		name string
		fn   func() error
	}{
		{"Grant", func() error { return st.Grant(s.ID, "role=oncall") }},
		{"Revoke", func() error { return st.Revoke(s.ID, "role=agent") }},
		{"SetTenant", func() error { return st.SetTenant(s.ID, "globex") }},
		{"UpdateRole", func() error { return st.UpdateRole(s.ID, "admin") }},
	}
	for _, step := range steps {
		before := len(inv.calls)
		if err := step.fn(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if len(inv.calls) != before+1 || inv.calls[before] != s.ID {
			t.Fatalf("%s did not invalidate tokens for %s; calls=%v", step.name, s.ID, inv.calls)
		}
	}
}
