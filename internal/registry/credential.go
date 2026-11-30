// Package registry stores registered WebAuthn credentials.
package registry

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	// ErrNotFound reports a credential that is not registered.
	ErrNotFound = errors.New("registry: credential not found")
	// ErrDuplicate reports a credential ID that is already registered.
	ErrDuplicate = errors.New("registry: credential already registered")
	// ErrSignCount reports a signature counter that did not advance.
	ErrSignCount = errors.New("registry: signature counter did not advance")
)

// Credential is a registered WebAuthn credential.
type Credential struct {
	ID           string
	UserID       string
	PublicKey    []byte
	Alg          int
	SignCount    uint32
	Transports   []string
	RequireUV    bool
	UserHandle   []byte
	Discoverable bool
	LastUsed     time.Time
}

// Memory is an in-memory credential registry. It is safe for concurrent use.
type Memory struct {
	mu    sync.RWMutex
	byID  map[string]*Credential
	clock func() time.Time
}

// NewMemory returns an empty registry.
func NewMemory() *Memory {
	return &Memory{byID: make(map[string]*Credential), clock: time.Now}
}

// SetClock overrides the clock used to stamp LastUsed.
func (m *Memory) SetClock(clock func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if clock == nil {
		clock = time.Now
	}
	m.clock = clock
}

// Register adds a credential to the registry.
func (m *Memory) Register(c *Credential) error {
	if c == nil || c.ID == "" {
		return fmt.Errorf("%w: empty credential ID", ErrNotFound)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.byID == nil {
		m.byID = make(map[string]*Credential)
	}
	if _, ok := m.byID[c.ID]; ok {
		return ErrDuplicate
	}
	stored := *c
	stored.PublicKey = append([]byte(nil), c.PublicKey...)
	stored.Transports = append([]string(nil), c.Transports...)
	stored.UserHandle = append([]byte(nil), c.UserHandle...)
	m.byID[c.ID] = &stored
	return nil
}

// GetByID returns the credential with the given ID.
func (m *Memory) GetByID(id string) (*Credential, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *c
	copy.PublicKey = append([]byte(nil), c.PublicKey...)
	copy.Transports = append([]string(nil), c.Transports...)
	copy.UserHandle = append([]byte(nil), c.UserHandle...)
	return &copy, nil
}

// AdvanceCounter records a new signature counter for the credential.
func (m *Memory) AdvanceCounter(id string, newCount uint32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.byID[id]
	if !ok {
		return ErrNotFound
	}
	if newCount != 0 && newCount <= c.SignCount {
		return ErrSignCount
	}
	if newCount != 0 {
		c.SignCount = newCount
	}
	c.LastUsed = m.clock()
	return nil
}

// Touch updates the last-used timestamp of the credential.
func (m *Memory) Touch(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.byID[id]
	if !ok {
		return ErrNotFound
	}
	c.LastUsed = m.clock()
	return nil
}
