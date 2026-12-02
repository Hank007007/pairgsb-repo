package promql

import (
	"fmt"
	"regexp"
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

// anchorRegex wraps a raw RE2 pattern so the matcher is fully anchored
// (docs/selector-spec.md §5.3): the rendered expression behaves like
// ^(?:pattern)$ and matches the whole label value rather than a substring.
func anchorRegex(pattern string) string {
	return "^(?:" + pattern + ")$"
}

// validateRegex verifies that pattern is a valid Go regular expression (RE2
// syntax, docs/selector-spec.md §5.3).
func validateRegex(pattern string) error {
	if _, err := regexp.Compile(pattern); err != nil {
		return fmt.Errorf("invalid regular expression %q: %w", pattern, err)
	}
	return nil
}

// renderMatcher renders one label filter. Regex operators render the fully
// anchored expression; the expression is then escaped as the contents of a
// double-quoted string literal.
func renderMatcher(m Matcher) string {
	value := m.Value
	if m.Op == "=~" || m.Op == "!~" {
		value = anchorRegex(value)
	}
	return m.Key + m.Op + `"` + escapeLabelValue(value) + `"`
}

// renderSelector joins the rendered matchers into a complete selector.
func renderSelector(metric string, matchers []string) string {
	if len(matchers) == 0 {
		return metric
	}
	return metric + "{" + strings.Join(matchers, ",") + "}"
}

// Build renders req into a query plan. Every rejection defined by
// docs/selector-spec.md is returned as a non-nil error together with a zero
// plan; a rejected request never yields a usable or partially rendered plan.
func (b *Builder) Build(req Request) (cache.Plan, error) {
	if err := b.Policy.CheckMatcherCount(len(req.Matchers)); err != nil {
		return cache.Plan{}, err
	}
	if err := validateMetricName(req.Metric); err != nil {
		return cache.Plan{}, err
	}
	if err := b.Policy.CheckMetric(req.Metric); err != nil {
		return cache.Plan{}, err
	}

	rendered := make([]string, 0, len(req.Matchers))
	for _, m := range req.Matchers {
		if err := b.Policy.CheckLabel(m.Key); err != nil {
			return cache.Plan{}, err
		}
		if err := b.Policy.CheckOperator(m.Key, m.Op); err != nil {
			return cache.Plan{}, err
		}
		if m.Op == "=~" || m.Op == "!~" {
			if err := b.Policy.CheckRegexLength(m.Value); err != nil {
				return cache.Plan{}, err
			}
			if err := validateRegex(m.Value); err != nil {
				return cache.Plan{}, err
			}
		}
		rendered = append(rendered, renderMatcher(m))
	}

	query := renderSelector(escapeMetricName(req.Metric), rendered)
	if err := b.Policy.CheckSelectorSize(query); err != nil {
		return cache.Plan{}, err
	}

	return cache.Plan{
		Metric:       req.Metric,
		Query:        query,
		MatcherCount: len(req.Matchers),
		PolicyVer:    b.Policy.Version,
	}, nil
}
