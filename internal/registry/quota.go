package registry

import "sync"

// DefaultQuota is the number of active series a single tenant may hold.
const DefaultQuota = 500

// quotaKey identifies one (tenant, metric name) bucket. Quota is enforced per
// tenant and per metric name, never per metric name across tenants.
type quotaKey struct {
	tenant string
	name   string
}

// Quota tracks how many series each tenant currently holds.
type Quota struct {
	mu     sync.Mutex
	limit  int
	counts map[quotaKey]int
}

// NewQuota returns a quota that allows limit active series per tenant.
func NewQuota(limit int) *Quota {
	return &Quota{
		limit:  limit,
		counts: make(map[quotaKey]int),
	}
}

// Limit reports the per tenant series limit.
func (q *Quota) Limit() int {
	return q.limit
}

// Allow records one more series for the tenant and reports whether the
// tenant is still within its limit.
func (q *Quota) Allow(tenant, name string) bool {
	return q.TryAcquire(tenant, name)
}

// TryAcquire atomically reserves one series slot for the tenant's metric name
// and reports whether the reservation fit inside the limit. A false result
// changes nothing.
func (q *Quota) TryAcquire(tenant, name string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	key := quotaKey{tenant: tenant, name: name}
	if q.counts[key] >= q.limit {
		return false
	}
	q.counts[key]++
	return true
}

// Release returns one series to the tenant's pool.
func (q *Quota) Release(tenant, name string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	key := quotaKey{tenant: tenant, name: name}
	if q.counts[key] <= 1 {
		delete(q.counts, key)
		return
	}
	q.counts[key]--
}

// Used reports the number of series currently counted against tenant.
func (q *Quota) Used(tenant string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	total := 0
	for key, count := range q.counts {
		if key.tenant == tenant {
			total += count
		}
	}
	return total
}
