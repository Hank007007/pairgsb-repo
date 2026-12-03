package render

import "sync"

// Cache records completed outputs by dedupe key.
type Cache struct {
	mu      sync.RWMutex
	entries map[string]string
}

// NewCache returns an empty Cache.
func NewCache() *Cache {
	return &Cache{entries: make(map[string]string)}
}

// Get looks up the output path stored for key.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	path, ok := c.entries[key]
	return path, ok
}

// Put records the output path for key.
func (c *Cache) Put(key, path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = path
}
