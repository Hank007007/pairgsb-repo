package decode

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"yamlgrit/internal/tree"
	"yamlgrit/internal/yaml"
)

// MaxExpandedNodes is the maximum number of nodes a single document may
// produce once aliases have been substituted.
const MaxExpandedNodes = 10000

// ExpandAliases turns a parsed YAML document into an ordered document tree.
// Anchored mappings, sequences and scalars are copied into every position
// that refers to them, and merge keys are resolved while mappings are built.
func ExpandAliases(doc *yaml.Node) (*tree.Node, error) {
	if doc == nil {
		return nil, errors.New("yamlgrit: empty document")
	}
	if doc.Kind != yaml.Document {
		return nil, fmt.Errorf("yamlgrit: expected a document, got %s", doc.Kind)
	}
	if len(doc.Items) == 0 {
		return tree.NewMap(), nil
	}
	return expandNode(doc.Items[0], &allowance{left: MaxExpandedNodes})
}

type allowance struct {
	left int
}

func expandNode(n *yaml.Node, a *allowance) (*tree.Node, error) {
	a.left--
	if a.left < 0 {
		return nil, fmt.Errorf("yamlgrit: expanded document exceeds %d nodes", MaxExpandedNodes)
	}
	switch n.Kind {
	case yaml.Document:
		if len(n.Items) == 0 {
			return tree.NewMap(), nil
		}
		return expandNode(n.Items[0], a)
	case yaml.Alias:
		if n.Alias == nil {
			return nil, fmt.Errorf("line %d: alias %q has no anchor", n.Line, n.Value)
		}
		return expandNode(n.Alias, &allowance{left: MaxExpandedNodes})
	case yaml.Mapping:
		return expandMapping(n, a)
	case yaml.Sequence:
		items := make([]*tree.Node, 0, len(n.Items))
		for _, item := range n.Items {
			v, err := expandNode(item, a)
			if err != nil {
				return nil, err
			}
			items = append(items, v)
		}
		return tree.NewSeq(items), nil
	case yaml.Scalar:
		return tree.NewScalar(scalarValue(n)), nil
	default:
		return nil, fmt.Errorf("line %d: unsupported node kind %s", n.Line, n.Kind)
	}
}

func expandMapping(n *yaml.Node, a *allowance) (*tree.Node, error) {
	node := tree.NewMap()
	var merges []*tree.Node
	for _, pair := range n.Pairs {
		key, ok := nodeKey(pair.Key)
		if !ok {
			return nil, fmt.Errorf("line %d: mapping keys must be scalars", pair.Key.Line)
		}
		if key == "<<" {
			v, err := expandNode(pair.Value, a)
			if err != nil {
				return nil, err
			}
			sources, err := mergeSources(v, pair.Value.Line)
			if err != nil {
				return nil, err
			}
			merges = append(merges, sources...)
			continue
		}
		v, err := expandNode(pair.Value, a)
		if err != nil {
			return nil, err
		}
		node.Set(key, v, false)
	}
	// Merge sources act as defaults: a key that the mapping already defines,
	// either itself or through an earlier source, keeps its value.
	for _, src := range merges {
		for _, p := range src.Pairs {
			if _, exists := node.Get(p.Key); exists {
				continue
			}
			node.Set(p.Key, p.Value, true)
		}
	}
	return node, nil
}

func mergeSources(v *tree.Node, line int) ([]*tree.Node, error) {
	switch v.Kind {
	case tree.Map:
		return []*tree.Node{v}, nil
	case tree.Seq:
		out := make([]*tree.Node, 0, len(v.Items))
		for _, item := range v.Items {
			if item.Kind != tree.Map {
				return nil, fmt.Errorf("line %d: merge key entries must be mappings", line)
			}
			out = append(out, item)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("line %d: merge key value must be a mapping or a sequence of mappings", line)
	}
}

func nodeKey(n *yaml.Node) (string, bool) {
	if n == nil || n.Kind != yaml.Scalar {
		return "", false
	}
	return n.Value, true
}

func scalarValue(n *yaml.Node) any {
	if n.Style != yaml.Plain {
		return n.Value
	}
	switch n.Value {
	case "", "~", "null", "Null", "NULL":
		return nil
	case "true", "True", "TRUE":
		return true
	case "false", "False", "FALSE":
		return false
	}
	if i, err := strconv.ParseInt(n.Value, 10, 64); err == nil {
		if int64(int(i)) == i {
			return int(i)
		}
		return i
	}
	if strings.ContainsAny(n.Value, ".eE") {
		if f, err := strconv.ParseFloat(n.Value, 64); err == nil {
			return f
		}
	}
	return n.Value
}
