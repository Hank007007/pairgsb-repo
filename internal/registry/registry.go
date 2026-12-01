package registry

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"exposieve/internal/model"
)

// TenantLabel is the label name every stored sample carries. Its value is the
// tenant the sample was pushed for.
const TenantLabel = model.TenantLabel

// ErrQuotaExceeded is returned when a batch cannot fit inside the tenant's
// quota; in that case no sample from the batch is written.
var ErrQuotaExceeded = errors.New("quota exceeded")

// Series is the stored state of one time series.
type Series struct {
	Key       string
	Name      string
	Help      string
	Type      string
	Labels    model.Labels
	Value     float64
	Timestamp int64
	UpdatedAt time.Time
}

// Registry keeps the live series of every tenant.
type Registry struct {
	mu     sync.RWMutex
	series map[string]*Series
	quota  *Quota
	now    func() time.Time
}

// New returns an empty registry that enforces the given quota.
func New(quota *Quota) *Registry {
	return &Registry{
		series: make(map[string]*Series),
		quota:  quota,
		now:    time.Now,
	}
}

// SetClock replaces the clock used for retention decisions.
func (r *Registry) SetClock(now func() time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.now = now
}

// NowMillis returns the current clock as a millisecond Unix timestamp.
func (r *Registry) NowMillis() int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.now().UnixMilli()
}

// QuotaUsed reports how many active series count against tenant.
func (r *Registry) QuotaUsed(tenant string) int {
	if r.quota == nil {
		return 0
	}
	return r.quota.Used(tenant)
}

// Add stores samples for a tenant and returns how many were written.
func (r *Registry) Add(tenant string, samples []model.Sample) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()

	type planned struct {
		sample model.Sample
		key    string
		labels model.Labels
	}
	plans := make([]planned, 0, len(samples))
	newKeys := make(map[string]struct{})
	acquired := make([]quotaKey, 0, len(samples))

	// Phase 1: canonicalize labels, stamp the authoritative tenant label and
	// check quota for genuinely new series only. Repeated pushes of an existing
	// series overwrite it and never consume additional quota.
	for _, s := range samples {
		labels := make(model.Labels, 0, len(s.Labels)+1)
		for _, l := range s.Labels {
			if l.Name == model.TenantLabel {
				continue
			}
			labels = append(labels, l)
		}
		labels = append(labels, model.Label{Name: model.TenantLabel, Value: tenant})
		labels = model.Canonicalize(labels)

		key := model.SeriesKey(s.Name, labels)
		if r.quota != nil {
			_, exists := r.series[key]
			_, plannedNew := newKeys[key]
			if !exists && !plannedNew {
				if !r.quota.TryAcquire(tenant, s.Name) {
					for _, res := range acquired {
						r.quota.Release(res.tenant, res.name)
					}
					return 0, fmt.Errorf("%w: tenant %q metric %q", ErrQuotaExceeded, tenant, s.Name)
				}
				acquired = append(acquired, quotaKey{tenant: tenant, name: s.Name})
				newKeys[key] = struct{}{}
			}
		}
		plans = append(plans, planned{sample: s, key: key, labels: labels})
	}

	// Phase 2: commit. Every reservation is already held, so writes cannot fail.
	written := 0
	for _, p := range plans {
		s := p.sample
		r.series[p.key] = &Series{
			Key:       p.key,
			Name:      s.Name,
			Help:      s.Help,
			Type:      s.NormalizedType(),
			Labels:    p.labels,
			Value:     s.Value,
			Timestamp: s.Timestamp,
			UpdatedAt: now,
		}
		written++
	}
	return written, nil
}

// Series returns every live series, in no particular order.
func (r *Registry) Series() []Series {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Series, 0, len(r.series))
	for _, s := range r.series {
		cp := *s
		cp.Labels = make(model.Labels, len(s.Labels))
		copy(cp.Labels, s.Labels)
		out = append(out, cp)
	}
	return out
}

// Prune drops series whose newest observation is older than the retention
// window and releases the corresponding quota.
func (r *Registry) Prune(olderThan time.Duration) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := r.now().UnixMilli() - olderThan.Milliseconds()
	removed := 0
	for key, s := range r.series {
		if s.Timestamp < cutoff {
			if r.quota != nil {
				r.quota.Release(tenantOf(s.Labels), s.Name)
			}
			delete(r.series, key)
			removed++
		}
	}
	return removed
}

func tenantOf(labels model.Labels) string {
	if v, ok := labels.Get(TenantLabel); ok {
		return v
	}
	return ""
}
