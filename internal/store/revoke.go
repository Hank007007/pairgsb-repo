package store

// dropCachedCredential invalidates every cache entry holding credentialID.
func (c *Cache) dropCachedCredential(credentialID string) {
	c.RemoveCredential(credentialID)
}

// ReclaimCredential tears down a login that is no longer usable: it evicts the
// credential from the cache and removes it from the target database. The
// credentialID is the value returned by Adapter.CreateCredential.
func ReclaimCredential(adapter Adapter, cache *Cache, credentialID string) error {
	if credentialID == "" {
		return nil
	}
	if cache != nil {
		cache.dropCachedCredential(credentialID)
	}
	if adapter == nil {
		return nil
	}
	return adapter.DropCredential(credentialID)
}
