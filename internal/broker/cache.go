package broker

import (
	"sync"
	"time"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

// CacheKey identifies a decision that can be reused.
type CacheKey struct {
	Uid    uint32
	Action string
}

// Cache stores previously computed decisions.
type Cache struct {
	mu      sync.Mutex
	entries map[CacheKey]cacheEntry
	hits    uint64
	misses  uint64
	ttl     time.Duration
	now     func() time.Time
}

type cacheEntry struct {
	decision policy.Decision
	at       time.Time
}

// NewCache returns a cache with the given entry lifetime.
func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		entries: make(map[CacheKey]cacheEntry),
		ttl:     ttl,
		now:     time.Now,
	}
}

// Key builds the key under which a decision for subj and action is stored.
func Key(subj peer.Subject, action string) CacheKey {
	return CacheKey{Uid: subj.Uid, Action: action}
}

// Lookup returns a cached decision when one exists and is fresh.
func (c *Cache) Lookup(key CacheKey) (policy.Decision, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ent, ok := c.entries[key]
	if !ok {
		c.misses++
		return policy.Decision{}, false
	}
	if c.ttl > 0 && c.now().Sub(ent.at) > c.ttl {
		delete(c.entries, key)
		c.misses++
		return policy.Decision{}, false
	}
	c.hits++
	return ent.decision, true
}

// Store records a decision.
func (c *Cache) Store(key CacheKey, dec policy.Decision) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{decision: dec, at: c.now()}
}

// Invalidate drops every cached decision.
func (c *Cache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[CacheKey]cacheEntry)
}

// Stats reports cache hits and misses since construction.
func (c *Cache) Stats() (hits, misses uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}

// Len reports the number of live entries.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
