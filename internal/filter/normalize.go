package filter

import (
	"fmt"
	"sort"
	"strings"
)

// Canonical returns a normalized copy of v suitable for hashing and caching.
//
// Object key order is normalized: operator keys ("$..." at the start of an
// object) sort before field names, and field names sort lexicographically
// within each operator group. Metadata keys that the gateway does not
// interpret are omitted.
func Canonical(v *Value) *Value {
	return canonicalNode(foldRootEq(v))
}

// foldRootEq rewrites {"field": {"$eq": x}} to {"field": x} for the members of
// the root object.
func foldRootEq(v *Value) *Value {
	if v == nil || v.Kind != Object {
		return v
	}
	out := &Value{Kind: Object, Members: make([]Member, len(v.Members))}
	for i := range v.Members {
		m := v.Members[i]
		val := m.Value
		if !strings.HasPrefix(m.Key, "$") && val != nil && val.Kind == Object &&
			len(val.Members) == 1 && val.Members[0].Key == "$eq" &&
			val.Members[0].Value != nil && val.Members[0].Value.Kind != Object &&
			val.Members[0].Value.Kind != Array {
			val = val.Members[0].Value
		}
		out.Members[i] = Member{Key: m.Key, Value: val}
	}
	return out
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
			if strings.HasPrefix(m.Key, "$") && !isKnownOperator(m.Key) {
				continue
			}
			if seen[m.Key] {
				continue
			}
			seen[m.Key] = true
			members = append(members, Member{Key: m.Key, Value: canonicalNode(m.Value)})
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

func isKnownOperator(key string) bool {
	switch key {
	case "$eq", "$ne", "$gt", "$gte", "$lt", "$lte", "$in", "$nin",
		"$exists", "$and", "$or", "$nor", "$not", "$regex":
		return true
	}
	return false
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
