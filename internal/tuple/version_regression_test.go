package tuple_test

import (
	"testing"

	"grantmesh/internal/tuple"
)

func TestDeleteAdvancesStoreVersion(t *testing.T) {
	st := tuple.NewStore()
	tup := tuple.Tuple{
		Object:   tuple.Object{Type: "document", ID: "88"},
		Relation: "editor",
		Subject:  tuple.Subject{Type: "user", ID: "erin"},
	}
	if !st.Insert(tup) {
		t.Fatal("first insert should change the store")
	}
	if got := st.Version(); got != 1 {
		t.Fatalf("version after insert = %d, want 1", got)
	}
	if !st.Delete(tup) {
		t.Fatal("delete of an existing tuple should report removed")
	}
	if got := st.Version(); got != 2 {
		t.Fatalf("version after delete = %d, want 2 (deletion must advance version)", got)
	}
	if st.Delete(tup) {
		t.Fatal("second delete should report no removal")
	}
	if got := st.Version(); got != 2 {
		t.Fatalf("version after no-op delete = %d, want still 2", got)
	}
}

func TestDuplicateInsertDoesNotAdvanceVersion(t *testing.T) {
	st := tuple.NewStore()
	tup := tuple.Tuple{
		Object:   tuple.Object{Type: "document", ID: "1"},
		Relation: "viewer",
		Subject:  tuple.Subject{Type: "user", ID: "alice"},
	}
	st.Insert(tup)
	if st.Insert(tup) {
		t.Fatal("duplicate insert should report no change")
	}
	if got := st.Version(); got != 1 {
		t.Fatalf("duplicate insert must be idempotent and keep version 1, got %d", got)
	}
}

func TestValidateSubjectForms(t *testing.T) {
	cases := []struct {
		name    string
		sub     tuple.Subject
		wantErr bool
	}{
		{"direct user", tuple.Subject{Type: "user", ID: "alice"}, false},
		{"parsed wildcard", tuple.Subject{Type: "user", ID: "*", Wildcard: true}, false},
		{"wildcard without flag", tuple.Subject{Type: "user", ID: "*"}, false},
		{"userset", tuple.Subject{Type: "group", ID: "eng", Relation: "member"}, false},
		{"empty type", tuple.Subject{Type: "", ID: "alice"}, true},
		{"id with space", tuple.Subject{Type: "user", ID: "no space"}, true},
		{"wildcard carrying relation", tuple.Subject{Type: "user", ID: "*", Wildcard: true, Relation: "member"}, true},
		{"userset with wildcard base id", tuple.Subject{Type: "group", ID: "*", Relation: "member"}, true},
		{"illegal userset relation", tuple.Subject{Type: "group", ID: "eng", Relation: "bad rel!"}, true},
		{"empty id", tuple.Subject{Type: "user", ID: ""}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tuple.ValidateSubject(tc.sub)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateSubject(%+v) expected error", tc.sub)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateSubject(%+v) unexpected error: %v", tc.sub, err)
			}
		})
	}
}
