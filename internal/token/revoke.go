package token

// Revoke marks a single token as no longer acceptable.
func (r *Registry) Revoke(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	t, ok := r.tokens[id]
	if !ok {
		return ErrUnknownToken
	}
	t.Revoked = true
	return nil
}

// RevokeForSession marks every token issued for sessionID as no longer
// acceptable. It is used when a session's labels are rewritten by an operator.
func (r *Registry) RevokeForSession(sessionID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, t := range r.tokens {
		if t.SessionID == sessionID {
			t.Revoked = true
		}
	}
}

// ErrUnknownToken is returned when a token id is unknown.
var ErrUnknownToken = errUnknownToken{}

type errUnknownToken struct{}

func (errUnknownToken) Error() string { return "unknown token" }
