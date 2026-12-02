package tuple_test

import (
	"testing"

	"grantmesh/internal/tuple"
)

func TestInsertAndRead(t *testing.T) {
	st := tuple.NewStore()
	obj := tuple.Object{Type: "document", ID: "1"}
	sub := tuple.Subject{Type: "user", ID: "alice"}
	tup := tuple.Tuple{Object: obj, Relation: "viewer", Subject: sub}

	if !st.Insert(tup) {
		t.Fatal("first insert should report a change")
	}
	if st.Insert(tup) {
		t.Fatal("duplicate insert should not report a change")
	}
	got := st.ByObjectRelation(obj, "viewer")
	if len(got) != 1 || got[0] != tup {
		t.Fatalf("stored tuples = %v, want [%v]", got, tup)
	}
}

func TestDelete(t *testing.T) {
	st := tuple.NewStore()
	obj := tuple.Object{Type: "folder", ID: "eng"}
	sub := tuple.Subject{Type: "user", ID: "bob"}
	tup := tuple.Tuple{Object: obj, Relation: "viewer", Subject: sub}
	st.Insert(tup)

	if !st.Delete(tup) {
		t.Fatal("delete of existing tuple should report a change")
	}
	if st.Delete(tup) {
		t.Fatal("second delete should not report a change")
	}
	if got := st.ByObjectRelation(obj, "viewer"); len(got) != 0 {
		t.Fatalf("stored tuples after delete = %v, want empty", got)
	}
}

func TestParseSubjectForms(t *testing.T) {
	cases := []struct {
		in       string
		wantType string
		wantID   string
		wantRel  string
		wantWild bool
	}{
		{"user:alice", "user", "alice", "", false},
		{"user:*", "user", "*", "", true},
		{"group:eng-platform#member", "group", "eng-platform", "member", false},
	}
	for _, tc := range cases {
		sub, err := tuple.ParseSubject(tc.in)
		if err != nil {
			t.Fatalf("ParseSubject(%q): %v", tc.in, err)
		}
		if sub.Type != tc.wantType || sub.ID != tc.wantID || sub.Relation != tc.wantRel || sub.Wildcard != tc.wantWild {
			t.Fatalf("ParseSubject(%q) = %+v", tc.in, sub)
		}
	}
}

func TestParseObjectRejectsMissingType(t *testing.T) {
	if _, err := tuple.ParseObject("document"); err == nil {
		t.Fatal("expected error for object without type")
	}
}
