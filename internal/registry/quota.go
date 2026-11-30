package registry

import "sync"

// DefaultQuota is the number of active series a single tenant may hold.
const DefaultQuota = 500

// Quota tracks how many series each tenant currently holds.
type Quota struct {
	mu     sync.Mutex
	limit  int
	counts map[string]int
}

// NewQuota returns a quota that allows limit active series per tenant.
func NewQuota(limit int) *Quota {
	return &Quota{
		limit:  limit,
		counts: make(map[string]int),
	}
}

// Limit reports the per tenant series limit.
func (q *Quota) Limit() int {
	return q.limit
}

// Allow records one more series for the tenant and reports whether the
// tenant is still within its limit.
func (q *Quota) Allow(tenant, name string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.counts[name] >= q.limit {
		return false
	}
	q.counts[name]++
	return true
}

// Release returns one series to the tenant's pool.
func (q *Quota) Release(tenant, name string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.counts[name] <= 1 {
		delete(q.counts, name)
		return
	}
	q.counts[name]--
}

// Used reports the number of series currently counted against tenant.
func (q *Quota) Used(tenant string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.counts[tenant]
}
