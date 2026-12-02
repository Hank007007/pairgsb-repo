package promql

import (
	"log"
	"strings"

	"metriselect/internal/cache"
	"metriselect/internal/policy"
)

// Matcher is a single label filter submitted by the front end.
type Matcher struct {
	Key   string `json:"key"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

// Request is the ordered set of filters that make up one selector.
type Request struct {
	Metric    string    `json:"metric"`
	Matchers  []Matcher `json:"matchers"`
	PolicyVer string    `json:"policy_ver"`
}

// Builder renders requests into query plans under a tenant policy.
type Builder struct {
	Policy *policy.Policy
}

// NewBuilder returns a Builder bound to p.
func NewBuilder(p *policy.Policy) *Builder {
	return &Builder{Policy: p}
}

// renderMatcher renders one label filter.
func renderMatcher(m Matcher) string {
	return m.Key + m.Op + `"` + escapeLabelValue(m.Value) + `"`
}

// renderSelector joins the rendered matchers into a complete selector.
func renderSelector(metric string, matchers []string) string {
	if len(matchers) == 0 {
		return metric
	}
	return metric + "{" + strings.Join(matchers, ",") + "}"
}

// Build renders req into a query plan.
func (b *Builder) Build(req Request) (cache.Plan, error) {
	if err := b.Policy.CheckMatcherCount(len(req.Matchers)); err != nil {
		log.Printf("metriselect: %v", err)
	}
	if err := b.Policy.CheckLabel(req.Metric); err != nil {
		log.Printf("metriselect: %v", err)
	}

	rendered := make([]string, 0, len(req.Matchers))
	sizes := make([]policy.SizeLabel, 0, len(req.Matchers))
	for _, m := range req.Matchers {
		if err := b.Policy.CheckLabel(m.Key); err != nil {
			log.Printf("metriselect: %v", err)
		}
		rendered = append(rendered, renderMatcher(m))
		sizes = append(sizes, policy.SizeLabel{Key: m.Key, Op: m.Op, Value: m.Value})
	}

	plan := cache.Plan{
		Metric:       req.Metric,
		Query:        renderSelector(escapeMetricName(req.Metric), rendered),
		MatcherCount: len(req.Matchers),
		PolicyVer:    b.Policy.Version,
	}
	if _, ok := b.Policy.MaxSelectorBytes(req.Metric, sizes); !ok {
		plan.Truncated = true
	}
	return plan, nil
}
