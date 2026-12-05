package session

import (
	"testing"
	"time"
)

// Section 3.1: tenant entries carried by the grant or revoke lists are not
// ordinary labels. The effective set always exposes exactly the session's
// current tenant, no matter which source lists mention tenant: labels.
func TestVerifyTenantSlotCollapsesAcrossAllSources(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	st := NewStore(nil)
	s := st.Create("u-tenant-edge", "acme", []string{"role=agent", "tenant:acme"}, now)

	if err := st.Grant(s.ID, "tenant:globex"); err != nil {
		t.Fatalf("Grant tenant:globex: %v", err)
	}
	if err := st.Revoke(s.ID, "tenant:acme"); err != nil {
		t.Fatalf("Revoke tenant:acme: %v", err)
	}
	if err := st.SetTenant(s.ID, "globex"); err != nil {
		t.Fatalf("SetTenant globex: %v", err)
	}

	got, _ := st.Get(s.ID)
	labels := NewReconciler().Reconcile(got)

	var tenants []string
	for _, l := range labels {
		if isTenantLabel(l) {
			tenants = append(tenants, l)
		}
	}
	if len(tenants) != 1 || tenants[0] != "tenant:globex" {
		t.Fatalf("tenant labels = %v, want exactly [tenant:globex]; full set=%v", tenants, labels)
	}
}

// Remaining must report the earlier of the idle and absolute deadlines so a
// busy session near its twelve-hour limit is not shown more time than it has.
func TestVerifyRemainingUsesEarlierDeadline(t *testing.T) {
	created := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)

	t.Run("absolute clock wins near twelve hours with recent activity", func(t *testing.T) {
		s := &Session{
			ID:         "s-remaining-abs",
			CreatedAt:  created,
			LastSeenAt: created.Add(11*time.Hour + 50*time.Minute),
		}
		at := created.Add(11*time.Hour + 55*time.Minute)
		if got := Remaining(s, at); got != 5*time.Minute {
			t.Fatalf("Remaining = %v, want 5m (absolute deadline)", got)
		}
	})

	t.Run("idle clock wins after long silence", func(t *testing.T) {
		s := &Session{
			ID:         "s-remaining-idle",
			CreatedAt:  created,
			LastSeenAt: created.Add(11 * time.Hour),
		}
		at := created.Add(11*time.Hour + 10*time.Minute)
		if got := Remaining(s, at); got != 20*time.Minute {
			t.Fatalf("Remaining = %v, want 20m (idle deadline)", got)
		}
	})

	t.Run("expired clocks report zero", func(t *testing.T) {
		s := &Session{ID: "s-remaining-zero", CreatedAt: created, LastSeenAt: created}
		if got := Remaining(s, created.Add(13*time.Hour)); got != 0 {
			t.Fatalf("Remaining = %v after expiry, want 0", got)
		}
	})
}

// Regression for the UpdateRole freeze: a single long-lived reconciler cache
// must observe every successive role change because each mutation advances
// Version (section 1 and section 6.2).
func TestVerifyRepeatedUpdateRoleDoesNotFreezeReconciler(t *testing.T) {
	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	st := NewStore(nil)
	s := st.Create("u-role-cycle", "acme", []string{"role=agent"}, now)
	r := NewReconciler()

	cycle := []struct {
		role      string
		wantAdmin bool
	}{
		{"admin", true},
		{"agent", false},
		{"admin", true},
		{"", false},
		{"admin", true},
		{"", false},
	}

	if labels := r.Reconcile(mustVerifyGet(t, st, s.ID)); len(labels) == 0 {
		t.Fatal("initial reconcile returned nothing")
	}

	for i, step := range cycle {
		if err := st.UpdateRole(s.ID, step.role); err != nil {
			t.Fatalf("cycle %d UpdateRole(%q): %v", i, step.role, err)
		}
		got := mustVerifyGet(t, st, s.ID)
		labels := r.Reconcile(got)
		hasAdmin := contains(labels, "role=admin")
		if hasAdmin != step.wantAdmin {
			t.Fatalf("cycle %d role=%q: role=admin present=%v, want %v; labels=%v version=%d",
				i, step.role, hasAdmin, step.wantAdmin, labels, got.Version)
		}
	}
}

func mustVerifyGet(t *testing.T, st *Store, id string) *Session {
	t.Helper()
	got, ok := st.Get(id)
	if !ok {
		t.Fatalf("session %q not found", id)
	}
	return got
}
