package bastion

import (
	"sync"
	"time"
)

// Decision is a cached authorization result together with the moment it was
// produced.
type Decision struct {
	Result    Result
	DecidedAt time.Time
}

// DecisionCache memoises authorization results. Entries older than ttl are
// treated as misses.
type DecisionCache struct {
	mu      sync.RWMutex
	ttl     time.Duration
	entries map[string]Decision
}

// NewDecisionCache returns a cache whose entries live for ttl. A non-positive
// ttl means entries never expire.
func NewDecisionCache(ttl time.Duration) *DecisionCache {
	return &DecisionCache{ttl: ttl, entries: map[string]Decision{}}
}

func (c *DecisionCache) key(user, host string) string {
	return user + "\x00" + host
}

// Get returns a cached decision when one is present and fresh.
func (c *DecisionCache) Get(user, host string, now time.Time) (Decision, bool) {
	c.mu.RLock()
	d, ok := c.entries[c.key(user, host)]
	c.mu.RUnlock()
	if !ok {
		return Decision{}, false
	}
	if c.ttl > 0 && now.Sub(d.DecidedAt) > c.ttl {
		c.mu.Lock()
		delete(c.entries, c.key(user, host))
		c.mu.Unlock()
		return Decision{}, false
	}
	return d, true
}

// Put stores a decision.
func (c *DecisionCache) Put(user, host string, d Decision) {
	if d.DecidedAt.IsZero() {
		d.DecidedAt = time.Now()
	}
	c.mu.Lock()
	c.entries[c.key(user, host)] = d
	c.mu.Unlock()
}

// Invalidate drops every cached decision.
func (c *DecisionCache) Invalidate() {
	c.mu.Lock()
	c.entries = map[string]Decision{}
	c.mu.Unlock()
}

// Len reports the number of cached entries.
func (c *DecisionCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}
