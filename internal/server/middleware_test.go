package server

import (
	"testing"
	"time"

	"relabel/internal/policy"
	"relabel/internal/session"
	"relabel/internal/token"
)

func newFixture(t *testing.T, policySrc string) (*Middleware, *session.Store, *token.Registry, time.Time) {
	t.Helper()

	pol, err := policy.Parse(policySrc)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := token.NewRegistry()
	store := session.NewStore(reg)
	labels := session.NewReconciler()
	return New(store, labels, reg, pol), store, reg, now
}

func TestHandleAllowsAgentOnOwnTicket(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { principal.roles.contains("role=agent") };`)

	s := store.Create("u-1", "acme", []string{"role=agent"}, now)

	res := mw.Handle(s.ID, "read", "ticket:7", now.Add(time.Minute))
	if !res.Allowed {
		t.Fatalf("request denied: %s", res.Reason)
	}
	if res.Tenant != "acme" {
		t.Fatalf("result tenant = %q, want acme", res.Tenant)
	}
}

func TestHandleRejectsUnknownSession(t *testing.T) {
	mw, _, _, now := newFixture(t, `permit(principal, action, resource) when { true };`)

	res := mw.Handle("s-does-not-exist", "read", "ticket:7", now)
	if res.Allowed {
		t.Fatal("unknown session allowed")
	}
}

func TestHandleDeniesWhenPolicyDoesNotMatch(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { principal.roles.contains("role=admin") };`)

	s := store.Create("u-1", "acme", []string{"role=agent"}, now)

	res := mw.Handle(s.ID, "approve", "ticket:7", now.Add(time.Minute))
	if res.Allowed {
		t.Fatalf("agent allowed by admin-only policy")
	}
}

func TestHandleRejectsExpiredSession(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { true };`)

	s := store.Create("u-1", "acme", []string{"role=agent"}, now)

	res := mw.Handle(s.ID, "read", "ticket:7", now.Add(24*time.Hour))
	if res.Allowed {
		t.Fatal("expired session allowed")
	}
}

func TestMintAndAcceptThroughMiddleware(t *testing.T) {
	mw, store, _, now := newFixture(t, `permit(principal, action, resource) when { true };`)

	s := store.Create("u-1", "acme", []string{"role=agent"}, now)
	tok := mw.MintToken(s.ID, now.Add(time.Minute))
	if tok == nil {
		t.Fatal("MintToken returned nil for live session")
	}
	if !mw.AcceptToken(tok.ID, now.Add(2*time.Minute)) {
		t.Fatal("fresh token not accepted")
	}
}
