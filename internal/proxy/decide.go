// Package proxy turns a request plus a workload identity into an allow/deny
// decision and forwards allowed requests with proxy-authored identity headers.
package proxy

import (
	"fmt"
	"sync"

	"proxident/internal/identity"
	"proxident/internal/policy"
)

// Result is the outcome of a decision.
type Result string

const (
	Allow Result = "allow"
	Deny  Result = "deny"
)

// Decision is a decision together with the rule that produced it.
type Decision struct {
	Result  Result
	RuleID  string
	Version uint64
	Reason  string
}

// Engine evaluates requests against the active policy.
type Engine struct {
	store *policy.Store
	mu    sync.Mutex
	cache map[string]Decision
}

// NewEngine returns an Engine backed by store.
func NewEngine(store *policy.Store) *Engine {
	return &Engine{
		store: store,
		cache: make(map[string]Decision),
	}
}

// InvalidateVersion drops cached decisions that were produced under a policy
// version other than version.
func (e *Engine) InvalidateVersion(version uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for k, d := range e.cache {
		if d.Version != version {
			delete(e.cache, k)
		}
	}
}

// cacheKey builds the lookup key for a decision.
func cacheKey(pol *policy.Snapshot, method, normPath string) string {
	return method + " " + normPath
}

// Decide evaluates a request for the given workload and user identity. method
// is the HTTP method and rawPath is the path as received.
func (e *Engine) Decide(workload identity.Identity, method, rawPath string) (Decision, error) {
	pol := e.store.Snapshot()

	normPath, err := policy.NormalizePath(rawPath)
	if err != nil {
		return Decision{Result: Deny, Version: pol.Version, Reason: "invalid path"}, nil
	}

	key := cacheKey(pol, method, normPath)
	e.mu.Lock()
	if d, ok := e.cache[key]; ok {
		e.mu.Unlock()
		return d, nil
	}
	e.mu.Unlock()

	rule, ok := pol.Match(method, normPath)
	if !ok {
		d := Decision{Result: Deny, Version: pol.Version, Reason: "no matching rule"}
		e.storeDecision(key, d)
		return d, nil
	}

	d := Decision{RuleID: rule.ID, Version: pol.Version}
	switch rule.Effect {
	case "allow":
		if !rolesSatisfied(rule.Roles, workload.Roles) {
			d.Result = Deny
			d.Reason = "role not allowed"
		} else {
			d.Result = Allow
			d.Reason = "allowed by rule"
		}
	case "deny":
		d.Result = Deny
		d.Reason = "denied by rule"
	default:
		d.Result = Deny
		d.Reason = fmt.Sprintf("unknown effect %q", rule.Effect)
	}
	e.storeDecision(key, d)
	return d, nil
}

func rolesSatisfied(allowed, held []string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, want := range allowed {
		if identity.HasRole(held, want) {
			return true
		}
	}
	return false
}

func (e *Engine) storeDecision(key string, d Decision) {
	e.mu.Lock()
	e.cache[key] = d
	e.mu.Unlock()
}
