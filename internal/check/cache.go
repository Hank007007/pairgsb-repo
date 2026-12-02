package check

import "sync"

type cacheKey struct {
	schemaVersion string
	storeVersion  int64
	objectType    string
	objectID      string
	permission    string
	subject       string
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

// key builds the cache key for a request. Per spec section 7.2 the key
// covers the object type and id, the permission, the normalized subject
// (usersets and wildcards in canonical form), the schema version and the
// tuple-store version. When either version changes the old key can never
// hit, so revocations and schema edits are re-evaluated.
func key(schemaVersion string, storeVersion int64, req Request) cacheKey {
	return cacheKey{
		schemaVersion: schemaVersion,
		storeVersion:  storeVersion,
		objectType:    req.Object.Type,
		objectID:      req.Object.ID,
		permission:    req.Permission,
		subject:       req.Subject.String(),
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
