// Package filter parses, validates, and canonicalizes gateway query filters.
//
// A filter is an ordered JSON document. Order is significant to the wire
// format and to the audit trail, so the package carries its own ordered
// representation instead of decoding into Go maps.
package filter

// Kind identifies the JSON kind of a Value.
type Kind uint8

const (
	Null Kind = iota
	Bool
	Number
	String
	Object
	Array
)

// Member is one key/value pair of an object. Members keeps wire order.
type Member struct {
	Key   string
	Value *Value
}

// Value is a node of a parsed filter document.
type Value struct {
	Kind    Kind
	Bool    bool
	Num     string // numeric literal exactly as it appeared on the wire
	Str     string
	Members []Member
	Items   []*Value
}

// Get returns the value stored under key when v is an object.
func (v *Value) Get(key string) (*Value, bool) {
	if v == nil || v.Kind != Object {
		return nil, false
	}
	for i := range v.Members {
		if v.Members[i].Key == key {
			return v.Members[i].Value, true
		}
	}
	return nil, false
}

// Len reports the number of members of an object or items of an array.
func (v *Value) Len() int {
	if v == nil {
		return 0
	}
	switch v.Kind {
	case Object:
		return len(v.Members)
	case Array:
		return len(v.Items)
	default:
		return 0
	}
}

// StringValue reports v's string content.
func (v *Value) StringValue() (string, bool) {
	if v == nil || v.Kind != String {
		return "", false
	}
	return v.Str, true
}
