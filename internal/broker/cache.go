package broker

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

// CacheKey identifies a decision that can be reused. Two requests may share
// an entry only when the policy version, the action, and every field of the
// evaluated subject are identical.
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

// Key builds the key under which a decision for subj and action is stored
// under the given policy version.
func Key(subj peer.Subject, action string, version uint64) CacheKey {
	return CacheKey{
		Version: version,
		Uid:     subj.Uid,
		Gid:     subj.Gid,
		Groups:  groupsKey(subj.Groups),
		Exe:     subj.Exe,
		Cgroup:  subj.Cgroup,
		Action:  action,
	}
}

func groupsKey(groups []uint32) string {
	var b strings.Builder
	for i, g := range groups {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatUint(uint64(g), 10))
	}
	return b.String()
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
