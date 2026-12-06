package token

import (
	"testing"
	"time"

	"relabel/internal/session"
)

func scenarioTime() time.Time {
	return time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC)
}

// A minted snapshot is the effective set, not a raw source list: a revoked
// label must not appear even though it stays on the asserted list.
func TestMintSnapshotsEffectiveLabels(t *testing.T) {
	now := scenarioTime()
	reg := NewRegistry()

	s := &session.Session{
		ID:        "s-mint-effective",
		UserID:    "u-mint",
		Tenant:    "acme",
		Asserted:  []string{"role=admin", "role=agent", "tenant:acme"},
		Revoked:   []string{"role=admin"},
		Version:   2,
		CreatedAt: now,
		LastSeenAt: now,
	}

	tok := reg.Mint(s, now)
	if tok == nil {
		t.Fatal("Mint returned nil")
	}
	if containsLabel(tok.Labels, "role=admin") {
		t.Fatalf("token snapshot %v carries revoked role=admin", tok.Labels)
	}
	if !containsLabel(tok.Labels, "role=agent") {
		t.Fatalf("token snapshot %v missing role=agent", tok.Labels)
	}
	if !containsLabel(tok.Labels, "tenant:acme") {
		t.Fatalf("token snapshot %v missing tenant:acme", tok.Labels)
	}
}

// INC-2231 token window: tokens minted before a label change are rejected
// immediately when the session's tokens are invalidated, without waiting for
// natural expiry.
func TestTokensDieWithLabelChange(t *testing.T) {
	now := scenarioTime()
	reg := NewRegistry()

	s := &session.Session{
		ID:         "s-die-with-labels",
		UserID:     "u-die",
		Tenant:     "acme",
		Asserted:   []string{"role=admin", "tenant:acme"},
		Version:    1,
		CreatedAt:  now,
		LastSeenAt: now,
	}

	before := reg.Mint(s, now)
	if !reg.Accept(before.ID, now.Add(time.Minute)) {
		t.Fatal("token minted before the change should start usable")
	}

	reg.RevokeForSession(s.ID)

	if reg.Accept(before.ID, now.Add(2*time.Minute)) {
		t.Fatal("token stayed accepted after its session's labels changed")
	}

	// Tokens minted afterwards carry the new set and remain usable.
	s.Version = 2
	s.Asserted = []string{"role=agent", "tenant:acme"}
	after := reg.Mint(s, now.Add(3*time.Minute))
	if !reg.Accept(after.ID, now.Add(4*time.Minute)) {
		t.Fatal("token minted after the change should be accepted")
	}
	if containsLabel(after.Labels, "role=admin") {
		t.Fatalf("post-change snapshot %v still carries role=admin", after.Labels)
	}
}

// Natural expiry still applies to tokens that were never invalidated.
func TestUnexpiredUnexpiredTokenBoundary(t *testing.T) {
	now := scenarioTime()
	reg := NewRegistry()
	s := &session.Session{
		ID:         "s-token-boundary",
		UserID:     "u-boundary",
		Tenant:     "acme",
		Asserted:   []string{"tenant:acme"},
		Version:    1,
		CreatedAt:  now,
		LastSeenAt: now,
	}
	tok := reg.Mint(s, now)

	if !reg.Accept(tok.ID, tok.ExpiresAt) {
		t.Fatal("token should be accepted exactly at its expiry instant")
	}
	if reg.Accept(tok.ID, tok.ExpiresAt.Add(time.Second)) {
		t.Fatal("token accepted after its expiry instant")
	}
}
