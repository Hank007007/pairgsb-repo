// Package limits tracks the resource budget applied while an envelope is
// parsed and its body is walked.
//
// A Budget is created from the control-plane limits for each envelope. While
// walking nested JSON values the caller enters and leaves a depth level and
// consumes one node per JSON value it visits.
package limits

import "errors"

// Errors reported when a configured ceiling is crossed.
var (
	ErrDepthExceeded     = errors.New("limits: max_depth exceeded")
	ErrNodesExceeded     = errors.New("limits: max_nodes exceeded")
	ErrBodyBytesExceeded = errors.New("limits: max_body_bytes exceeded")
)

// Budget accumulates the depth, node and body-byte counters for one envelope.
//
// A max value of zero or less means that ceiling is not configured. Positive
// ceilings are inclusive: reaching the ceiling is allowed, crossing it is not.
type Budget struct {
	maxDepth     int
	maxNodes     int
	maxBodyBytes int

	depth     int
	nodes     int
	bodyBytes int
}

// NewBudget returns a budget with no ceilings configured.
func NewBudget() *Budget {
	return &Budget{}
}

// NewBudgetWith returns a budget bounded by the given ceilings.
func NewBudgetWith(maxDepth, maxNodes, maxBodyBytes int) *Budget {
	return &Budget{
		maxDepth:     maxDepth,
		maxNodes:     maxNodes,
		maxBodyBytes: maxBodyBytes,
	}
}

// EnterDepth enters one more nesting level and reports whether max_depth was
// crossed.
func (b *Budget) EnterDepth() error {
	b.depth++
	if b.maxDepth > 0 && b.depth > b.maxDepth {
		return ErrDepthExceeded
	}
	return nil
}

// LeaveDepth exits the current nesting level.
func (b *Budget) LeaveDepth() {
	if b.depth > 0 {
		b.depth--
	}
}

// ConsumeNode accounts for one JSON value visited during parsing.
func (b *Budget) ConsumeNode() error {
	b.nodes++
	if b.maxNodes > 0 && b.nodes > b.maxNodes {
		return ErrNodesExceeded
	}
	return nil
}

// ConsumeBody accounts for bytes of body JSON inspected during parsing.
func (b *Budget) ConsumeBody(n int) error {
	if n <= 0 {
		return nil
	}
	b.bodyBytes += n
	if b.maxBodyBytes > 0 && b.bodyBytes > b.maxBodyBytes {
		return ErrBodyBytesExceeded
	}
	return nil
}

// Depth reports the current nesting level.
func (b *Budget) Depth() int { return b.depth }

// Nodes reports how many values have been consumed.
func (b *Budget) Nodes() int { return b.nodes }

// BodyBytes reports how many body bytes have been accounted for.
func (b *Budget) BodyBytes() int { return b.bodyBytes }

// Remaining reports how many more nodes may be consumed. It returns -1 when
// max_nodes is not configured.
func (b *Budget) Remaining() int {
	if b.maxNodes <= 0 {
		return -1
	}
	if b.nodes >= b.maxNodes {
		return 0
	}
	return b.maxNodes - b.nodes
}
