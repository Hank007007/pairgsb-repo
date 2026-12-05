package token

import (
	"fmt"
	"sync"
	"time"

	"relabel/internal/session"
)

// DefaultTTL is how long a freshly minted downstream token is accepted.
const DefaultTTL = time.Hour

// Token is a downstream access token. It carries a snapshot of the labels the
// session had when the token was minted.
type Token struct {
	ID        string
	SessionID string
	UserID    string
	Labels    []string
	IssuedAt  time.Time
	ExpiresAt time.Time
	Revoked   bool
}

// Registry keeps every token this process has issued.
type Registry struct {
	mu     sync.Mutex
	tokens map[string]*Token
	seq    int
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{tokens: make(map[string]*Token)}
}

// Mint issues a token for s. The label snapshot is the session's effective
// label set at mint time, never a raw source list (docs/reconcile.md
// section 5.1).
func (r *Registry) Mint(s *session.Session, now time.Time) *Token {
	if s == nil {
		return nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.seq++
	t := &Token{
		ID:        fmt.Sprintf("t-%05d", r.seq),
		SessionID: s.ID,
		UserID:    s.UserID,
		Labels:    session.EffectiveLabels(s),
		IssuedAt:  now,
		ExpiresAt: now.Add(DefaultTTL),
	}
	r.tokens[t.ID] = t
	return t.Clone()
}

// Lookup returns a copy of the token with the given id.
func (r *Registry) Lookup(id string) (*Token, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	t, ok := r.tokens[id]
	if !ok {
		return nil, false
	}
	return t.Clone(), true
}

// Accept reports whether the token is usable at now: it must exist, not have
// been revoked, and not have expired.
func (r *Registry) Accept(id string, now time.Time) bool {
	t, ok := r.Lookup(id)
	if !ok {
		return false
	}
	if t.Revoked {
		return false
	}
	return !now.After(t.ExpiresAt)
}

// Clone returns a deep copy of t.
func (t *Token) Clone() *Token {
	if t == nil {
		return nil
	}
	c := *t
	c.Labels = append([]string(nil), t.Labels...)
	return &c
}
