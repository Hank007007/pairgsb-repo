package keys

import (
	"errors"
	"sync"

	"claimthaw/internal/envelope"
)

var (
	ErrKeyNotFound  = errors.New("keys: key not found")
	ErrDuplicateKey = errors.New("keys: duplicate kid for issuer")
	ErrInvalidKey   = errors.New("keys: issuer and kid must be set")
)

// Registry holds verification keys grouped by issuer.
type Registry struct {
	mu       sync.RWMutex
	byIssuer map[string]map[string]envelope.Key
	order    []string
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{byIssuer: make(map[string]map[string]envelope.Key)}
}

// Add registers key under its issuer and kid. Adding a second key with the
// same kid to the same issuer is an error.
func (r *Registry) Add(key envelope.Key) error {
	if key.Issuer == "" || key.KID == "" {
		return ErrInvalidKey
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	byKid, ok := r.byIssuer[key.Issuer]
	if !ok {
		byKid = make(map[string]envelope.Key)
		r.byIssuer[key.Issuer] = byKid
		r.order = append(r.order, key.Issuer)
	}
	if _, exists := byKid[key.KID]; exists {
		return ErrDuplicateKey
	}
	byKid[key.KID] = key
	return nil
}

// Resolve returns the key identified by kid that should be used for issuer.
func (r *Registry) Resolve(issuer, kid string) (envelope.Key, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	byKid, ok := r.byIssuer[issuer]
	if !ok {
		return envelope.Key{}, ErrKeyNotFound
	}
	k, ok := byKid[kid]
	if !ok {
		return envelope.Key{}, ErrKeyNotFound
	}
	return k, nil
}

// Len reports how many issuers are registered.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.order)
}
