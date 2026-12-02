package graph

import (
	"fmt"

	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

// Walk reports whether target belongs to the subject set that permission
// expands to for obj, evaluating the expansion rules of docs/rebac-spec.md.
//
// The evaluation is a membership query over the recursive expansion: union
// branches are each tested against the target (a hit in any branch decides),
// exclusion subtracts the excluded set, usersets expand recursively until
// direct or wildcard subjects, wildcard subjects match concrete subjects of
// the same type, and computed relations re-evaluate the reached object under
// its own type's permission rules.
//
// Traversal depth comes from the schema's maxDepth rather than a fixed
// constant, and cycle detection uses the evaluation states active during
// this single check. Depth exhaustion and cycles only terminate the affected
// branch as a miss; they are not errors and do not hide grants reachable via
// other branches.
func Walk(s *schema.Schema, st *tuple.Store, obj tuple.Object, permission string, target tuple.Subject) (bool, error) {
	maxDepth := s.MaxDepth
	if maxDepth <= 0 {
		maxDepth = schema.DefaultMaxDepth
	}
	w := &walker{schema: s, store: st, maxDepth: maxDepth}
	active := make(map[visitState]struct{})
	return w.permissionContains(obj, obj.Type, permission, target, 0, active)
}

type walker struct {
	schema   *schema.Schema
	store    *tuple.Store
	maxDepth int
}

type stateKind uint8

const (
	statePermission stateKind = iota // evaluation of a permission on an object
	stateRelation                    // expansion of a relation / userset on an object
)

// visitState identifies one evaluation context on the current check's
// recursion stack. Re-entering an active state is a cycle and that branch is
// skipped.
type visitState struct {
	kind    stateKind
	objType string
	objID   string
	name    string
}

func (w *walker) permissionContains(obj tuple.Object, typeName, permission string, target tuple.Subject, depth int, active map[visitState]struct{}) (bool, error) {
	if depth > w.maxDepth {
		return false, nil
	}
	state := visitState{kind: statePermission, objType: obj.Type, objID: obj.ID, name: permission}
	if _, seen := active[state]; seen {
		return false, nil
	}
	td, ok := w.schema.Types[typeName]
	if !ok {
		return false, fmt.Errorf("graph: unknown object type %q", typeName)
	}
	def, ok := td.Permissions[permission]
	if !ok {
		return false, fmt.Errorf("graph: type %q has no permission %q", typeName, permission)
	}
	active[state] = struct{}{}
	defer delete(active, state)

	return w.exprContains(obj, td, def.Expr, target, depth, active)
}

func (w *walker) relationContains(obj tuple.Object, relation string, target tuple.Subject, depth int, active map[visitState]struct{}) (bool, error) {
	if depth > w.maxDepth {
		return false, nil
	}
	state := visitState{kind: stateRelation, objType: obj.Type, objID: obj.ID, name: relation}
	if _, seen := active[state]; seen {
		return false, nil
	}
	td, ok := w.schema.Types[obj.Type]
	if !ok {
		return false, fmt.Errorf("graph: unknown object type %q", obj.Type)
	}
	if _, ok := td.Relations[relation]; !ok {
		return false, fmt.Errorf("graph: type %q has no relation %q", obj.Type, relation)
	}
	active[state] = struct{}{}
	defer delete(active, state)

	for _, t := range w.store.ByObjectRelation(obj, relation) {
		hit, err := w.subjectContains(t.Subject, target, depth, active)
		if err != nil {
			return false, err
		}
		if hit {
			return true, nil
		}
	}
	return false, nil
}

// subjectContains tests one stored tuple subject (a direct subject, a
// wildcard, or a userset) against the checked target.
func (w *walker) subjectContains(candidate tuple.Subject, target tuple.Subject, depth int, active map[visitState]struct{}) (bool, error) {
	if candidate == target {
		return true, nil
	}
	if candidate.IsWildcard() {
		return wildcardMatches(candidate, target), nil
	}
	if candidate.Relation != "" {
		// A userset denotes the member set of candidate's object#relation;
		// expand it recursively (spec 3.5).
		return w.relationContains(SubjectObject(candidate), candidate.Relation, target, depth+1, active)
	}
	// Direct subjects compare on type and id; equality was checked above and
	// direct subjects are never expanded (spec 3.2).
	return false, nil
}

func (w *walker) exprContains(obj tuple.Object, td *schema.TypeDef, expr schema.Expr, target tuple.Subject, depth int, active map[visitState]struct{}) (bool, error) {
	switch e := expr.(type) {
	case *schema.RelationExpr:
		return w.relationContains(obj, e.Relation, target, depth, active)

	case *schema.ComputedExpr:
		return w.computedContains(obj, td, e.Relation, e.Permission, target, depth, active)

	case *schema.UnionExpr:
		// Every branch is consulted for the target; a miss in one branch does
		// not discard the others (spec 2.4 rule 2, 3.1).
		hit, err := w.exprContains(obj, td, e.Left, target, depth, active)
		if err != nil || hit {
			return hit, err
		}
		return w.exprContains(obj, td, e.Right, target, depth, active)

	case *schema.ExclusionExpr:
		inBase, err := w.exprContains(obj, td, e.Base, target, depth, active)
		if err != nil {
			return false, err
		}
		if !inBase {
			return false, nil
		}
		excluded, err := w.exprContains(obj, td, e.Exclude, target, depth, active)
		if err != nil {
			return false, err
		}
		return !excluded, nil

	default:
		return false, fmt.Errorf("graph: unknown expression %T", expr)
	}
}

// computedContains evaluates Relation->Permission': it takes every subject
// of relation on obj and re-evaluates permission on each reached object T
// under T's own type rules (spec 2.4 rule 3, 3.4). The exclusion, wildcard
// and multi-hop rules declared on T's type therefore apply.
func (w *walker) computedContains(obj tuple.Object, td *schema.TypeDef, relation, permission string, target tuple.Subject, depth int, active map[visitState]struct{}) (bool, error) {
	if _, ok := td.Relations[relation]; !ok {
		return false, fmt.Errorf("graph: type %q has no relation %q", td.Name, relation)
	}
	for _, t := range w.store.ByObjectRelation(obj, relation) {
		candidate := t.Subject
		// A computed jump reaches a concrete object named by a direct subject.
		// Userset/wildcard subjects cannot occur on a schema-valid computed
		// relation (write validation enforces the declared allowed set).
		if candidate.Relation != "" || candidate.IsWildcard() {
			continue
		}
		reached := SubjectObject(candidate)
		hit, err := w.permissionContains(reached, reached.Type, permission, target, depth+1, active)
		if err != nil {
			return false, err
		}
		if hit {
			return true, nil
		}
	}
	return false, nil
}
