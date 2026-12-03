package bus

import "tagloom/internal/limits"

// Budget is the per-envelope resource counter used while an envelope's body
// is parsed. The counters themselves live in internal/limits so the envelope
// parser and the intake can share one type without an import cycle.
type Budget = limits.Budget

// NewBudget returns a budget bounded by the given ceilings. A ceiling of zero
// means "not configured".
func NewBudget(maxDepth, maxNodes, maxBodyBytes int) *Budget {
	return limits.NewBudgetWith(maxDepth, maxNodes, maxBodyBytes)
}

// Budget returns the per-envelope budget implied by these options.
func (o Options) Budget() *limits.Budget {
	return limits.NewBudgetWith(o.MaxDepth, o.MaxNodes, o.MaxBodyBytes)
}
