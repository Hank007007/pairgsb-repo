package schema

import (
	"fmt"

	"grantmesh/internal/tuple"
)

// ValidateTuple checks a tuple before it is written. It reports the first
// problem found.
func ValidateTuple(s *Schema, t tuple.Tuple) error {
	td, ok := s.Types[t.Object.Type]
	if !ok {
		return fmt.Errorf("schema: unknown object type %q", t.Object.Type)
	}
	if !tuple.ValidID(t.Object.ID) || t.Object.ID == "*" {
		return fmt.Errorf("schema: invalid object id %q", t.Object.ID)
	}
	if _, ok := td.Relations[t.Relation]; !ok {
		if _, isPerm := td.Permissions[t.Relation]; isPerm {
			return fmt.Errorf("schema: %q is a permission on %q, not a relation", t.Relation, t.Object.Type)
		}
		return fmt.Errorf("schema: %q has no relation %q", t.Object.Type, t.Relation)
	}

	sub := t.Subject
	if sub.Type == "" || !tuple.ValidName(sub.Type) {
		return fmt.Errorf("schema: invalid subject type %q", sub.Type)
	}
	if sub.Wildcard {
		if sub.ID != "*" {
			return fmt.Errorf("schema: invalid wildcard subject %q", sub.String())
		}
		return nil
	}
	if !tuple.ValidID(sub.ID) || sub.ID == "*" {
		return fmt.Errorf("schema: invalid subject id %q", sub.ID)
	}
	if sub.Relation != "" && !tuple.ValidName(sub.Relation) {
		return fmt.Errorf("schema: invalid subject relation %q", sub.Relation)
	}
	return nil
}
