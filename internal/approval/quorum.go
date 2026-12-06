package approval

import (
	"crypto/ed25519"
	"sync"
)

// Roster is the set of identities that are currently allowed to approve.
// Membership can change at any time, so callers should not cache answers.
type Roster struct {
	mu   sync.RWMutex
	keys map[string]ed25519.PublicKey
}

// NewRoster returns an empty roster.
func NewRoster() *Roster {
	return &Roster{keys: make(map[string]ed25519.PublicKey)}
}

// Add registers an approver and their signing key, replacing any previous
// key for that identity.
func (r *Roster) Add(id string, pub ed25519.PublicKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.keys[id] = pub
}

// Remove takes an approver off the roster.
func (r *Roster) Remove(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.keys, id)
}

// PublicKey returns the signing key registered for id.
func (r *Roster) PublicKey(id string) (ed25519.PublicKey, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pub, ok := r.keys[id]
	return pub, ok
}

// Contains reports whether id is currently on the roster.
func (r *Roster) Contains(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.keys[id]
	return ok
}

// Satisfied reports whether the collected approvals meet the required number
// of approvers.
func Satisfied(approvals []Approval, required int) bool {
	if required <= 0 {
		return false
	}
	seen := make(map[string]struct{}, len(approvals))
	for _, a := range approvals {
		if a.Approver == "" {
			continue
		}
		seen[a.Approver] = struct{}{}
		if len(seen) >= required {
			return true
		}
	}
	return false
}

// RevalidateRoster drops approvals whose signer is no longer on the roster.
// The order of the surviving approvals is preserved.
func RevalidateRoster(approvals []Approval, roster *Roster) []Approval {
	kept := make([]Approval, 0, len(approvals))
	for _, a := range approvals {
		if roster.Contains(a.Approver) {
			kept = append(kept, a)
		}
	}
	return kept
}
