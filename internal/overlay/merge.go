// Package overlay applies environment overlay manifests on top of a base
// manifest.
package overlay

import (
	"fmt"

	"yamlgrit/internal/normalize"
	"yamlgrit/internal/tree"
)

// Protected canonical paths are owned by the platform base manifest
// (docs/admission-policy.md 7.2). An overlay may neither override a value at
// these paths nor introduce one the base leaves unset; overlay entries at
// protected paths are skipped while merging.
var (
	protectedRootKeys = map[string]struct{}{
		"service-account":  {},
		"security-context": {},
	}
	protectedContainerKeys = map[string]struct{}{
		"image":            {},
		"security-context": {},
	}
)

func isProtectedKey(canonicalKey string, inContainer bool) bool {
	if inContainer {
		_, ok := protectedContainerKeys[canonicalKey]
		return ok
	}
	_, ok := protectedRootKeys[canonicalKey]
	return ok
}

// stripProtectedContainerKeys drops platform-owned keys from a container that
// exists only in an overlay, so an overlay cannot introduce a protected path
// the base does not define.
func stripProtectedContainerKeys(n *tree.Node) *tree.Node {
	if n == nil || n.Kind != tree.Map {
		return n
	}
	cleaned := tree.NewMap()
	for _, p := range n.Pairs {
		if isProtectedKey(normalize.Key(p.Key), true) {
			continue
		}
		cleaned.Pairs = append(cleaned.Pairs, p)
	}
	return cleaned
}

// adoptNewOverlayValue prepares an overlay value that has no counterpart in
// the base. A containers sequence introduced wholesale by an overlay still
// has its platform-owned image and security-context paths removed, because
// an overlay may not introduce a protected path the base leaves unset.
func adoptNewOverlayValue(canonicalKey string, v *tree.Node) *tree.Node {
	if canonicalKey == "containers" && v != nil && v.Kind == tree.Seq {
		return mergeContainers(tree.NewSeq(nil), v)
	}
	return v
}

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
	return mergeMaps(base, ov, false), nil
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

// mergeMaps merges the overlay mapping ov on top of base. inContainer marks
// that this mapping is a containers[] element, where image and
// security-context are platform-owned paths.
func mergeMaps(base, ov *tree.Node, inContainer bool) *tree.Node {
	out := &tree.Node{Kind: tree.Map, Pairs: make([]tree.Pair, 0, len(base.Pairs)+len(ov.Pairs))}
	out.Pairs = append(out.Pairs, base.Pairs...)

	for _, p := range ov.Pairs {
		canonical := normalize.Key(p.Key)
		if isProtectedKey(canonical, inContainer) {
			continue
		}
		index := -1
		for i := len(out.Pairs) - 1; i >= 0; i-- {
			if out.Pairs[i].Key == p.Key {
				index = i
				break
			}
		}
		if index < 0 {
			out.Pairs = append(out.Pairs, tree.Pair{Key: p.Key, Value: adoptNewOverlayValue(canonical, p.Value)})
			continue
		}
		current := out.Pairs[index].Value
		if current != nil && p.Value != nil {
			if current.Kind == tree.Map && p.Value.Kind == tree.Map {
				out.Pairs[index].Value = mergeMaps(current, p.Value, false)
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
			out.Items = append(out.Items, stripProtectedContainerKeys(item))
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
			out.Items = append(out.Items, stripProtectedContainerKeys(item))
			continue
		}
		out.Items[index] = mergeMaps(out.Items[index], item, true)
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
