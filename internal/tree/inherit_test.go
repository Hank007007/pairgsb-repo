package tree

import (
	"testing"

	"aclwarden/internal/acl"
)

func TestInheritWithoutDefaultACL(t *testing.T) {
	parent := &acl.ACL{Access: []acl.Entry{
		{Tag: acl.TagUser, Perm: acl.AllPerms},
		{Tag: acl.TagGroup, Perm: acl.Read | acl.Exec},
		{Tag: acl.TagOther, Perm: 0},
	}}
	child := Inherit(parent, acl.Mode{Owner: acl.AllPerms, Group: acl.Read | acl.Exec, Other: 0}, false)
	if len(child.Access) != 3 {
		t.Fatalf("Access = %+v", child.Access)
	}
	owner, ok := child.Owner()
	if !ok || owner.Perm != acl.AllPerms {
		t.Fatalf("owner = %+v, %v", owner, ok)
	}
	group, ok := child.OwningGroup()
	if !ok || group.Perm != acl.Read|acl.Exec {
		t.Fatalf("owning group = %+v, %v", group, ok)
	}
	if child.MaskPresent {
		t.Fatal("MaskPresent = true for an inherited minimal ACL")
	}
}

func TestInheritCarriesDefaultEntries(t *testing.T) {
	parent, err := acl.Parse(
		"user::rwx\ngroup::r-x\nother::r-x\n" +
			"default:user::rwx\ndefault:group::r-x\ndefault:other::r-x\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	child := Inherit(parent, acl.Mode{Owner: acl.AllPerms, Group: acl.Read | acl.Exec, Other: acl.Read | acl.Exec}, false)
	owner, ok := child.Owner()
	if !ok || owner.Perm != acl.AllPerms {
		t.Fatalf("owner = %+v, %v", owner, ok)
	}
	if len(child.Access) != 3 {
		t.Fatalf("Access = %+v", child.Access)
	}
}

func TestInheritDirGetsDefault(t *testing.T) {
	parent, err := acl.Parse(
		"user::rwx\ngroup::r-x\nother::r-x\n" +
			"default:user::rwx\ndefault:group::r-x\ndefault:other::r-x\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	child := Inherit(parent, acl.Mode{Owner: acl.AllPerms, Group: acl.Read | acl.Exec, Other: acl.Read | acl.Exec}, true)
	if len(child.Default) != 3 {
		t.Fatalf("Default = %+v", child.Default)
	}
}

func TestInheritFileHasNoDefault(t *testing.T) {
	parent, err := acl.Parse(
		"user::rwx\ngroup::r-x\nother::r-x\n" +
			"default:user::rwx\ndefault:group::r-x\ndefault:other::r-x\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	child := Inherit(parent, acl.Mode{Owner: acl.AllPerms, Group: acl.Read | acl.Exec, Other: acl.Read | acl.Exec}, false)
	if len(child.Default) != 0 {
		t.Fatalf("Default = %+v for a non-directory", child.Default)
	}
}

func TestNodeCreate(t *testing.T) {
	root := NewDir(1, "/", 0, 0, mustParse(t, "user::rwx\ngroup::r-x\nother::r-x\n"), nil)
	d := root.Create(2, "d", Dir, 0, 0, acl.Mode{Owner: acl.AllPerms, Group: acl.Read | acl.Exec, Other: acl.Read | acl.Exec})
	if d.Parent != root || d.Kind != Dir {
		t.Fatalf("child = %+v", d)
	}
	found, _ := root.Lookup("d")
	if found != d {
		t.Fatalf("Lookup returned %+v, want %+v", found, d)
	}
}

func mustParse(t *testing.T, text string) *acl.ACL {
	t.Helper()
	a, err := acl.Parse(text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return a
}
