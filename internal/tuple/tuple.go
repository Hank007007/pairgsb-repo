package tuple

import (
	"fmt"
	"strings"
)

// Object identifies a typed object such as document:42.
type Object struct {
	Type string
	ID   string
}

// Subject identifies the grantee of a relation. Relation is set for usersets
// such as group:eng#member. Wildcard marks subjects such as user:*.
type Subject struct {
	Type     string
	ID       string
	Relation string
	Wildcard bool
}

// Tuple is a single relation fact: Object#Relation@Subject.
type Tuple struct {
	Object   Object
	Relation string
	Subject  Subject
}

func (o Object) String() string {
	return o.Type + ":" + o.ID
}

func (s Subject) String() string {
	if s.Wildcard {
		return s.Type + ":*"
	}
	if s.Relation != "" {
		return s.Type + ":" + s.ID + "#" + s.Relation
	}
	return s.Type + ":" + s.ID
}

func (t Tuple) String() string {
	return t.Object.String() + "#" + t.Relation + "@" + t.Subject.String()
}

// ValidName reports whether s is a legal type, id or relation name.
func ValidName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			continue
		}
		if r >= 'A' && r <= 'Z' {
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		switch r {
		case '_', '-', '.':
			continue
		}
		return false
	}
	return true
}

// ValidID reports whether s is a legal object or subject id. The wildcard
// marker is accepted because it is carried in the id field of wildcard
// subjects.
func ValidID(s string) bool {
	if s == "*" {
		return true
	}
	return ValidName(s)
}

// ParseObject parses a type:id reference.
func ParseObject(s string) (Object, error) {
	i := strings.IndexByte(s, ':')
	if i < 0 {
		return Object{}, fmt.Errorf("tuple: object %q must be type:id", s)
	}
	typ, id := s[:i], s[i+1:]
	if !ValidName(typ) {
		return Object{}, fmt.Errorf("tuple: invalid object type %q", typ)
	}
	if !ValidID(id) {
		return Object{}, fmt.Errorf("tuple: invalid object id %q", id)
	}
	return Object{Type: typ, ID: id}, nil
}

// ParseSubject parses a direct subject, a wildcard subject, or a userset.
func ParseSubject(s string) (Subject, error) {
	if i := strings.IndexByte(s, '#'); i >= 0 {
		base, rel := s[:i], s[i+1:]
		obj, err := ParseObject(base)
		if err != nil {
			return Subject{}, err
		}
		if !ValidName(rel) {
			return Subject{}, fmt.Errorf("tuple: invalid userset relation %q", rel)
		}
		return Subject{Type: obj.Type, ID: obj.ID, Relation: rel}, nil
	}
	obj, err := ParseObject(s)
	if err != nil {
		return Subject{}, err
	}
	if obj.ID == "*" {
		return Subject{Type: obj.Type, ID: "*", Wildcard: true}, nil
	}
	return Subject{Type: obj.Type, ID: obj.ID}, nil
}
