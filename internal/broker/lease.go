// Package broker implements lease issuance, renewal, and revocation.
// See docs/lease-design.md §4 and §6.
package broker

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"credlease-vend/internal/policy"
	"credlease-vend/internal/store"
)

// Errors surfaced to the API layer.
var (
	ErrRoleNotFound  = errors.New("broker: role not found")
	ErrNotAuthorized = errors.New("broker: identity not allowed for role")
	ErrRenewDisabled = errors.New("broker: role does not permit renewal")
	ErrLeaseNotFound = errors.New("broker: lease not found")
	ErrQuotaExceeded = errors.New("broker: concurrent lease limit reached")
	ErrInvalidTTL    = errors.New("broker: invalid ttl")
)

// Lease is a record of one issued credential.
type Lease struct {
	ID           string        `json:"lease_id"`
	Role         string        `json:"role"`
	Backend      string        `json:"backend"`
	Username     string        `json:"username,omitempty"`
	Password     string        `json:"password,omitempty"`
	Identity     string        `json:"identity"`
	CredentialID string        `json:"-"`
	TTL          time.Duration `json:"-"`
	IssuedAt     time.Time     `json:"issued_at"`
	ExpiresAt    time.Time     `json:"expires_at"`
}

// Request describes a new lease.
type Request struct {
	Role   string
	TTL    time.Duration
	TTLSet bool
}

// RenewRequest describes a renewal.
type RenewRequest struct {
	TTL    time.Duration
	TTLSet bool
}

// Broker issues, renews, and revokes leases.
type Broker struct {
	policies *policy.Store
	adapters *store.Registry
	cache    *store.Cache

	mu     sync.Mutex
	leases map[string]*Lease
	seq    int
	now    func() time.Time
}

// New builds a broker over the given policy store, adapter registry, and cache.
func New(policies *policy.Store, adapters *store.Registry, cache *store.Cache) *Broker {
	return &Broker{
		policies: policies,
		adapters: adapters,
		cache:    cache,
		leases:   map[string]*Lease{},
		now:      time.Now,
	}
}

// SetClock overrides the broker clock for tests.
func (b *Broker) SetClock(now func() time.Time) {
	b.mu.Lock()
	b.now = now
	b.mu.Unlock()
}

// Issue creates a lease for the identity (§4.1, §4.2).
func (b *Broker) Issue(identity Identity, req Request) (*Lease, error) {
	snap := b.policies.Snapshot()
	role, ok := snap.Role(req.Role)
	if !ok {
		return nil, ErrRoleNotFound
	}
	if !principalAllowed(identity.Workload, role.AllowedWorkloads) {
		return nil, ErrNotAuthorized
	}
	if req.TTLSet && req.TTL <= 0 {
		return nil, ErrInvalidTTL
	}
	adapter, err := b.adapters.Get(role.Backend)
	if err != nil {
		return nil, err
	}

	ttl := effectiveTTL(req, role.MaxTTL)

	b.mu.Lock()
	defer b.mu.Unlock()

	if role.MaxLeasesPerIdentity > 0 {
		active := 0
		now := b.now().UTC()
		for _, l := range b.leases {
			if l.Role == role.Name && l.Identity == identity.Workload && l.ExpiresAt.After(now) {
				active++
			}
		}
		if active >= role.MaxLeasesPerIdentity {
			return nil, ErrQuotaExceeded
		}
	}

	cred, err := b.obtainCredential(role, identity, adapter, ttl)
	if err != nil {
		return nil, err
	}

	now := b.now().UTC()
	b.seq++
	lease := &Lease{
		ID:           fmt.Sprintf("lease-%d", b.seq),
		Role:         role.Name,
		Backend:      role.Backend,
		Username:     cred.Username,
		Password:     cred.Password,
		Identity:     identity.Workload,
		CredentialID: cred.ID,
		TTL:          ttl,
		IssuedAt:     now,
		ExpiresAt:    now.Add(ttl),
	}
	b.leases[lease.ID] = lease
	out := *lease
	return &out, nil
}

// obtainCredential returns a cached login when one is reusable, otherwise asks
// the adapter to create a new one and caches it (§5.3).
func (b *Broker) obtainCredential(role *policy.Role, identity Identity, adapter store.Adapter, ttl time.Duration) (store.Credential, error) {
	if cred, ok := b.cache.Lookup(role.Name, role.Backend, role.Revision, ttl); ok {
		return cred, nil
	}
	cred, err := adapter.CreateCredential(store.CreateSpec{
		Role:     role.Name,
		Backend:  role.Backend,
		TTL:      ttl,
		Revision: role.Revision,
		Identity: identity.Workload,
	})
	if err != nil {
		return store.Credential{}, err
	}
	b.cache.Put(role.Name, role.Backend, role.Revision, ttl, cred)
	return cred, nil
}

// Renew recalculates the lifetime against the current policy snapshot.
func (b *Broker) Renew(id string, req RenewRequest) (*Lease, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	lease, ok := b.leases[id]
	if !ok {
		return nil, ErrLeaseNotFound
	}
	now := b.now().UTC()
	if !lease.ExpiresAt.After(now) {
		delete(b.leases, id)
		return nil, ErrLeaseNotFound
	}

	snap := b.policies.Snapshot()
	role, ok := snap.Role(lease.Role)
	if !ok {
		return nil, ErrRoleNotFound
	}
	if !role.AllowRenew {
		return nil, ErrRenewDisabled
	}
	if req.TTLSet && req.TTL <= 0 {
		return nil, ErrInvalidTTL
	}

	ttl := effectiveTTL(Request{TTL: req.TTL, TTLSet: req.TTLSet}, role.MaxTTL)
	adapter, err := b.adapters.Get(role.Backend)
	if err != nil {
		return nil, err
	}
	if err := adapter.ExtendCredential(lease.CredentialID, ttl); err != nil {
		return nil, err
	}

	lease.TTL = ttl
	lease.ExpiresAt = now.Add(ttl)
	lease.IssuedAt = now
	out := *lease
	return &out, nil
}

// Revoke removes the lease and reclaims its credential (§6.1).
func (b *Broker) Revoke(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	lease, ok := b.leases[id]
	if !ok {
		return ErrLeaseNotFound
	}
	adapter, err := b.adapters.Get(lease.Backend)
	if err != nil {
		return err
	}
	if err := store.ReclaimCredential(adapter, b.cache, lease.CredentialID); err != nil {
		return err
	}
	delete(b.leases, id)
	return nil
}

// Lookup returns a copy of a lease, if present.
func (b *Broker) Lookup(id string) (Lease, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	l, ok := b.leases[id]
	if !ok {
		return Lease{}, false
	}
	return *l, true
}

// Leases returns copies of all live leases.
func (b *Broker) Leases() []Lease {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Lease, 0, len(b.leases))
	for _, l := range b.leases {
		out = append(out, *l)
	}
	return out
}

// effectiveTTL applies min(requested, max) per §4.1. With no requested TTL the
// role maximum is used.
func effectiveTTL(req Request, roleMax time.Duration) time.Duration {
	if !req.TTLSet {
		return roleMax
	}
	if req.TTL < roleMax {
		return req.TTL
	}
	return roleMax
}
