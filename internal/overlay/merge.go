// Package overlay applies environment overlay manifests on top of a base
// manifest.
package overlay

import (
	"fmt"

	"yamlgrit/internal/tree"
)

// ApplyOverlay returns the result of layering ov on top of base. Both trees
// must have normalized keys and be mappings.
//
// Mappings are merged key by key and the `containers` sequence is merged by
// container name. Other sequences and scalars replace the value from the base
// manifest. Where both documents define the same path, the overlay's value is
// used.
func ApplyOverlay(base, ov *tree.Node) (*tree.Node, error) {
	if base == nil || base.Kind != tree.Map {
		return nil, fmt.Errorf("yamlgrit: base manifest must be a mapping")
	}
	if ov == nil || ov.Kind != tree.Map {
		return nil, fmt.Errorf("yamlgrit: overlay manifest must be a mapping")
	}
	return mergeMaps(base, ov), nil
}

// ApplyOverlays layers overlays on top of base in the order given.
func ApplyOverlays(base *tree.Node, overlays []*tree.Node) (*tree.Node, error) {
	out, err := ApplyOverlay(base, tree.NewMap())
	if err != nil {
		return nil, err
	}
	for i, ov := range overlays {
		out, err = ApplyOverlay(out, ov)
		if err != nil {
			return nil, fmt.Errorf("yamlgrit: overlay %d: %w", i+1, err)
		}
	}
	return out, nil
}

func mergeMaps(base, ov *tree.Node) *tree.Node {
	out := &tree.Node{Kind: tree.Map, Pairs: make([]tree.Pair, 0, len(base.Pairs)+len(ov.Pairs))}
	out.Pairs = append(out.Pairs, base.Pairs...)

	for _, p := range ov.Pairs {
		index := -1
		for i := len(out.Pairs) - 1; i >= 0; i-- {
			if out.Pairs[i].Key == p.Key {
				index = i
				break
			}
		}
		if index < 0 {
			out.Pairs = append(out.Pairs, tree.Pair{Key: p.Key, Value: p.Value})
			continue
		}
		current := out.Pairs[index].Value
		if current != nil && p.Value != nil {
			if current.Kind == tree.Map && p.Value.Kind == tree.Map {
				out.Pairs[index].Value = mergeMaps(current, p.Value)
				continue
			}
			if p.Key == "containers" && current.Kind == tree.Seq && p.Value.Kind == tree.Seq {
				out.Pairs[index].Value = mergeContainers(current, p.Value)
				continue
			}
		}
		out.Pairs[index].Value = p.Value
	}
	return out
}

// mergeContainers merges two container sequences by container name. Containers
// present in both are merged field by field; containers only in the overlay are
// appended.
func mergeContainers(base, ov *tree.Node) *tree.Node {
	out := tree.NewSeq(append([]*tree.Node(nil), base.Items...))
	for _, item := range ov.Items {
		name, ok := containerName(item)
		if !ok {
			out.Items = append(out.Items, item)
			continue
		}
		index := -1
		for i, existing := range out.Items {
			if existingName, ok := containerName(existing); ok && existingName == name {
				index = i
				break
			}
		}
		if index < 0 {
			out.Items = append(out.Items, item)
			continue
		}
		out.Items[index] = mergeMaps(out.Items[index], item)
	}
	return out
}

func containerName(n *tree.Node) (string, bool) {
	if n == nil || n.Kind != tree.Map {
		return "", false
	}
	v, ok := n.Get("name")
	if !ok || v == nil || v.Kind != tree.Scalar {
		return "", false
	}
	s, ok := v.Value.(string)
	return s, ok
}
