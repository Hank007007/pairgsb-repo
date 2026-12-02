package store

import (
	"strings"
	"sync"
	"time"
)

// safetyMargin keeps callers from receiving a credential that expires while the
// response is still in flight.
const safetyMargin = 15 * time.Second

// Cache is the in-process credential cache described in docs/lease-design.md §5.
type Cache struct {
	mu      sync.Mutex
	entries map[string]CachedCredential
	now     func() time.Time
}

// CachedCredential is a credential together with the policy revision it was
// minted under.
type CachedCredential struct {
	Role     string
	Backend  string
	TTL      time.Duration
	Revision string
	Cred     Credential
}

// NewCache returns an empty cache using the wall clock.
func NewCache() *Cache {
	return &Cache{entries: map[string]CachedCredential{}, now: time.Now}
}

// SetClock overrides the cache clock for tests.
func (c *Cache) SetClock(now func() time.Time) {
	c.mu.Lock()
	c.now = now
	c.mu.Unlock()
}

// cacheKey identifies a reusable credential by role, backend, policy revision,
// and TTL.
func cacheKey(role, backend, revision string, ttl time.Duration) string {
	return strings.Join([]string{role, backend, revision, ttl.String()}, "|")
}

// Lookup returns a live credential for the key, if one is cached.
func (c *Cache) Lookup(role, backend, revision string, ttl time.Duration) (Credential, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := cacheKey(role, backend, revision, ttl)
	entry, ok := c.entries[key]
	if !ok {
		return Credential{}, false
	}
	if !c.now().Before(entry.Cred.ExpiresAt().Add(-safetyMargin)) {
		delete(c.entries, key)
		return Credential{}, false
	}
	return entry.Cred, true
}

// Put stores a credential for the key, replacing any previous entry.
func (c *Cache) Put(role, backend, revision string, ttl time.Duration, cred Credential) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey(role, backend, revision, ttl)] = CachedCredential{
		Role:     role,
		Backend:  backend,
		TTL:      ttl,
		Revision: revision,
		Cred:     cred,
	}
}

// Remove drops the entry for the key.
func (c *Cache) Remove(role, backend, revision string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, cacheKey(role, backend, revision, ttl))
}

// RemoveCredential drops every entry holding the given credential id.
func (c *Cache) RemoveCredential(credentialID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, e := range c.entries {
		if e.Cred.ID == credentialID {
			delete(c.entries, k)
		}
	}
}

// Len reports the number of cached entries.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Snapshots returns a copy of the cached entries.
func (c *Cache) Snapshots() []CachedCredential {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]CachedCredential, 0, len(c.entries))
	for _, e := range c.entries {
		out = append(out, e)
	}
	return out
}
