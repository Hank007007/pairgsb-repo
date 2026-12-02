package decode

import (
	"fmt"
	"sort"
	"strings"

	"yamlgrit/internal/normalize"
	"yamlgrit/internal/tree"
)

// FieldKind describes the shape a schema field accepts.
type FieldKind int

const (
	// ScalarField accepts any scalar.
	ScalarField FieldKind = iota
	// MapField accepts a mapping whose entries are validated against
	// Fields when it is non-nil, and otherwise accepted as free-form.
	MapField
	// ListField accepts a sequence whose items are validated against Item
	// when it is non-nil.
	ListField
)

// Field is one entry of the ServiceManifest schema.
type Field struct {
	Kind   FieldKind
	Fields map[string]*Field
	Item   *Field
}

func scalar() *Field  { return &Field{Kind: ScalarField} }
func freeMap() *Field { return &Field{Kind: MapField} }
func obj(fields map[string]*Field) *Field {
	return &Field{Kind: MapField, Fields: fields}
}
func list(item *Field) *Field { return &Field{Kind: ListField, Item: item} }

// ServiceManifestSchema lists the fields a ServiceManifest may carry, keyed by
// canonical field name. Fields not listed here are unknown and are rejected in
// strict mode only.
var ServiceManifestSchema = obj(map[string]*Field{
	"name":               scalar(),
	"namespace":          scalar(),
	"image":              scalar(),
	"image-digest":       scalar(),
	"service-account":    scalar(),
	"serviceaccountname": scalar(),
	"replicas":           scalar(),
	"labels":             freeMap(),
	"annotations":        freeMap(),
	"pod-labels":         freeMap(),
	"pod-annotations":    freeMap(),
	"security-context": obj(map[string]*Field{
		"run-as-user":                scalar(),
		"run-as-non-root":            scalar(),
		"read-only-root-filesystem":  scalar(),
		"privileged":                 scalar(),
		"allow-privilege-escalation": scalar(),
	}),
	"containers": list(obj(map[string]*Field{
		"name":    scalar(),
		"image":   scalar(),
		"command": list(scalar()),
		"args":    list(scalar()),
		"env":     freeMap(),
		"ports": list(obj(map[string]*Field{
			"name":     scalar(),
			"port":     scalar(),
			"protocol": scalar(),
		})),
		"resources": obj(map[string]*Field{
			"cpu-request":    scalar(),
			"cpu-limit":      scalar(),
			"memory-request": scalar(),
			"memory-limit":   scalar(),
		}),
		"security-context": obj(map[string]*Field{
			"run-as-user":                scalar(),
			"run-as-non-root":            scalar(),
			"read-only-root-filesystem":  scalar(),
			"privileged":                 scalar(),
			"allow-privilege-escalation": scalar(),
		}),
	})),
	"resources": obj(map[string]*Field{
		"cpu-request":    scalar(),
		"cpu-limit":      scalar(),
		"memory-request": scalar(),
		"memory-limit":   scalar(),
	}),
})

// UnknownFieldError reports keys that the schema does not define.
type UnknownFieldError struct {
	Fields []string
}

func (e *UnknownFieldError) Error() string {
	return fmt.Sprintf("yamlgrit: unknown field(s): %s", strings.Join(e.Fields, ", "))
}

// CheckUnknownFields validates the keys of root against schema. When strict is
// false the document is accepted without walking its keys; when strict is true
// every key outside the schema is collected and reported by its canonical path.
func CheckUnknownFields(root *tree.Node, schema *Field, strict bool) error {
	if root == nil {
		return nil
	}
	if root.Kind != tree.Map {
		return fmt.Errorf("yamlgrit: ServiceManifest must be a mapping")
	}
	if !strict {
		return nil
	}
	var unknown []string
	collectUnknown(root, schema, "", &unknown)
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return &UnknownFieldError{Fields: unknown}
	}
	return nil
}

func collectUnknown(n *tree.Node, schema *Field, path string, unknown *[]string) {
	if n == nil || schema == nil {
		return
	}
	switch n.Kind {
	case tree.Map:
		if schema.Kind != MapField || schema.Fields == nil {
			return
		}
		for _, p := range n.Pairs {
			// Schema entries are keyed by canonical names, so match on the
			// normalized form; the reported path keeps the spelling as it
			// appears in the document (decode-rules.md 3.2).
			canonical := normalize.Key(p.Key)
			child, ok := schema.Fields[canonical]
			childPath := joinPath(path, p.Key)
			if !ok {
				*unknown = append(*unknown, childPath)
				continue
			}
			collectUnknown(p.Value, child, childPath, unknown)
		}
	case tree.Seq:
		if schema.Kind != ListField || schema.Item == nil {
			return
		}
		for i, item := range n.Items {
			collectUnknown(item, schema.Item, fmt.Sprintf("%s[%d]", path, i), unknown)
		}
	}
}

func joinPath(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + "." + key
}
