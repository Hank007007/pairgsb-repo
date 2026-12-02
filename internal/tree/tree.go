// Package tree is the generic, order-preserving document tree produced by
// alias expansion. Mapping pairs keep their source order so that later
// occurrences of a key shadow earlier ones, and so that merge keys can be
// resolved without losing track of which keys were written explicitly.
package tree

// Kind classifies a tree node.
type Kind int

const (
	// Map is an ordered mapping.
	Map Kind = iota
	// Seq is an ordered sequence.
	Seq
	// Scalar is a scalar value.
	Scalar
)

// Pair is one mapping entry. Merged reports whether the entry was introduced
// by a merge key rather than written in the mapping itself.
type Pair struct {
	Key    string
	Value  *Node
	Merged bool
}

// Node is one element of the document tree.
type Node struct {
	Kind  Kind
	Value any
	Pairs []Pair
	Items []*Node
}

// NewMap returns an empty mapping node.
func NewMap() *Node { return &Node{Kind: Map} }

// NewSeq returns a sequence node holding items.
func NewSeq(items []*Node) *Node { return &Node{Kind: Seq, Items: items} }

// NewScalar returns a scalar node.
func NewScalar(v any) *Node { return &Node{Kind: Scalar, Value: v} }

// Set appends a pair to a mapping node.
func (n *Node) Set(key string, v *Node, merged bool) {
	n.Pairs = append(n.Pairs, Pair{Key: key, Value: v, Merged: merged})
}

// Get returns the value of key, preferring the last occurrence.
func (n *Node) Get(key string) (*Node, bool) {
	if n == nil || n.Kind != Map {
		return nil, false
	}
	for i := len(n.Pairs) - 1; i >= 0; i-- {
		if n.Pairs[i].Key == key {
			return n.Pairs[i].Value, true
		}
	}
	return nil, false
}

// Keys returns the distinct keys of a mapping in first-seen order.
func (n *Node) Keys() []string {
	if n == nil || n.Kind != Map {
		return nil
	}
	seen := make(map[string]struct{}, len(n.Pairs))
	out := make([]string, 0, len(n.Pairs))
	for _, p := range n.Pairs {
		if _, ok := seen[p.Key]; ok {
			continue
		}
		seen[p.Key] = struct{}{}
		out = append(out, p.Key)
	}
	return out
}

// ToAny converts a tree into plain Go values: map[string]any, []any and
// scalars. When a key appears more than once the last occurrence wins.
func ToAny(n *Node) any {
	if n == nil {
		return nil
	}
	switch n.Kind {
	case Map:
		out := make(map[string]any, len(n.Pairs))
		for _, p := range n.Pairs {
			out[p.Key] = ToAny(p.Value)
		}
		return out
	case Seq:
		out := make([]any, len(n.Items))
		for i, item := range n.Items {
			out[i] = ToAny(item)
		}
		return out
	default:
		return n.Value
	}
}
