// Package normalize canonicalises manifest keys and scalar spellings so the
// rest of the pipeline can compare them with simple equality.
package normalize

import (
	"fmt"
	"strings"

	"yamlgrit/internal/tree"
)

// Key returns the canonical form of a manifest key: surrounding whitespace is
// dropped, runs of '-' or '_' collapse into one '-', and the remainder is
// lower-cased.
func Key(k string) string {
	k = strings.TrimSpace(k)
	var b strings.Builder
	b.Grow(len(k))
	prevSep := false
	for _, r := range k {
		if r == '-' || r == '_' {
			if !prevSep {
				b.WriteByte('-')
				prevSep = true
			}
			continue
		}
		prevSep = false
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

// NormalizeKeys rewrites every mapping key of the tree to its canonical form
// and rejects documents in which two keys of the same mapping canonicalise
// identically. Scalars are left untouched.
func NormalizeKeys(root *tree.Node) (*tree.Node, error) {
	return normalizeNode(root, "")
}

func normalizeNode(n *tree.Node, path string) (*tree.Node, error) {
	if n == nil {
		return nil, nil
	}
	switch n.Kind {
	case tree.Map:
		// Duplicate detection is defined on canonical keys, not on the
		// spelling in the file (decode-rules.md 3.1). The first key that
		// occupies a canonical form is the reported one.
		firstSpelling := make(map[string]string, len(n.Pairs))
		for _, p := range n.Pairs {
			canonical := Key(p.Key)
			if first, dup := firstSpelling[canonical]; dup {
				return nil, fmt.Errorf("yamlgrit: duplicate key %q at %s: canonical key %q was already used by %q",
					p.Key, displayPath(path, p.Key), canonical, first)
			}
			firstSpelling[canonical] = p.Key
		}
		pairs := make([]tree.Pair, 0, len(n.Pairs))
		for _, p := range n.Pairs {
			canonical := Key(p.Key)
			child, err := normalizeNode(p.Value, displayPath(path, canonical))
			if err != nil {
				return nil, err
			}
			pairs = append(pairs, tree.Pair{Key: canonical, Value: child, Merged: p.Merged})
		}
		return &tree.Node{Kind: tree.Map, Pairs: pairs}, nil
	case tree.Seq:
		items := make([]*tree.Node, len(n.Items))
		for i, item := range n.Items {
			child, err := normalizeNode(item, fmt.Sprintf("%s[%d]", path, i))
			if err != nil {
				return nil, err
			}
			items[i] = child
		}
		return tree.NewSeq(items), nil
	default:
		return n, nil
	}
}

func displayPath(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + "." + key
}

// Scalar returns the canonical spelling of a manifest scalar: surrounding
// whitespace and quotes are removed, repeated internal whitespace collapses to
// a single space, and the result is lower-cased.
func Scalar(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "'\"")
	s = strings.Join(strings.Fields(s), " ")
	return strings.ToLower(s)
}
