package acl

import "testing"

func TestCheckOwner(t *testing.T) {
	a, err := Parse("user::rwx\ngroup::---\nother::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cred := Cred{UID: 1000, GID: 1000}
	if got := Check(cred, a, 1000, 1000); got != AllPerms {
		t.Fatalf("owner perms = %v, want rwx", got)
	}
}

func TestCheckOther(t *testing.T) {
	a, err := Parse("user::rwx\ngroup::rwx\nother::r--\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cred := Cred{UID: 4242, GID: 4242}
	if got := Check(cred, a, 1000, 1000); got != Read {
		t.Fatalf("other perms = %v, want r--", got)
	}
}

func TestCheckNamedUser(t *testing.T) {
	a, err := Parse("user::rwx\nuser:alice:r--\ngroup::---\nmask::r--\nother::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cred := Cred{UID: 7, GID: 7, User: "alice"}
	if got := Check(cred, a, 1000, 1000); got != Read {
		t.Fatalf("named user perms = %v, want r--", got)
	}
}

func TestCheckPrimaryGroup(t *testing.T) {
	a, err := Parse("user::---\ngroup::rwx\nmask::rwx\nother::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cred := Cred{UID: 7, GID: 1000}
	if got := Check(cred, a, 1000, 1000); got != AllPerms {
		t.Fatalf("primary group perms = %v, want rwx", got)
	}
}

func TestCheckWithGroupsMatchesSupplementary(t *testing.T) {
	a, err := Parse("user::---\ngroup::---\ngroup:dev:rw-\nmask::rw-\nother::---\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cred := Cred{UID: 7, GID: 8, Groups: []uint32{99, 1000}, GroupNames: []string{"dev"}}
	if got := CheckWithGroups(cred, a, 1000, 1000); got != Read|Write {
		t.Fatalf("supplementary group perms = %v, want rw-", got)
	}
}

func TestCheckNilACL(t *testing.T) {
	cred := Cred{UID: 7, GID: 7}
	if got := Check(cred, nil, 7, 7); got != 0 {
		t.Fatalf("nil ACL perms = %v, want 0", got)
	}
}
