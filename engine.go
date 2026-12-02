// Package metriselect is the query-assembly layer behind the monitoring
// dashboard. It turns a front-end filter list into a PromQL selector, applies
// the tenant policy, and memoises the resulting plans.
package metriselect

import (
	"metriselect/internal/cache"
	"metriselect/internal/policy"
	"metriselect/internal/promql"
)

// Engine assembles and caches query plans for one tenant policy.
type Engine struct {
	builder *promql.Builder
	cache   *cache.Cache
}

// New returns an Engine bound to p.
func New(p *policy.Policy) *Engine {
	return &Engine{
		builder: promql.NewBuilder(p),
		cache:   cache.New(),
	}
}

// Build renders req into a query plan, reusing a cached plan when the request
// has been seen before under the same policy version.
func (e *Engine) Build(req promql.Request) (cache.Plan, error) {
	key := e.cache.Key(cache.KeyInput{
		Metric:    req.Metric,
		PolicyVer: req.PolicyVer,
		Matchers:  keyMatchers(req.Matchers),
	})
	if plan, ok := e.cache.Lookup(key); ok {
		return plan, nil
	}
	plan, err := e.builder.Build(req)
	if err != nil {
		return plan, err
	}
	e.cache.Store(key, plan)
	return plan, nil
}

// CacheLen reports how many plans the engine currently memoises.
func (e *Engine) CacheLen() int {
	return e.cache.Len()
}

func keyMatchers(matchers []promql.Matcher) []cache.KeyMatcher {
	out := make([]cache.KeyMatcher, len(matchers))
	for i, m := range matchers {
		out[i] = cache.KeyMatcher{Key: m.Key, Op: m.Op, Value: m.Value}
	}
	return out
}
