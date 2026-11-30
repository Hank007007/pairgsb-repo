// Package session issues and consumes the single-use challenges that bind a
// WebAuthn ceremony to a user and a purpose.
package session

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// Purpose is the ceremony a challenge was issued for.
type Purpose string

const (
	// PurposeRegister marks a challenge issued for registration.
	PurposeRegister Purpose = "register"
	// PurposeLogin marks a challenge issued for login (assertion).
	PurposeLogin Purpose = "login"
)

// ChallengeTTL is the maximum age of an issued challenge.
const ChallengeTTL = 5 * time.Minute

var (
	// ErrNotFound reports a challenge that was never issued for the user or
	// has already been consumed.
	ErrNotFound = errors.New("session: challenge not found")
	// ErrPurpose reports a challenge issued for a different ceremony.
	ErrPurpose = errors.New("session: challenge purpose mismatch")
	// ErrMismatch reports a challenge value that does not match the issued one.
	ErrMismatch = errors.New("session: challenge mismatch")
	// ErrExpired reports a challenge older than ChallengeTTL.
	ErrExpired = errors.New("session: challenge expired")
	// ErrRand reports a failure to generate a challenge value.
	ErrRand = errors.New("session: cannot generate challenge")
)

type entry struct {
	value   string
	purpose Purpose
	issued  int64 // Unix seconds
}

// Store holds issued challenges. The zero value is not usable; construct one
// with NewStore.
type Store struct {
	mu      sync.Mutex
	entries map[string]*entry

	// Now supplies the current time. When nil, time.Now is used.
	Now func() time.Time
	// Rand supplies randomness for challenge values. When nil, crypto/rand is
	// used.
	Rand io.Reader
}

// NewStore returns an empty challenge store.
func NewStore() *Store {
	return &Store{entries: make(map[string]*entry)}
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Store) random() io.Reader {
	if s.Rand != nil {
		return s.Rand
	}
	return rand.Reader
}

// Issue generates a fresh challenge for userID and purpose.
func (s *Store) Issue(userID string, purpose Purpose) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("%w: empty user", ErrRand)
	}
	buf := make([]byte, 32)
	if _, err := io.ReadFull(s.random(), buf); err != nil {
		return "", fmt.Errorf("%w: %v", ErrRand, err)
	}
	value := base64.RawURLEncoding.EncodeToString(buf)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		s.entries = make(map[string]*entry)
	}
	s.entries[userID] = &entry{
		value:   value,
		purpose: purpose,
		issued:  s.now().Unix(),
	}
	return value, nil
}

// Consume checks the challenge submitted for userID and purpose, runs verify,
// and retires the challenge.
//
// verify performs the remaining ceremony checks. The returned error is the
// verify error, if any.
func (s *Store) Consume(userID string, purpose Purpose, value string, verify func() error) error {
	s.mu.Lock()
	e, ok := s.entries[userID]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	if e.purpose != purpose {
		s.mu.Unlock()
		return ErrPurpose
	}
	if subtle.ConstantTimeCompare([]byte(e.value), []byte(value)) != 1 {
		s.mu.Unlock()
		return ErrMismatch
	}
	if s.expired(e) {
		s.mu.Unlock()
		return ErrExpired
	}
	s.mu.Unlock()

	if verify != nil {
		if err := verify(); err != nil {
			return err
		}
	}

	s.mu.Lock()
	delete(s.entries, userID)
	s.mu.Unlock()
	return nil
}

func (s *Store) expired(e *entry) bool {
	age := time.Duration(s.now().Unix() - e.issued)
	return age > ChallengeTTL
}
