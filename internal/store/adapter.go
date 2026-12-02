package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// Credential is one database login handed out for a lease.
type Credential struct {
	ID       string
	Username string
	Password string
	Created  time.Time
	TTL      time.Duration
}

// ExpiresAt is when the credential stops being usable on the target database.
func (c Credential) ExpiresAt() time.Time {
	return c.Created.Add(c.TTL)
}

// CreateSpec describes a login the broker wants the adapter to create.
type CreateSpec struct {
	Role     string
	Backend  string
	TTL      time.Duration
	Revision string
	Identity string
	LeaseID  string
}

// Adapter is the target-database side of the broker. Implementations create,
// extend, and drop short-lived logins.
type Adapter interface {
	// Name identifies the adapter; it must match a role's `backend` field.
	Name() string
	// CreateCredential creates a fresh login and returns its details.
	CreateCredential(spec CreateSpec) (Credential, error)
	// DropCredential removes a login by the id returned from CreateCredential.
	DropCredential(credentialID string) error
	// ExtendCredential applies a new lifetime to an existing login.
	ExtendCredential(credentialID string, ttl time.Duration) error
}

// Registry maps backend names to adapters.
type Registry struct {
	mu       sync.RWMutex
	adapters map[string]Adapter
}

// NewRegistry builds an empty adapter registry.
func NewRegistry() *Registry {
	return &Registry{adapters: map[string]Adapter{}}
}

// Register adds or replaces the adapter for its Name.
func (r *Registry) Register(a Adapter) {
	r.mu.Lock()
	r.adapters[a.Name()] = a
	r.mu.Unlock()
}

// Get looks up an adapter by backend name.
func (r *Registry) Get(name string) (Adapter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.adapters[name]
	if !ok {
		return nil, fmt.Errorf("store: unknown backend %q", name)
	}
	return a, nil
}

// StubAdapter is an in-memory Adapter for tests and local runs. It records
// every create, extend, and drop so callers can observe adapter activity.
type StubAdapter struct {
	backend string

	mu       sync.Mutex
	creds    map[string]Credential
	created  []string
	extended []string
	dropped  []string
}

// NewStubAdapter returns an in-memory adapter under the given backend name.
func NewStubAdapter(backend string) *StubAdapter {
	return &StubAdapter{backend: backend, creds: map[string]Credential{}}
}

func (s *StubAdapter) Name() string { return s.backend }

func (s *StubAdapter) CreateCredential(spec CreateSpec) (Credential, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	id := newCredentialID()
	suffix, err := randomSuffix()
	if err != nil {
		return Credential{}, err
	}
	cred := Credential{
		ID:       id,
		Username: fmt.Sprintf("crl_%s_%s", sanitize(spec.Role), suffix),
		Password: fmt.Sprintf("pw-%s", suffix),
		Created:  now,
		TTL:      spec.TTL,
	}
	s.creds[id] = cred
	s.created = append(s.created, id)
	return cred, nil
}

func (s *StubAdapter) DropCredential(credentialID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.creds[credentialID]; !ok {
		return fmt.Errorf("store: credential %q not found", credentialID)
	}
	delete(s.creds, credentialID)
	s.dropped = append(s.dropped, credentialID)
	return nil
}

func (s *StubAdapter) ExtendCredential(credentialID string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cred, ok := s.creds[credentialID]
	if !ok {
		return fmt.Errorf("store: credential %q not found", credentialID)
	}
	cred.TTL = ttl
	cred.Created = time.Now().UTC()
	s.creds[credentialID] = cred
	s.extended = append(s.extended, credentialID)
	return nil
}

// Has reports whether the adapter still holds the login.
func (s *StubAdapter) Has(credentialID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.creds[credentialID]
	return ok
}

// Created returns the credential ids created so far, in order.
func (s *StubAdapter) Created() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.created...)
}

// Dropped returns the credential ids dropped so far, in order.
func (s *StubAdapter) Dropped() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.dropped...)
}

// Extended returns the credential ids extended so far, in order.
func (s *StubAdapter) Extended() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.extended...)
}

func newCredentialID() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("cred-%d", time.Now().UnixNano())
	}
	return "cred-" + hex.EncodeToString(buf)
}

func randomSuffix() (string, error) {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func sanitize(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			out = append(out, r)
		case r >= 'A' && r <= 'Z':
			out = append(out, r+('a'-'A'))
		default:
			out = append(out, '_')
		}
	}
	return string(out)
}
