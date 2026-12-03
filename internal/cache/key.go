// Package cache holds compiled queries for reuse.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"

	"dollarveil/internal/filter"
)

// Key identifies the compiled form of a filter. Queries are cached by
// collection name and the canonical digest of the filter.
func Key(collection string, canonical *filter.Value) string {
	sum := sha256.Sum256([]byte(filter.Format(canonical)))
	return collection + ":" + hex.EncodeToString(sum[:])
}

// Store is a small in-process cache of compiled queries.
type Store struct {
	mu sync.RWMutex
	m  map[string]string
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{m: make(map[string]string)}
}

// Get returns the compiled query stored under key.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q, ok := s.m[key]
	return q, ok
}

// Put records a compiled query.
func (s *Store) Put(key, query string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = query
}

// Len reports the number of cached entries.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.m)
}
