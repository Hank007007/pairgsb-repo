package token

import (
	"testing"
	"time"

	"relabel/internal/session"
)

func testSession(now time.Time) *session.Session {
	return &session.Session{
		ID:         "s-1",
		UserID:     "u-1",
		Tenant:     "acme",
		Asserted:   []string{"role=agent", "tenant:acme"},
		Version:    1,
		CreatedAt:  now,
		LastSeenAt: now,
	}
}

func TestMintCarriesSessionLabels(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()

	tok := reg.Mint(testSession(now), now)
	if tok == nil {
		t.Fatal("Mint returned nil")
	}
	if tok.SessionID != "s-1" || tok.UserID != "u-1" {
		t.Fatalf("token identity = (%q,%q), want (s-1,u-1)", tok.SessionID, tok.UserID)
	}
	if len(tok.Labels) != 2 {
		t.Fatalf("token labels = %v, want two entries", tok.Labels)
	}
	if !containsLabel(tok.Labels, "role=agent") || !containsLabel(tok.Labels, "tenant:acme") {
		t.Fatalf("token labels = %v, want role=agent and tenant:acme", tok.Labels)
	}
	if !tok.IssuedAt.Equal(now) {
		t.Fatalf("IssuedAt = %v, want %v", tok.IssuedAt, now)
	}
	if !tok.ExpiresAt.Equal(now.Add(DefaultTTL)) {
		t.Fatalf("ExpiresAt = %v, want %v", tok.ExpiresAt, now.Add(DefaultTTL))
	}
}

func TestAcceptFreshToken(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()
	tok := reg.Mint(testSession(now), now)

	if !reg.Accept(tok.ID, now.Add(time.Minute)) {
		t.Fatal("freshly minted token not accepted")
	}
}

func TestAcceptRejectsExpiredToken(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()
	tok := reg.Mint(testSession(now), now)

	if reg.Accept(tok.ID, now.Add(DefaultTTL+time.Minute)) {
		t.Fatal("expired token accepted")
	}
}

func TestRevokeSingleToken(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()
	tok := reg.Mint(testSession(now), now)

	if err := reg.Revoke(tok.ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if reg.Accept(tok.ID, now.Add(time.Minute)) {
		t.Fatal("revoked token still accepted")
	}
}

func TestRevokeForSessionOnlyAffectsThatSession(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	reg := NewRegistry()

	s1 := testSession(now)
	s2 := testSession(now)
	s2.ID = "s-2"

	t1 := reg.Mint(s1, now)
	t2 := reg.Mint(s2, now)

	reg.RevokeForSession("s-1")

	if reg.Accept(t1.ID, now.Add(time.Minute)) {
		t.Fatal("token of revoked session still accepted")
	}
	if !reg.Accept(t2.ID, now.Add(time.Minute)) {
		t.Fatal("token of unrelated session was revoked")
	}
}

func containsLabel(labels []string, want string) bool {
	for _, l := range labels {
		if l == want {
			return true
		}
	}
	return false
}
