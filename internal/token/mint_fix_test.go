package token

import (
	"testing"
	"time"

	"relabel/internal/session"
)

// A minted token snapshots the effective label set, so revoked labels never
// reach downstream services (docs/reconcile.md section 5.1). The session uses
// a unique id and version so it cannot collide with the process-wide
// reconciliation cache shared with other tests.
func TestMintSnapshotsEffectiveLabels(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()
	s := &session.Session{
		ID:         "s-fix-effective",
		UserID:     "u-1",
		Tenant:     "acme",
		Asserted:   []string{"role=admin", "role=agent", "tenant:acme"},
		Revoked:    []string{"role=admin"},
		Granted:    []string{"role=oncall"},
		Version:    77,
		CreatedAt:  now,
		LastSeenAt: now,
	}

	tok := reg.Mint(s, now)
	if tok == nil {
		t.Fatal("Mint returned nil")
	}
	if containsLabel(tok.Labels, "role=admin") {
		t.Fatalf("token snapshot %v contains the revoked role=admin", tok.Labels)
	}
	if !containsLabel(tok.Labels, "role=agent") || !containsLabel(tok.Labels, "role=oncall") {
		t.Fatalf("token snapshot %v missing non-revoked labels", tok.Labels)
	}
	if !containsLabel(tok.Labels, "tenant:acme") {
		t.Fatalf("token snapshot %v missing tenant:acme", tok.Labels)
	}
}

// A token minted before a console label change must stop being accepted
// immediately; it does not live until its natural expiry (section 5.3).
func TestTokenDiesWhenSessionLabelsChange(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()
	store := session.NewStore(reg)

	s := store.Create("u-4711", "acme", []string{"role=admin"}, now)
	tok := reg.Mint(mustGet(t, store, s.ID), now)
	if !reg.Accept(tok.ID, now.Add(time.Minute)) {
		t.Fatal("freshly minted token not accepted")
	}

	if err := store.Revoke(s.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if reg.Accept(tok.ID, now.Add(2*time.Minute)) {
		t.Fatal("token stayed accepted after the label was revoked")
	}

	newTok := reg.Mint(mustGet(t, store, s.ID), now.Add(3*time.Minute))
	if newTok == nil || !reg.Accept(newTok.ID, now.Add(4*time.Minute)) {
		t.Fatal("a token minted after the change should be accepted")
	}
}

// Tenant switches likewise invalidate previously issued tokens.
func TestTokenDiesOnTenantSwitch(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()
	store := session.NewStore(reg)

	s := store.Create("u-1", "acme", []string{"role=agent"}, now)
	tok := reg.Mint(mustGet(t, store, s.ID), now)

	if err := store.SetTenant(s.ID, "globex"); err != nil {
		t.Fatalf("SetTenant: %v", err)
	}
	if reg.Accept(tok.ID, now.Add(time.Minute)) {
		t.Fatal("token stayed accepted after the tenant switch")
	}
}

func mustGet(t *testing.T, st *session.Store, id string) *session.Session {
	t.Helper()
	s, ok := st.Get(id)
	if !ok {
		t.Fatalf("session %q not found", id)
	}
	return s
}
