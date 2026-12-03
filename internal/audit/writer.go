// Package audit records every query the gateway hands to a driver.
package audit

import (
	"fmt"
	"io"
	"strings"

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

// Write records a query. The filter is rendered from the canonical tree and
// written as a single "tenant=... collection=... filter=..." line.
func (w *Writer) Write(tenant, collection string, canonical *filter.Value) error {
	if w == nil || w.w == nil {
		return fmt.Errorf("audit: nil writer")
	}
	_, err := fmt.Fprintf(w.w, "tenant=%s collection=%s filter=%s\n",
		tenant, collection, renderFilter(canonical))
	return err
}

// renderFilter writes the canonical tree back out in compact JSON form.
func renderFilter(v *filter.Value) string {
	var b strings.Builder
	renderValue(&b, v)
	return b.String()
}

func renderValue(b *strings.Builder, v *filter.Value) {
	if v == nil {
		b.WriteString("null")
		return
	}
	switch v.Kind {
	case filter.Null:
		b.WriteString("null")
	case filter.Bool:
		if v.Bool {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case filter.Number:
		b.WriteString(v.Num)
	case filter.String:
		b.WriteByte('"')
		b.WriteString(v.Str)
		b.WriteByte('"')
	case filter.Object:
		b.WriteByte('{')
		for i := range v.Members {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteByte('"')
			b.WriteString(v.Members[i].Key)
			b.WriteString(`":`)
			renderValue(b, v.Members[i].Value)
		}
		b.WriteByte('}')
	case filter.Array:
		b.WriteByte('[')
		for i := range v.Items {
			if i > 0 {
				b.WriteByte(',')
			}
			renderValue(b, v.Items[i])
		}
		b.WriteByte(']')
	}
}
