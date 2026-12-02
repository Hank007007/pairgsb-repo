package graph

import (
	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

// SubjectObject returns the object a direct subject refers to. It is only
// meaningful for subjects that carry a type and id.
func SubjectObject(s tuple.Subject) tuple.Object {
	return tuple.Object{Type: s.Type, ID: s.ID}
}

// resolveSubject turns one stored subject into the set of subjects it stands
// for. Direct and wildcard subjects stand for themselves; usersets stand for
// the subjects written on the referenced relation.
func resolveSubject(s *schema.Schema, st *tuple.Store, sub tuple.Subject, depth int) ([]tuple.Subject, error) {
	if sub.Relation == "" {
		return []tuple.Subject{sub}, nil
	}
	if depth > walkLimit {
		return nil, nil
	}
	return resolveUserset(s, st, sub)
}

// resolveUserset expands a subject of the form group:x#member by reading the
// member relation on group:x.
func resolveUserset(s *schema.Schema, st *tuple.Store, sub tuple.Subject) ([]tuple.Subject, error) {
	obj := SubjectObject(sub)
	out := make([]tuple.Subject, 0)
	for _, t := range st.ByObjectRelation(obj, sub.Relation) {
		out = append(out, t.Subject)
	}
	return out, nil
}

// matches reports whether target is present in subjects.
func matches(subjects []tuple.Subject, target tuple.Subject) bool {
	for _, s := range subjects {
		if s == target {
			return true
		}
	}
	return false
}
