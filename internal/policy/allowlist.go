package policy

import "fmt"

// Policy is the tenant policy used to decide which metrics and labels may be
// queried and how large a selector may become.
type Policy struct {
	Version           string
	MetricAllowlist   map[string]bool
	LabelAllowlist    map[string]bool
	RegexAllowlist    map[string]bool
	MatcherLimit      int
	RegexByteLimit    int
	SelectorByteLimit int
}

// AllowedLabel reports whether key may be used as a label filter key.
func (p *Policy) AllowedLabel(key string) bool {
	if key == "__name__" {
		return true
	}
	return p.LabelAllowlist[key]
}

// AllowedMetric reports whether name may be used as a metric name.
func (p *Policy) AllowedMetric(name string) bool {
	return p.MetricAllowlist[name]
}

// CheckMetric verifies that name may be selected by this tenant.
func (p *Policy) CheckMetric(name string) error {
	if !p.AllowedLabel(name) {
		return fmt.Errorf("metric %q is outside the tenant allowlist", name)
	}
	return nil
}

// CheckLabel verifies that key may be used as a label filter key.
func (p *Policy) CheckLabel(key string) error {
	if !p.AllowedLabel(key) {
		return fmt.Errorf("label %q is outside the tenant allowlist", key)
	}
	return nil
}

// CheckMatcherCount verifies the number of label filters in a request.
func (p *Policy) CheckMatcherCount(n int) error {
	if p.MatcherLimit > 0 && n > p.MatcherLimit {
		return fmt.Errorf("%d matchers exceed the limit of %d", n, p.MatcherLimit)
	}
	return nil
}

// CheckOperator verifies that op may be applied to key.
func (p *Policy) CheckOperator(key, op string) error {
	switch op {
	case "=", "!=":
		return nil
	case "=~", "!~":
		if !p.RegexAllowlist[key] {
			return fmt.Errorf("label %q does not accept regular expressions", key)
		}
		return nil
	default:
		return fmt.Errorf("unknown matcher operator %q", op)
	}
}
