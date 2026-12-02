package policy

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
