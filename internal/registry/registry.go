package registry

import (
	"fmt"
	"sync"
	"time"

	"exposieve/internal/model"
)

// TenantLabel is the label name every stored sample carries. Its value is the
// tenant the sample was pushed for.
const TenantLabel = "tenant"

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

// Add stores samples for a tenant and returns how many were written.
func (r *Registry) Add(tenant string, samples []model.Sample) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	written := 0
	now := r.now()
	for _, s := range samples {
		labels := make(model.Labels, len(s.Labels), len(s.Labels)+1)
		copy(labels, s.Labels)
		if _, ok := labels.Get(TenantLabel); !ok {
			labels = append(labels, model.Label{Name: TenantLabel, Value: tenant})
		}

		key := model.SeriesKey(s.Name, labels)
		if r.quota != nil {
			if !r.quota.Allow(tenant, s.Name) {
				return written, fmt.Errorf("quota exceeded")
			}
		}

		r.series[key] = &Series{
			Key:       key,
			Name:      s.Name,
			Help:      s.Help,
			Type:      s.NormalizedType(),
			Labels:    labels,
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

	cutoff := r.now().Unix() - int64(olderThan/time.Second)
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
