package schema_test

import (
	"testing"

	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

func vObj(typ, id string) tuple.Object { return tuple.Object{Type: typ, ID: id} }

func vDirect(typ, id string) tuple.Subject { return tuple.Subject{Type: typ, ID: id} }

func vWildcard(typ string) tuple.Subject {
	return tuple.Subject{Type: typ, ID: "*", Wildcard: true}
}

func vUserset(typ, id, relation string) tuple.Subject {
	return tuple.Subject{Type: typ, ID: id, Relation: relation}
}

func TestValidateTupleSection81AllowedSubjects(t *testing.T) {
	s := loadRepo(t)
	doc42 := vObj("document", "42")

	cases := []struct {
		name    string
		tup     tuple.Tuple
		wantErr bool
	}{
		{
			name:    "direct user allowed on document.viewer",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vDirect("user", "alice")},
			wantErr: false,
		},
		{
			name:    "wildcard user allowed on document.viewer",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vWildcard("user")},
			wantErr: false,
		},
		{
			name:    "group#member userset allowed on document.viewer",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vUserset("group", "eng", "member")},
			wantErr: false,
		},
		{
			name:    "document#viewer recursive userset allowed",
			tup:     tuple.Tuple{Object: vObj("document", "1"), Relation: "viewer", Subject: vUserset("document", "2", "viewer")},
			wantErr: false,
		},
		{
			name:    "folder direct subject not allowed on document.viewer",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vDirect("folder", "eng")},
			wantErr: true,
		},
		{
			name:    "group wildcard not allowed on folder.viewer",
			tup:     tuple.Tuple{Object: vObj("folder", "eng"), Relation: "viewer", Subject: vWildcard("group")},
			wantErr: true,
		},
		{
			name:    "group#admin userset relation is not declared on group",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vUserset("group", "eng", "admin")},
			wantErr: true,
		},
		{
			name:    "userset naming a permission is rejected",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vUserset("document", "2", "view")},
			wantErr: true,
		},
		{
			name:    "userset referencing unknown subject type",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vUserset("nope", "x", "member")},
			wantErr: true,
		},
		{
			name:    "userset relation exists but is not in allowed set",
			tup:     tuple.Tuple{Object: doc42, Relation: "viewer", Subject: vUserset("folder", "eng", "viewer")},
			wantErr: true,
		},
		{
			name:    "relation name that is a permission is rejected",
			tup:     tuple.Tuple{Object: doc42, Relation: "view", Subject: vDirect("user", "alice")},
			wantErr: true,
		},
		{
			name:    "unknown object type is rejected",
			tup:     tuple.Tuple{Object: vObj("widget", "1"), Relation: "viewer", Subject: vDirect("user", "alice")},
			wantErr: true,
		},
		{
			name:    "illegal object id is rejected",
			tup:     tuple.Tuple{Object: vObj("document", "bad id"), Relation: "viewer", Subject: vDirect("user", "alice")},
			wantErr: true,
		},
		{
			name:    "parent folder relation accepts direct folder",
			tup:     tuple.Tuple{Object: vObj("document", "311"), Relation: "parent", Subject: vDirect("folder", "legal")},
			wantErr: false,
		},
		{
			name:    "parent folder relation rejects user direct",
			tup:     tuple.Tuple{Object: vObj("document", "311"), Relation: "parent", Subject: vDirect("user", "x")},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := schema.ValidateTuple(s, tc.tup)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateTuple(%s) expected error, got nil", tc.tup)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateTuple(%s) unexpected error: %v", tc.tup, err)
			}
		})
	}
}
