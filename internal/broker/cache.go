package broker

import (
	"sort"
	"strconv"
	"sync"
	"time"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

// CacheKey identifies a decision that can be reused. Per the authorization
// rules an entry is scoped by policy version, action and the full evaluated
// subject (mapped ids, the complete group set, exe and cgroup); two requests
// that differ in any of these must never share an entry.
type CacheKey struct {
	Version uint64
	Uid     uint32
	Gid     uint32
	Groups  string
	Exe     string
	Cgroup  string
	Action  string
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

// Key builds the subject/action part of the key for a decision. The policy
// version is stamped by the dispatcher from the installed policy.
func Key(subj peer.Subject, action string) CacheKey {
	return CacheKey{
		Uid:    subj.Uid,
		Gid:    subj.Gid,
		Groups: encodeGroups(subj.Groups),
		Exe:    subj.Exe,
		Cgroup: subj.Cgroup,
		Action: action,
	}
}

// encodeGroups renders the complete supplementary group set as a canonical
// string for use in a map key. Membership is a set, so order does not matter;
// the list is never truncated.
func encodeGroups(groups []uint32) string {
	if len(groups) == 0 {
		return ""
	}
	sorted := append([]uint32(nil), groups...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	var encoded []byte
	for i, group := range sorted {
		if i > 0 {
			encoded = append(encoded, ',')
		}
		encoded = strconv.AppendUint(encoded, uint64(group), 10)
	}
	return string(encoded)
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
