// Package escrow stores sealed credentials. Approval collections live in a
// separate store; this package does no authorisation of its own, callers
// decide who may act first.
package escrow

import (
	"errors"
	"sync"
)

// State is the lifecycle state of one escrow version.
type State string

const (
	// StateSealed means the version has not been handed out yet.
	StateSealed State = "sealed"
	// StateUsed means the version has already been handed out and is spent.
	StateUsed State = "used"
)

var (
	// ErrNotFound is returned when the requested version does not exist.
	ErrNotFound = errors.New("escrow: version not found")
	// ErrAlreadyUsed is returned when a version has already been unsealed.
	ErrAlreadyUsed = errors.New("escrow: version already used")
)

// Version is one sealed copy of a credential.
type Version struct {
	Number int
	Secret string
	State  State
}

// Store holds escrow records. It is safe for concurrent use.
type Store struct {
	mu   sync.Mutex
	byID map[string][]*Version
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{byID: make(map[string][]*Version)}
}

// Seal records a new version of credential id and returns its number.
func (s *Store) Seal(id, secret string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	versions := s.byID[id]
	number := len(versions) + 1
	versions = append(versions, &Version{
		Number: number,
		Secret: secret,
		State:  StateSealed,
	})
	s.byID[id] = versions
	return number, nil
}

// Version returns the version of credential id with the given number.
func (s *Store) Version(id string, number int) (*Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.versionLocked(id, number)
}

func (s *Store) versionLocked(id string, number int) (*Version, error) {
	versions := s.byID[id]
	if number < 1 || number > len(versions) {
		return nil, ErrNotFound
	}
	return versions[number-1], nil
}

// Consume atomically returns the sealed version of credential id and marks
// it as used. Concurrent calls are serialised: at most one caller ever
// receives the secret, every later caller gets ErrAlreadyUsed, and a missing
// version yields ErrNotFound.
func (s *Store) Consume(id string, number int) (*Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	version, err := s.versionLocked(id, number)
	if err != nil {
		return nil, err
	}
	if version.State == StateUsed {
		return nil, ErrAlreadyUsed
	}
	version.State = StateUsed
	return version, nil
}
