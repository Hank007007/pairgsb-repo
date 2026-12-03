package session

import (
	"testing"
	"time"
)

func TestCreateAndReconcileSingleAssertedLabel(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	st := NewStore(nil)
	s := st.Create("u-1", "acme", []string{"role=agent"}, now)

	got, ok := st.Get(s.ID)
	if !ok {
		t.Fatalf("session %q not found after Create", s.ID)
	}

	r := NewReconciler()
	labels := r.Reconcile(got)

	if !contains(labels, "role=agent") {
		t.Fatalf("effective labels %v missing role=agent", labels)
	}
	if !contains(labels, "tenant:acme") {
		t.Fatalf("effective labels %v missing tenant:acme", labels)
	}
	if got := Tenant(labels); got != "acme" {
		t.Fatalf("Tenant(labels) = %q, want acme", got)
	}
	if got.Version != 1 {
		t.Fatalf("new session version = %d, want 1", got.Version)
	}
	if !got.CreatedAt.Equal(now) || !got.LastSeenAt.Equal(now) {
		t.Fatalf("timestamps not initialised: created=%v lastSeen=%v", got.CreatedAt, got.LastSeenAt)
	}
}

func TestReconcileStableAcrossCalls(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	st := NewStore(nil)
	s := st.Create("u-2", "acme", []string{"role=agent", "team=support"}, now)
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

func TestTouchMovesLastSeen(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	st := NewStore(nil)
	s := st.Create("u-3", "acme", nil, now)

	later := now.Add(5 * time.Minute)
	if err := st.Touch(s.ID, later); err != nil {
		t.Fatalf("Touch: %v", err)
	}
	got, _ := st.Get(s.ID)
	if !got.LastSeenAt.Equal(later) {
		t.Fatalf("LastSeenAt = %v, want %v", got.LastSeenAt, later)
	}
	if !got.CreatedAt.Equal(now) {
		t.Fatalf("CreatedAt changed to %v", got.CreatedAt)
	}
}

func TestGrantAddsOperatorLabel(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	st := NewStore(nil)
	s := st.Create("u-4", "acme", []string{"role=agent"}, now)

	if err := st.Grant(s.ID, "role=oncall"); err != nil {
		t.Fatalf("Grant: %v", err)
	}
	got, _ := st.Get(s.ID)

	labels := NewReconciler().Reconcile(got)
	if !contains(labels, "role=oncall") {
		t.Fatalf("effective labels %v missing granted role=oncall", labels)
	}
	if !contains(labels, "role=agent") {
		t.Fatalf("effective labels %v lost asserted role=agent", labels)
	}
}
