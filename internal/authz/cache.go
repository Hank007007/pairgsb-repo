package authz

import (
	"sync"

	"iamweave/internal/policy"
)

// Decision is the outcome of one authorization evaluation.
type Decision struct {
	Allowed         bool
	MatchedPolicyID string
}

// DecisionCache memoises decisions so the console's repeated simulations do
// not re-run every layer.
type DecisionCache struct {
	mu      sync.Mutex
	entries map[string]Decision
	version string
}

// NewDecisionCache returns an empty cache.
func NewDecisionCache() *DecisionCache {
	return &DecisionCache{entries: make(map[string]Decision)}
}

// Get returns a cached decision for the request.
func (c *DecisionCache) Get(principal, action, resource string) (Decision, bool) {
	if c == nil {
		return Decision{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	d, ok := c.entries[cacheKey(principal, action, resource)]
	return d, ok
}

// Put records a decision for the request.
func (c *DecisionCache) Put(principal, action, resource string, d Decision) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey(principal, action, resource)] = d
}

// SetVersion records the policy-set version currently in effect.
func (c *DecisionCache) SetVersion(v string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.version = v
}

// Clear drops every cached decision.
func (c *DecisionCache) Clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[string]Decision)
}

// Len reports how many decisions are cached.
func (c *DecisionCache) Len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

func cacheKey(principal, action, resource string) string {
	return principal + "\x00" + policy.NormalizeAction(action) + "\x00" + resource
}
