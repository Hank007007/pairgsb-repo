package check

import "sync"

type cacheKey struct {
	objectType string
	objectID   string
	permission string
	subject    string
}

type cacheEntry struct {
	allowed bool
}

// Cache memoizes decision results.
type Cache struct {
	mu      sync.Mutex
	entries map[cacheKey]cacheEntry
}

// NewCache returns an empty cache.
func NewCache() *Cache {
	return &Cache{entries: make(map[cacheKey]cacheEntry)}
}

func key(objectType, objectID, permission, userID string) cacheKey {
	return cacheKey{
		objectType: objectType,
		objectID:   objectID,
		permission: permission,
		subject:    userID,
	}
}

func (c *Cache) get(k cacheKey) (bool, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[k]
	return e.allowed, ok
}

func (c *Cache) put(k cacheKey, allowed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[k] = cacheEntry{allowed: allowed}
}

// Invalidate drops every cached decision.
func (c *Cache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[cacheKey]cacheEntry)
}
