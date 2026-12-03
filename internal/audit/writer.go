// Package audit records every query the gateway hands to a driver.
package audit

import (
	"fmt"
	"io"

	"dollarveil/internal/filter"
)

// Writer appends one line per query to an audit sink.
type Writer struct {
	w io.Writer
}

// NewWriter returns a Writer that appends to w.
func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

// Write records a query as a single physical line of the form
// "tenant=<tenant> collection=<collection> filter=<json>" (docs/ops.md §7).
// The filter field is the canonical tree rendered by filter.Format, whose
// string encoder escapes every control character (including NUL, LF and CR)
// as a lowercase \uXXXX escape, so a filter value or key can never forge or
// split an audit line. The same rendering feeds the cache digest.
func (w *Writer) Write(tenant, collection string, canonical *filter.Value) error {
	if w == nil || w.w == nil {
		return fmt.Errorf("audit: nil writer")
	}
	_, err := fmt.Fprintf(w.w, "tenant=%s collection=%s filter=%s\n",
		tenant, collection, filter.Format(canonical))
	return err
}
