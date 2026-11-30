package authz

import (
	"sort"
	"strconv"
	"strings"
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

// Get returns a cached decision for the request. It uses the cache's current
// policy-set version and an empty context.
func (c *DecisionCache) Get(principal, action, resource string) (Decision, bool) {
	if c == nil {
		return Decision{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	d, ok := c.entries[cacheKey(c.version, principal, action, resource, nil)]
	return d, ok
}

func (c *DecisionCache) get(version, principal, action, resource string, ctx policy.Context) (Decision, bool) {
	if c == nil {
		return Decision{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	d, ok := c.entries[cacheKey(version, principal, action, resource, ctx)]
	return d, ok
}

// Put records a decision for the request using the cache's current
// policy-set version and an empty context.
func (c *DecisionCache) Put(principal, action, resource string, d Decision) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey(c.version, principal, action, resource, nil)] = d
}

func (c *DecisionCache) put(version, principal, action, resource string, ctx policy.Context, d Decision) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey(version, principal, action, resource, ctx)] = d
}

// SetVersion records the policy-set version currently in effect. Entries
// from older versions are dropped.
func (c *DecisionCache) SetVersion(v string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.version != v {
		c.version = v
		c.entries = make(map[string]Decision)
	}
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

func cacheKey(version, principal, action, resource string, ctx policy.Context) string {
	var b strings.Builder
	writePart := func(s string) {
		b.WriteString(strconv.Itoa(len(s)))
		b.WriteByte(':')
		b.WriteString(s)
	}

	writePart(version)
	writePart(principal)
	writePart(policy.NormalizeAction(action))
	writePart(resource)

	keys := make([]string, 0, len(ctx))
	for k := range ctx {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	b.WriteString(strconv.Itoa(len(keys)))
	b.WriteByte(':')
	for _, k := range keys {
		writePart(k)
		vals := append([]string(nil), ctx[k]...)
		sort.Strings(vals)
		b.WriteString(strconv.Itoa(len(vals)))
		b.WriteByte(':')
		for _, v := range vals {
			writePart(v)
		}
	}
	return b.String()
}
