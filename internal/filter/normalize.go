package filter

import (
	"fmt"
	"sort"
	"strings"
)

// Canonical returns a normalized copy of v suitable for hashing, caching, and
// auditing (docs/query-filter.md §4.1).
//
// Object members are ordered deterministically: operator keys ("$...") sort
// before field names, and each group sorts lexicographically. Every operator
// and field name is preserved — canonicalization is a presentation rewrite,
// never a validation gate, so it must not drop keys it does not interpret.
// Repeated keys keep their first occurrence (§1). A field predicate written
// with an explicit scalar "$eq" is folded to its shorthand form at every
// depth, including inside logical-operator arrays (§4.2).
func Canonical(v *Value) *Value {
	return canonicalNode(v)
}

func canonicalNode(v *Value) *Value {
	if v == nil {
		return nil
	}
	switch v.Kind {
	case Object:
		out := &Value{Kind: Object}
		members := make([]Member, 0, len(v.Members))
		seen := make(map[string]bool, len(v.Members))
		for i := range v.Members {
			m := v.Members[i]
			if seen[m.Key] {
				continue
			}
			seen[m.Key] = true
			var child *Value
			if !strings.HasPrefix(m.Key, "$") {
				if folded, ok := foldExplicitEq(m.Value); ok {
					child = canonicalNode(folded)
				} else {
					child = canonicalNode(m.Value)
				}
			} else {
				child = canonicalNode(m.Value)
			}
			members = append(members, Member{Key: m.Key, Value: child})
		}
		sort.SliceStable(members, func(i, j int) bool {
			return memberLess(members[i].Key, members[j].Key)
		})
		out.Members = members
		return out
	case Array:
		out := &Value{Kind: Array, Items: make([]*Value, len(v.Items))}
		for i := range v.Items {
			out.Items[i] = canonicalNode(v.Items[i])
		}
		return out
	default:
		cp := *v
		return &cp
	}
}

// foldExplicitEq returns the shorthand value of a field predicate written as
// {"$eq": scalar}. The rewrite is semantic equivalence per §4.2 and applies
// at any depth; non-scalar $eq arguments keep their explicit operator form.
func foldExplicitEq(fieldValue *Value) (*Value, bool) {
	if fieldValue == nil || fieldValue.Kind != Object || len(fieldValue.Members) != 1 {
		return nil, false
	}
	only := fieldValue.Members[0]
	if only.Key != "$eq" || only.Value == nil {
		return nil, false
	}
	switch only.Value.Kind {
	case Null, Bool, Number, String:
		return only.Value, true
	default:
		return nil, false
	}
}

// memberLess orders operator keys ahead of field names, and otherwise sorts
// lexicographically.
func memberLess(a, b string) bool {
	aOp := strings.HasPrefix(a, "$")
	bOp := strings.HasPrefix(b, "$")
	if aOp != bOp {
		return aOp
	}
	return a < b
}

// Format renders a canonical value back to compact JSON. It is used to build
// cache keys and audit lines.
func Format(v *Value) string {
	var b strings.Builder
	writeValue(&b, v)
	return b.String()
}

func writeValue(b *strings.Builder, v *Value) {
	if v == nil {
		b.WriteString("null")
		return
	}
	switch v.Kind {
	case Null:
		b.WriteString("null")
	case Bool:
		if v.Bool {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case Number:
		b.WriteString(v.Num)
	case String:
		writeString(b, v.Str)
	case Object:
		b.WriteByte('{')
		for i := range v.Members {
			if i > 0 {
				b.WriteByte(',')
			}
			writeString(b, v.Members[i].Key)
			b.WriteByte(':')
			writeValue(b, v.Members[i].Value)
		}
		b.WriteByte('}')
	case Array:
		b.WriteByte('[')
		for i := range v.Items {
			if i > 0 {
				b.WriteByte(',')
			}
			writeValue(b, v.Items[i])
		}
		b.WriteByte(']')
	}
}

func writeString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		default:
			if r < 0x20 {
				fmt.Fprintf(b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}
