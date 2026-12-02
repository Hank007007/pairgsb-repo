package cache

import (
	"strconv"
	"strings"
	"sync"
)

// Plan is the rendered selector together with the metadata the query gateway
// understands.
type Plan struct {
	Metric       string
	Query        string
	MatcherCount int
	Truncated    bool
	PolicyVer    string
}

// KeyInput carries everything a tenant request contributes to a cache key.
type KeyInput struct {
	Metric    string
	PolicyVer string
	Matchers  []KeyMatcher
}

// KeyMatcher is the cache-key view of a single label matcher.
type KeyMatcher struct {
	Key   string
	Op    string
	Value string
}

// Cache is a concurrency-safe in-process plan cache.
type Cache struct {
	mu    sync.RWMutex
	plans map[string]Plan
}

// New returns an empty plan cache.
func New() *Cache {
	return &Cache{plans: make(map[string]Plan)}
}

// Key derives the cache key for a request.
func (c *Cache) Key(in KeyInput) string {
	var b strings.Builder
	writeField := func(field string) {
		b.WriteString(strconv.Itoa(len(field)))
		b.WriteByte(':')
		b.WriteString(field)
		b.WriteByte(';')
	}
	writeField(in.Metric)
	writeField(in.PolicyVer)
	for _, m := range in.Matchers {
		writeField(m.Key)
		writeField(m.Op)
		writeField(m.Value)
	}
	return b.String()
}

// Lookup returns the cached plan for key, if present.
func (c *Cache) Lookup(key string) (Plan, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	plan, ok := c.plans[key]
	return plan, ok
}

// Store records plan under key.
func (c *Cache) Store(key string, plan Plan) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.plans[key] = plan
}

// Len reports the number of cached plans.
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.plans)
}
