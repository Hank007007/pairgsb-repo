// Package cache holds compiled queries for reuse.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"

	"dollarveil/internal/filter"
)

// Key identifies the compiled form of a filter within one collection scope.
// Queries are keyed by collection name and the canonical digest of the
// filter. Tenant-scoped callers must use TenantKey so entries never cross
// tenants (docs/ops.md §5.1, §5.6, §5.7).
func Key(collection string, canonical *filter.Value) string {
	sum := sha256.Sum256([]byte(filter.Format(canonical)))
	return collection + ":" + hex.EncodeToString(sum[:])
}

// TenantKey derives the cache key from exactly the three inputs required by
// docs/ops.md §5.7: the tenant id, the collection name, and a digest of the
// canonical filter form. The tenant id is part of the key material, so the
// same collection and filter issued by two tenants never share an entry.
// Tenant and collection names use the restricted alphabet
// A-Za-z0-9._- (docs/ops.md §7.3), so the ":" separators are unambiguous.
func TenantKey(tenant, collection string, canonical *filter.Value) string {
	return tenant + ":" + Key(collection, canonical)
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
