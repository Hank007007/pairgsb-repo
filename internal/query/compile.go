// Package query turns a validated filter into a driver-specific query.
package query

import (
	"fmt"
	"strings"

	"dollarveil/internal/filter"
)

// Driver is the storage backend the gateway compiles filters for.
type Driver interface {
	Compile(f *filter.Value) (string, error)
}

// Compile validates f against the tenant policy and asks the driver for a
// query. Validation walks the exact tree handed to the driver — the same
// representation must never be validated through a different (for example
// canonical) tree (docs/query-filter.md §3.2). Compilation results are
// intended to be cached per tenant.
func Compile(d Driver, f *filter.Value, cfg filter.Policy) (string, error) {
	if d == nil {
		return "", fmt.Errorf("query: nil driver")
	}
	if err := filter.Check(f, cfg); err != nil {
		return "", err
	}
	return d.Compile(f)
}

// TextDriver renders a filter as a readable pseudo-query. It stands in for a
// real storage driver and keeps the gateway runnable without a database.
type TextDriver struct{}

// Compile implements Driver.
func (TextDriver) Compile(f *filter.Value) (string, error) {
	var b strings.Builder
	if err := render(&b, f); err != nil {
		return "", err
	}
	return b.String(), nil
}

func render(b *strings.Builder, v *filter.Value) error {
	if v == nil {
		b.WriteString("null")
		return nil
	}
	switch v.Kind {
	case filter.Object:
		return renderObject(b, v)
	case filter.Array:
		b.WriteByte('[')
		for i := range v.Items {
			if i > 0 {
				b.WriteString(", ")
			}
			if err := render(b, v.Items[i]); err != nil {
				return err
			}
		}
		b.WriteByte(']')
		return nil
	case filter.String:
		fmt.Fprintf(b, "%q", v.Str)
		return nil
	case filter.Number:
		b.WriteString(v.Num)
		return nil
	case filter.Bool:
		if v.Bool {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
		return nil
	default:
		b.WriteString("null")
		return nil
	}
}

func renderObject(b *strings.Builder, v *filter.Value) error {
	if len(v.Members) == 0 {
		b.WriteString("{}")
		return nil
	}
	// A single operator key describes an expression; otherwise the object is
	// a conjunction of field predicates.
	if len(v.Members) == 1 && strings.HasPrefix(v.Members[0].Key, "$") {
		return renderOperator(b, v.Members[0].Key, v.Members[0].Value)
	}
	b.WriteByte('(')
	for i := range v.Members {
		if i > 0 {
			b.WriteString(" AND ")
		}
		fmt.Fprintf(b, "%s = ", v.Members[i].Key)
		if err := render(b, v.Members[i].Value); err != nil {
			return err
		}
	}
	b.WriteByte(')')
	return nil
}

func renderOperator(b *strings.Builder, op string, arg *filter.Value) error {
	switch op {
	case "$and", "$or", "$nor":
		b.WriteString(strings.ToUpper(strings.TrimPrefix(op, "$")))
		b.WriteByte('(')
		if arg != nil && arg.Kind == filter.Array {
			for i := range arg.Items {
				if i > 0 {
					b.WriteString(", ")
				}
				if err := render(b, arg.Items[i]); err != nil {
					return err
				}
			}
		}
		b.WriteByte(')')
		return nil
	case "$not":
		b.WriteString("NOT ")
		return render(b, arg)
	case "$eq", "$ne", "$gt", "$gte", "$lt", "$lte", "$in", "$nin", "$exists", "$regex":
		b.WriteString(strings.TrimPrefix(op, "$"))
		b.WriteByte('(')
		if err := render(b, arg); err != nil {
			return err
		}
		b.WriteByte(')')
		return nil
	default:
		fmt.Fprintf(b, "%s(", op)
		if err := render(b, arg); err != nil {
			return err
		}
		b.WriteByte(')')
		return nil
	}
}
