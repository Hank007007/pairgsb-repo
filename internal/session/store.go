package session

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// TokenInvalidator drops every downstream token issued for a session. It is
// implemented by *token.Registry.
type TokenInvalidator interface {
	RevokeForSession(sessionID string)
}

// Session is the record the front end keeps for a signed-in user.
//
// Asserted holds the labels the identity provider supplied at login. Granted
// and Revoked are the operations console's temporary additions and
// suppressions. The effective set is produced from these three lists by
// Reconcile.
type Session struct {
	ID       string
	UserID   string
	Tenant   string
	Asserted []string
	Granted  []string
	Revoked  []string

	Version    uint64
	CreatedAt  time.Time
	LastSeenAt time.Time
}

// Clone returns a deep copy of s.
func (s *Session) Clone() *Session {
	if s == nil {
		return nil
	}
	c := *s
	c.Asserted = append([]string(nil), s.Asserted...)
	c.Granted = append([]string(nil), s.Granted...)
	c.Revoked = append([]string(nil), s.Revoked...)
	return &c
}

// Labels returns the session's asserted and granted labels as they are stored,
// concatenated and de-duplicated. It does not consult the reconciler and the
// result may contain labels that appear in the revoked list.
func (s *Session) Labels() []string {
	if s == nil {
		return nil
	}
	out := append([]string(nil), s.Asserted...)
	for _, l := range s.Granted {
		out = appendUnique(out, l)
	}
	return out
}

// Store keeps sessions in memory.
type Store struct {
	mu       sync.Mutex
	sessions map[string]*Session
	tokens   TokenInvalidator
	seq      int
}

// ErrNotFound is returned when a session id is unknown.
var ErrNotFound = fmt.Errorf("not found")

// NewStore returns an empty store. tokens may be nil; it is used to invalidate
// downstream tokens when a session's labels are rewritten by an operator.
func NewStore(tokens TokenInvalidator) *Store {
	return &Store{
		sessions: make(map[string]*Session),
		tokens:   tokens,
	}
}

// Create registers a new session for userID in tenant. The tenant label is
// appended to the asserted labels.
func (st *Store) Create(userID, tenant string, asserted []string, now time.Time) *Session {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.seq++
	id := fmt.Sprintf("s-%04d", st.seq)

	labels := append([]string(nil), asserted...)
	if tenant != "" {
		labels = appendUnique(labels, "tenant:"+tenant)
	}

	s := &Session{
		ID:         id,
		UserID:     userID,
		Tenant:     tenant,
		Asserted:   labels,
		Granted:    nil,
		Revoked:    nil,
		Version:    1,
		CreatedAt:  now,
		LastSeenAt: now,
	}
	st.sessions[id] = s
	return s.Clone()
}

// Get returns a copy of the session with the given id.
func (st *Store) Get(id string) (*Session, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()

	s, ok := st.sessions[id]
	if !ok {
		return nil, false
	}
	return s.Clone(), true
}

// Touch records activity on the session.
func (st *Store) Touch(id string, now time.Time) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	s, ok := st.sessions[id]
	if !ok {
		return fmt.Errorf("session %q: %w", id, ErrNotFound)
	}
	s.LastSeenAt = now
	return nil
}

// Grant adds labels to the operations-console grant list.
func (st *Store) Grant(id string, labels ...string) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	s, ok := st.sessions[id]
	if !ok {
		return fmt.Errorf("session %q: %w", id, ErrNotFound)
	}
	for _, l := range labels {
		s.Granted = appendUnique(s.Granted, l)
	}
	s.Version++
	st.invalidateTokensLocked(s.ID)
	return nil
}

// Revoke adds labels to the operations-console revocation list.
func (st *Store) Revoke(id string, labels ...string) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	s, ok := st.sessions[id]
	if !ok {
		return fmt.Errorf("session %q: %w", id, ErrNotFound)
	}
	for _, l := range labels {
		s.Revoked = appendUnique(s.Revoked, l)
	}
	s.Version++
	st.invalidateTokensLocked(s.ID)
	return nil
}

// SetTenant switches the session's tenant.
func (st *Store) SetTenant(id, tenant string) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	s, ok := st.sessions[id]
	if !ok {
		return fmt.Errorf("session %q: %w", id, ErrNotFound)
	}
	s.Tenant = tenant
	s.Version++
	st.invalidateTokensLocked(s.ID)
	return nil
}

// UpdateRole applies an operator role change to the session. Passing the empty
// string removes the user's role. Previously held roles are recorded as
// revoked so that a role asserted by the identity provider does not survive
// the change, and the new role is granted.
func (st *Store) UpdateRole(id, role string) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	s, ok := st.sessions[id]
	if !ok {
		return fmt.Errorf("session %q: %w", id, ErrNotFound)
	}

	wanted := ""
	if role != "" {
		wanted = "role=" + role
	}

	previous := roleLabels(s.Asserted, s.Granted)

	granted := dropPrefix(s.Granted, "role=")
	revoked := dropPrefix(s.Revoked, "role=")
	for _, p := range previous {
		if p != wanted {
			revoked = appendUnique(revoked, p)
		}
	}
	if wanted != "" {
		granted = appendUnique(granted, wanted)
	}

	s.Granted = granted
	s.Revoked = revoked
	s.Version++
	st.invalidateTokensLocked(s.ID)
	return nil
}

// invalidateTokensLocked drops every downstream token minted for the session.
// Label and tenant changes take effect immediately, and tokens issued before
// the change must not survive it (docs/reconcile.md section 5.3). The caller
// must hold st.mu.
func (st *Store) invalidateTokensLocked(id string) {
	if st.tokens != nil {
		st.tokens.RevokeForSession(id)
	}
}

func roleLabels(lists ...[]string) []string {
	var out []string
	for _, list := range lists {
		for _, l := range list {
			if strings.HasPrefix(l, "role=") {
				out = appendUnique(out, l)
			}
		}
	}
	return out
}

// appendUnique appends l to dst unless dst already contains it.
func appendUnique(dst []string, l string) []string {
	for _, have := range dst {
		if have == l {
			return dst
		}
	}
	return append(dst, l)
}

// dropPrefix returns a copy of list with every element that starts with prefix
// removed.
func dropPrefix(list []string, prefix string) []string {
	out := make([]string, 0, len(list))
	for _, l := range list {
		if !strings.HasPrefix(l, prefix) {
			out = append(out, l)
		}
	}
	return out
}
