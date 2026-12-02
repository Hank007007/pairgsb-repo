package schema

import (
	"fmt"

	"grantmesh/internal/tuple"
)

// ValidateTuple checks a tuple before it is written according to spec
// section 8.1. Any failure rejects the whole write without touching the
// store or its version. It reports the first problem found.
func ValidateTuple(s *Schema, t tuple.Tuple) error {
	td, ok := s.Types[t.Object.Type]
	if !ok {
		return fmt.Errorf("schema: unknown object type %q", t.Object.Type)
	}
	if !tuple.ValidID(t.Object.ID) || t.Object.ID == "*" {
		return fmt.Errorf("schema: invalid object id %q", t.Object.ID)
	}
	rel, ok := td.Relations[t.Relation]
	if !ok {
		if _, isPerm := td.Permissions[t.Relation]; isPerm {
			return fmt.Errorf("schema: %q is a permission on %q, not a relation", t.Relation, t.Object.Type)
		}
		return fmt.Errorf("schema: %q has no relation %q", t.Object.Type, t.Relation)
	}

	sub := t.Subject
	if err := tuple.ValidateSubject(sub); err != nil {
		return err
	}

	switch {
	case sub.IsWildcard():
		if !relationAllows(rel, SubjectRef{Type: sub.Type, Wildcard: true}) {
			return fmt.Errorf("schema: relation %s.%s does not allow wildcard subject %s:*",
				t.Object.Type, t.Relation, sub.Type)
		}
		return nil

	case sub.Relation != "":
		subjectType, ok := s.Types[sub.Type]
		if !ok {
			return fmt.Errorf("schema: userset subject references unknown type %q", sub.Type)
		}
		if _, ok := subjectType.Relations[sub.Relation]; !ok {
			if _, isPerm := subjectType.Permissions[sub.Relation]; isPerm {
				return fmt.Errorf("schema: userset %s#%s names a permission on %q, not a relation",
					sub.Type, sub.Relation, sub.Type)
			}
			return fmt.Errorf("schema: type %q has no relation %q referenced by userset %s",
				sub.Type, sub.Relation, sub.String())
		}
		if !relationAllows(rel, SubjectRef{Type: sub.Type, Relation: sub.Relation}) {
			return fmt.Errorf("schema: relation %s.%s does not allow userset %s#%s",
				t.Object.Type, t.Relation, sub.Type, sub.Relation)
		}
		return nil

	default:
		if !relationAllows(rel, SubjectRef{Type: sub.Type}) {
			return fmt.Errorf("schema: relation %s.%s does not allow direct subject of type %q",
				t.Object.Type, t.Relation, sub.Type)
		}
		return nil
	}
}

// relationAllows reports whether rel's declared allowed-subject set contains
// a ref matching want. Direct refs match Relation=="" and Wildcard=false;
// wildcard refs match Wildcard=true with the same type; userset refs match
// the same type and relation name.
func relationAllows(rel *RelationDef, want SubjectRef) bool {
	for _, allowed := range rel.Allowed {
		if allowed.Type != want.Type {
			continue
		}
		switch {
		case want.Wildcard:
			if allowed.Wildcard {
				return true
			}
		case want.Relation != "":
			if !allowed.Wildcard && allowed.Relation == want.Relation {
				return true
			}
		default:
			if !allowed.Wildcard && allowed.Relation == "" {
				return true
			}
		}
	}
	return false
}
