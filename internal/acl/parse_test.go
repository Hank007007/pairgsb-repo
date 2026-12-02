package acl

import "testing"

func TestParseAccessEntries(t *testing.T) {
	a, err := Parse("user::rwx\ngroup::r-x\nother::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	owner, ok := a.Owner()
	if !ok || owner.Perm != AllPerms {
		t.Fatalf("owner = %+v, %v", owner, ok)
	}
	group, ok := a.OwningGroup()
	if !ok || group.Perm != Read|Exec {
		t.Fatalf("owning group = %+v, %v", group, ok)
	}
	other, ok := a.Other()
	if !ok || other.Perm != 0 {
		t.Fatalf("other = %+v, %v", other, ok)
	}
	if a.MaskPresent {
		t.Fatal("MaskPresent = true for an ACL without a mask entry")
	}
}

func TestParseNamedEntriesAndMask(t *testing.T) {
	a, err := Parse("user::rwx\nuser:alice:r--\ngroup::r-x\ngroup:dev:rw-\nmask::r-x\nother::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	users := a.NamedUsers()
	if len(users) != 1 || users[0].Name != "alice" || users[0].Perm != Read {
		t.Fatalf("named users = %+v", users)
	}
	groups := a.NamedGroups()
	if len(groups) != 1 || groups[0].Name != "dev" || groups[0].Perm != Read|Write {
		t.Fatalf("named groups = %+v", groups)
	}
	if !a.MaskPresent {
		t.Fatal("MaskPresent = false for an ACL with a mask entry")
	}
	if m, ok := a.Mask(); !ok || m.Perm != Read|Exec {
		t.Fatalf("mask = %+v, %v", m, ok)
	}
}

func TestParseDefaultEntries(t *testing.T) {
	a, err := Parse("user::rwx\ngroup::r-x\nother::---\ndefault:user::rwx\ndefault:group::r-x\ndefault:other::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(a.Default) != 3 {
		t.Fatalf("Default = %+v", a.Default)
	}
	if _, ok := a.DefaultOwner(); !ok {
		t.Fatal("DefaultOwner not found")
	}
	if _, ok := a.DefaultMask(); ok {
		t.Fatal("DefaultMask found for a default ACL without a mask")
	}
}

func TestParseSkipsBlankAndComment(t *testing.T) {
	a, err := Parse("# header\n\nuser::rw-\ngroup::---\nother::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(a.Access) != 3 {
		t.Fatalf("Access = %+v", a.Access)
	}
}

func TestQualifierMatches(t *testing.T) {
	if !qualifierMatches("1000", 1000, "") {
		t.Fatal("numeric qualifier did not match uid")
	}
	if !qualifierMatches("alice", 7, "alice") {
		t.Fatal("name qualifier did not match name")
	}
	if qualifierMatches("alice", 7, "bob") {
		t.Fatal("name qualifier matched the wrong name")
	}
}
