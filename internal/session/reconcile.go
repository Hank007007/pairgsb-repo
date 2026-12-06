package session

import (
	"sort"
	"strings"
	"sync"
)

// Reconciler combines a session's label sources into an effective label set.
//
// Results are memoised per session id and session version, so a caller that
// mutates a session must advance its version for the change to be observed.
type Reconciler struct {
	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	version uint64
	labels  []string
}

// NewReconciler returns an empty reconciler.
func NewReconciler() *Reconciler {
	return &Reconciler{cache: make(map[string]cacheEntry)}
}

// defaultReconciler backs the package-level Reconcile helper.
var defaultReconciler = NewReconciler()

// Reconcile returns the effective label set for s using a process-wide cache.
func Reconcile(s *Session) []string {
	return defaultReconciler.Reconcile(s)
}

// Invalidate drops any memoised result for id from the process-wide cache.
func Invalidate(id string) {
	defaultReconciler.Invalidate(id)
}

// Invalidate drops any memoised result for id.
func (r *Reconciler) Invalidate(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.cache, id)
}

// Reconcile returns the effective label set for s.
//
// The set is built per docs/reconcile.md section 2.2: asserted labels first,
// minus every revoked label, then grants that are not themselves revoked.
// Tenant labels never come from the source lists: the session's current
// tenant is the single tenant label in the result (section 3.1), so switching
// tenant replaces rather than accumulates.
func (r *Reconciler) Reconcile(s *Session) []string {
	if s == nil {
		return nil
	}

	r.mu.Lock()
	if e, ok := r.cache[s.ID]; ok && e.version == s.Version {
		out := append([]string(nil), e.labels...)
		r.mu.Unlock()
		return out
	}
	r.mu.Unlock()

	labels := reconcileLabels(s)

	r.mu.Lock()
	r.cache[s.ID] = cacheEntry{version: s.Version, labels: append([]string(nil), labels...)}
	r.mu.Unlock()

	return labels
}

func reconcileLabels(s *Session) []string {
	revoked := make(map[string]bool, len(s.Revoked))
	for _, l := range s.Revoked {
		revoked[l] = true
	}

	var out []string
	for _, l := range s.Asserted {
		if strings.HasPrefix(l, "tenant:") || revoked[l] {
			continue
		}
		out = appendUnique(out, l)
	}
	for _, l := range s.Granted {
		if strings.HasPrefix(l, "tenant:") || revoked[l] {
			continue
		}
		out = appendUnique(out, l)
	}
	if s.Tenant != "" {
		out = appendUnique(out, "tenant:"+s.Tenant)
	}
	return out
}

// Tenant returns the single tenant label in labels, or "" when there is none.
func Tenant(labels []string) string {
	for _, l := range labels {
		if strings.HasPrefix(l, "tenant:") {
			return strings.TrimPrefix(l, "tenant:")
		}
	}
	return ""
}

// Sorted returns labels in lexical order.
func Sorted(labels []string) []string {
	out := append([]string(nil), labels...)
	sort.Strings(out)
	return out
}

func contains(list []string, l string) bool {
	for _, have := range list {
		if have == l {
			return true
		}
	}
	return false
}
