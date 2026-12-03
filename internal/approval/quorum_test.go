package approval

import (
	"encoding/base64"
	"testing"
)

func base64Of(t *testing.T, s string) string {
	t.Helper()
	return base64.RawURLEncoding.EncodeToString([]byte(s))
}

func TestRosterMembership(t *testing.T) {
	pub, _ := testKey(t)
	r := NewRoster()
	if r.Contains("alice") {
		t.Fatal("empty roster should not contain alice")
	}
	r.Add("alice", pub)
	if !r.Contains("alice") {
		t.Fatal("roster should contain alice after Add")
	}
	r.Remove("alice")
	if r.Contains("alice") {
		t.Fatal("roster should not contain alice after Remove")
	}
}

func TestRevalidateRosterDropsRemovedApprovers(t *testing.T) {
	r := NewRoster()
	pubA, _ := testKey(t)
	pubB, _ := testKey(t)
	r.Add("alice", pubA)
	r.Add("bob", pubB)

	approvals := []Approval{
		{Approver: "alice", RequestID: "r1"},
		{Approver: "bob", RequestID: "r2"},
	}
	r.Remove("bob")

	kept := RevalidateRoster(approvals, r)
	if len(kept) != 1 || kept[0].Approver != "alice" {
		t.Fatalf("RevalidateRoster() = %+v; want only alice", kept)
	}
}

func TestRevalidateRosterKeepsOrder(t *testing.T) {
	r := NewRoster()
	for _, id := range []string{"a", "b", "c"} {
		pub, _ := testKey(t)
		r.Add(id, pub)
	}
	approvals := []Approval{
		{Approver: "c"},
		{Approver: "a"},
		{Approver: "b"},
	}
	kept := RevalidateRoster(approvals, r)
	if len(kept) != 3 {
		t.Fatalf("len = %d; want 3", len(kept))
	}
	for i, want := range []string{"c", "a", "b"} {
		if kept[i].Approver != want {
			t.Fatalf("kept[%d] = %q; want %q", i, kept[i].Approver, want)
		}
	}
}

func TestSatisfiedWithDistinctApprovers(t *testing.T) {
	approvals := []Approval{
		{Approver: "alice", RequestID: "r1"},
		{Approver: "bob", RequestID: "r2"},
	}
	if !Satisfied(approvals, 2) {
		t.Fatal("two distinct approvers should satisfy a quorum of two")
	}
}

func TestSatisfiedNeedsEnoughApprovers(t *testing.T) {
	approvals := []Approval{{Approver: "alice", RequestID: "r1"}}
	if Satisfied(approvals, 2) {
		t.Fatal("one approver should not satisfy a quorum of two")
	}
	if Satisfied(nil, 1) {
		t.Fatal("no approvals should not satisfy a quorum of one")
	}
	if Satisfied(approvals, 0) {
		t.Fatal("a non-positive requirement is never satisfied")
	}
}
