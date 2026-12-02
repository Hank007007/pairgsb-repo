package graph

import "grantmesh/internal/tuple"

// SubjectObject returns the typed object a subject refers to. For direct
// subjects and usersets this is the object carrying the id.
func SubjectObject(s tuple.Subject) tuple.Object {
	return tuple.Object{Type: s.Type, ID: s.ID}
}

// wildcardMatches implements spec section 4.2: a type:* grant stands for any
// concrete direct subject of the same type. In particular user:* matches any
// user:<id> regardless of the id's literal value, and it never matches
// usersets or subjects of another type.
func wildcardMatches(wildcard, target tuple.Subject) bool {
	if target.Relation != "" {
		return false
	}
	if target.IsWildcard() {
		return wildcard.Type == target.Type
	}
	return wildcard.Type == target.Type && target.ID != "" && target.ID != "*"
}
