// Package yaml implements the YAML subset accepted by the release platform.
//
// Supported: block mappings and block sequences, plain/single-quoted/
// double-quoted scalars, flow sequences of scalars, comments, document
// markers, aliases, anchors and merge keys. Anchored nodes are resolved
// during parsing; an alias node carries the anchored node as its value.
package yaml

import "fmt"

// Kind classifies a parsed node.
type Kind int

const (
	// Document is the root returned by Parse.
	Document Kind = iota
	// Mapping is a block or flow mapping.
	Mapping
	// Sequence is a block or flow sequence.
	Sequence
	// Scalar is a plain or quoted scalar.
	Scalar
	// Alias is a reference to an anchored node.
	Alias
)

func (k Kind) String() string {
	switch k {
	case Document:
		return "document"
	case Mapping:
		return "mapping"
	case Sequence:
		return "sequence"
	case Scalar:
		return "scalar"
	case Alias:
		return "alias"
	default:
		return fmt.Sprintf("kind(%d)", int(k))
	}
}

// ScalarStyle records how a scalar was written.
type ScalarStyle int

const (
	// Plain is an unquoted scalar.
	Plain ScalarStyle = iota
	// SingleQuoted is a 'single quoted' scalar.
	SingleQuoted
	// DoubleQuoted is a "double quoted" scalar.
	DoubleQuoted
)

// Pair is one mapping entry.
type Pair struct {
	Key   *Node
	Value *Node
}

// Node is a parsed YAML node.
type Node struct {
	Kind  Kind
	Line  int
	Col   int
	Style ScalarStyle
	Value string
	Pairs []Pair
	Items []*Node

	// Alias holds the anchored node referenced by an Alias node, or nil when
	// the alias names an unknown anchor.
	Alias *Node
	// Anchor is the anchor name declared on this node, if any.
	Anchor string
}

// Get returns the value whose key is an exact match for key, using the last
// match when the key appears more than once.
func (n *Node) Get(key string) (*Node, bool) {
	if n == nil || n.Kind != Mapping {
		return nil, false
	}
	for i := len(n.Pairs) - 1; i >= 0; i-- {
		k := n.Pairs[i].Key
		if k.Kind == Scalar && k.Value == key {
			return n.Pairs[i].Value, true
		}
	}
	return nil, false
}

// Resolve follows alias nodes until it reaches a concrete node.
func (n *Node) Resolve() *Node {
	seen := 0
	for n != nil && n.Kind == Alias {
		n = n.Alias
		seen++
		if seen > 1<<20 {
			return nil
		}
	}
	return n
}

func scalarAt(line, col int, s string) *Node {
	return &Node{Kind: Scalar, Line: line, Col: col, Value: s, Style: Plain}
}

func mapAt(line, col int) *Node {
	return &Node{Kind: Mapping, Line: line, Col: col}
}

func seqAt(line, col int) *Node {
	return &Node{Kind: Sequence, Line: line, Col: col}
}
