package store

import (
	"sync"
	"time"
)

// Record is one issued key as stored on the server side.
//
// Only a digest of the secret is kept; the secret itself is never stored.
type Record struct {
	Tenant        string
	Env           string
	ID            string
	Digest        string
	PepperVersion int
	Scopes        []string
	Wildcards     []string
	ExpiresAt     time.Time
	GraceUntil    time.Time
	Revoked       bool
	Epoch         uint64
}

// Index is an in-process index of records keyed by env and id, together with a
// per-tenant epoch counter.
type Index struct {
	mu     sync.Mutex
	byKey  map[string]Record
	epochs map[string]uint64
	cache  map[string]Record
}

// New returns an empty index.
func New() *Index {
	return &Index{
		byKey:  make(map[string]Record),
		epochs: make(map[string]uint64),
		cache:  make(map[string]Record),
	}
}

func indexKey(env, id string) string {
	return env + "/" + id
}

// Put stores a record.
func (ix *Index) Put(r Record) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	r.Epoch = ix.epochs[r.Tenant]
	ix.byKey[indexKey(r.Env, r.ID)] = r
}

// Lookup returns the record for env and id.
func (ix *Index) Lookup(env, id string) (Record, bool) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	k := indexKey(env, id)
	if r, ok := ix.cache[k]; ok {
		return r, true
	}
	r, ok := ix.byKey[k]
	if ok {
		ix.cache[k] = r
	}
	return r, ok
}

// Revoke removes the key with the given env and id and bumps the epoch of the
// tenant that owned it.
func (ix *Index) Revoke(env, id string) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	k := indexKey(env, id)
	if r, ok := ix.byKey[k]; ok {
		ix.epochs[r.Tenant]++
	}
	delete(ix.byKey, k)
}

// Epoch returns the current epoch for a tenant.
func (ix *Index) Epoch(tenant string) uint64 {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	return ix.epochs[tenant]
}
