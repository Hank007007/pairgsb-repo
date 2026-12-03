// Package bus wires envelope parsing, signature verification, resource
// budgets and de-duplication into a single intake pipeline.
package bus

import (
	"errors"
	"fmt"
)

// Options are the intake ceilings. A zero ceiling is treated as not
// configured; positive ceilings are inclusive.
type Options struct {
	MaxDepth     int
	MaxNodes     int
	MaxBodyBytes int
	DedupWindow  int
}

// Intake errors.
var (
	ErrEnvelopeTooLarge = errors.New("bus: envelope exceeds max_body_bytes")
	ErrBadSignature     = errors.New("bus: signature verification failed")
	ErrMissingSecret    = errors.New("bus: no signing secret configured")
)

// Receipt describes what the bus did with one submission.
type Receipt struct {
	ID        string
	Kind      string
	Digest    string
	Duplicate bool
}

// String renders a receipt for logs.
func (r Receipt) String() string {
	state := "accepted"
	if r.Duplicate {
		state = "duplicate"
	}
	return fmt.Sprintf("%s id=%s kind=%s digest=%s", state, r.ID, r.Kind, r.Digest)
}
