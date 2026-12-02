package graph

import (
	"fmt"

	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

// walkLimit bounds how deep a single walk descends.
const walkLimit = 50

type walker struct {
	schema *schema.Schema
	store  *tuple.Store
}

// Walk reports whether target is in the subject set that permission expands
// to for obj.
func Walk(s *schema.Schema, st *tuple.Store, obj tuple.Object, permission string, target tuple.Subject) (bool, error) {
	w := &walker{schema: s, store: st}
	subjects, err := w.expandPermission(obj, obj.Type, permission, 0)
	if err != nil {
		return false, err
	}
	return matches(subjects, target), nil
}

func (w *walker) expandPermission(obj tuple.Object, typeName, permission string, depth int) ([]tuple.Subject, error) {
	if depth > walkLimit {
		return nil, nil
	}
	td, ok := w.schema.Types[typeName]
	if !ok {
		return nil, fmt.Errorf("graph: unknown object type %q", typeName)
	}
	def, ok := td.Permissions[permission]
	if !ok {
		return nil, fmt.Errorf("graph: type %q has no permission %q", typeName, permission)
	}
	return w.expand(obj, td, def.Expr, depth)
}

func (w *walker) expand(obj tuple.Object, td *schema.TypeDef, expr schema.Expr, depth int) ([]tuple.Subject, error) {
	if depth > walkLimit {
		return nil, nil
	}
	switch e := expr.(type) {
	case *schema.RelationExpr:
		return w.expandRelation(obj, td, e.Relation, depth)
	case *schema.ComputedExpr:
		out := make([]tuple.Subject, 0)
		for _, t := range w.store.ByObjectRelation(obj, e.Relation) {
			if t.Subject.Wildcard || t.Subject.Relation != "" {
				continue
			}
			subjects, err := w.expandPermission(SubjectObject(t.Subject), obj.Type, e.Permission, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, subjects...)
		}
		return out, nil
	case *schema.UnionExpr:
		left, err := w.expand(obj, td, e.Left, depth)
		if err != nil {
			return nil, err
		}
		if len(left) > 0 {
			return left, nil
		}
		return w.expand(obj, td, e.Right, depth)
	case *schema.ExclusionExpr:
		return w.expand(obj, td, e.Base, depth)
	default:
		return nil, fmt.Errorf("graph: unknown expression %T", expr)
	}
}

func (w *walker) expandRelation(obj tuple.Object, td *schema.TypeDef, relation string, depth int) ([]tuple.Subject, error) {
	if _, ok := td.Relations[relation]; !ok {
		return nil, fmt.Errorf("graph: type %q has no relation %q", td.Name, relation)
	}
	out := make([]tuple.Subject, 0)
	for _, t := range w.store.ByObjectRelation(obj, relation) {
		subjects, err := resolveSubject(w.schema, w.store, t.Subject, depth+1)
		if err != nil {
			return nil, err
		}
		out = append(out, subjects...)
	}
	return out, nil
}
