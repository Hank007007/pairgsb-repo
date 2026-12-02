package policy

import "fmt"

// SizeLabel is the size-accounting view of a single label matcher.
type SizeLabel struct {
	Key   string
	Op    string
	Value string
}

// SizeBudget is the outcome of measuring a selector against a policy budget.
type SizeBudget struct {
	Bytes int
	Limit int
	OK    bool
}

// MaxSelectorBytes measures metric with labels and reports the measured size
// and whether it fits within the policy's selector budget. A non-positive
// SelectorByteLimit means the budget is unbounded.
func (p *Policy) MaxSelectorBytes(metric string, labels []SizeLabel) (int, bool) {
	total := len(metric)
	for _, l := range labels {
		total += len(l.Key) + len(l.Op) + len(l.Value) + 4
	}
	if p.SelectorByteLimit <= 0 {
		return total, true
	}
	return total, total <= p.SelectorByteLimit
}

// CheckSelectorSize rejects a rendered selector whose full Plan.Query text
// exceeds the budget. The limit is measured in bytes after escaping and after
// the metric name has been placed in front of the braces
// (docs/selector-spec.md §6.1). A non-positive SelectorByteLimit means the
// budget is unbounded.
func (p *Policy) CheckSelectorSize(rendered string) error {
	if p.SelectorByteLimit > 0 && len(rendered) > p.SelectorByteLimit {
		return fmt.Errorf("rendered selector is %d bytes, exceeding SelectorByteLimit %d", len(rendered), p.SelectorByteLimit)
	}
	return nil
}

// CheckRegexLength rejects a raw regular-expression pattern whose byte length
// exceeds RegexByteLimit (docs/selector-spec.md §5.3). The length is measured
// on the raw pattern, before anchoring and escaping. A non-positive
// RegexByteLimit means the cap is unbounded.
func (p *Policy) CheckRegexLength(pattern string) error {
	if p.RegexByteLimit > 0 && len(pattern) > p.RegexByteLimit {
		return fmt.Errorf("regular expression pattern is %d bytes, exceeding MaxRegexLen %d", len(pattern), p.RegexByteLimit)
	}
	return nil
}
