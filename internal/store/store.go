// Package store provides a small in-memory account index.
package store

import (
	"errors"
	"sort"
	"sync"
)

// ErrExists is returned when a lookup key is already present.
var ErrExists = errors.New("lookup key already exists")

// Account is an indexed account identity.
type Account struct {
	Key         string
	Local       string
	Domain      string
	Handle      string
	DisplayName string
	Email       string
}

// Invite is a pending invitation.
type Invite struct {
	ID         string
	Email      string
	Normalized string
	Handle     string
	Status     string
}

// Store is an in-memory account and invitation index.
type Store struct {
	mu       sync.RWMutex
	accounts map[string]*Account
	invites  map[string]*Invite
	seq      int
	path     string
}

// New returns an empty store.
func New() *Store {
	return &Store{
		accounts: make(map[string]*Account),
		invites:  make(map[string]*Invite),
	}
}

// Exists reports whether key is already indexed.
func (s *Store) Exists(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.accounts[key]
	return ok
}

// Put indexes an account, returning ErrExists if the key is taken.
func (s *Store) Put(acc *Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[acc.Key]; ok {
		return ErrExists
	}
	cp := *acc
	s.accounts[acc.Key] = &cp
	return nil
}

// Get returns the account for key, if any.
func (s *Store) Get(key string) (*Account, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	acc, ok := s.accounts[key]
	if !ok {
		return nil, false
	}
	cp := *acc
	return &cp, true
}

// Keys returns all lookup keys in sorted order.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.accounts))
	for k := range s.accounts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ReplaceKey moves an account from oldKey to newKey. It is used by
// maintenance tooling that rewrites index keys.
func (s *Store) ReplaceKey(oldKey, newKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	acc, ok := s.accounts[oldKey]
	if !ok {
		return errors.New("account not found")
	}
	if oldKey == newKey {
		acc.Key = newKey
		return nil
	}
	if _, taken := s.accounts[newKey]; taken {
		return ErrExists
	}
	delete(s.accounts, oldKey)
	acc.Key = newKey
	s.accounts[newKey] = acc
	return nil
}

// SetPath records the file this store is backed by. Save is a no-op until a
// path is set.
func (s *Store) SetPath(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.path = path
}

// Save writes the store to its backing file, if one is configured.
func (s *Store) Save() error {
	s.mu.RLock()
	path := s.path
	s.mu.RUnlock()
	if path == "" {
		return nil
	}
	return s.SaveFile(path)
}

// AddInvite records a pending invitation and returns its identifier.
func (s *Store) AddInvite(inv *Invite) *Invite {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	cp := *inv
	cp.ID = "inv_" + itoa(s.seq)
	cp.Status = "pending"
	s.invites[cp.ID] = &cp
	out := cp
	return &out
}

// Invite returns a pending invitation by identifier.
func (s *Store) Invite(id string) (*Invite, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inv, ok := s.invites[id]
	if !ok {
		return nil, false
	}
	cp := *inv
	return &cp, true
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
