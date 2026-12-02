package gateway

import (
	"testing"

	"aclwarden/internal/acl"
	"aclwarden/internal/tree"
)

func TestSharedDirNamedUserCannotUseGroupBits(t *testing.T) {
	a := mustACL(t, "user::rwx\nuser:alice:r--\ngroup::rwx\nmask::rwx\nother::---\n")
	cred := acl.Cred{UID: 1001, GID: 1000, User: "alice"}
	if got := acl.CheckWithGroups(cred, a, 0, 1000); got != acl.Read {
		t.Fatalf("effective perms = %v, want r--", got)
	}

	root := tree.NewDir(1, "/", 0, 1000, a, nil)
	h := NewHandler(root)
	d := h.Handle(Request{Cred: cred, Path: "/", Want: acl.Write})
	if d.Allowed {
		t.Fatalf("named user got write: %+v", d)
	}
}

func TestOwningGroupStillMasked(t *testing.T) {
	a := mustACL(t, "user::rwx\ngroup::rwx\nmask::r--\nother::---\n")
	cred := acl.Cred{UID: 42, GID: 1000}
	if got := acl.CheckWithGroups(cred, a, 0, 1000); got != acl.Read {
		t.Fatalf("effective perms = %v, want r--", got)
	}

	root := tree.NewDir(1, "/", 0, 1000, a, nil)
	h := NewHandler(root)
	d := h.Handle(Request{Cred: cred, Path: "/", Want: acl.Write})
	if d.Allowed {
		t.Fatalf("owning group got write past mask: %+v", d)
	}
}

func TestParseRejectsNamedEntriesWithoutMask(t *testing.T) {
	if _, err := acl.Parse("user::rwx\nuser:alice:r--\ngroup::rwx\ngroup:dev:rw-\nother::---\n"); err == nil {
		t.Fatal("expected error for named entries without mask")
	}
}

func TestInheritRetainsMaskAndAppliesMode(t *testing.T) {
	parent := mustACL(t, "user::rwx\ngroup::rwx\nother::---\n"+
		"default:user::rwx\ndefault:user:alice:r--\ndefault:group::rwx\ndefault:mask::r-x\ndefault:other::---\n")
	child := tree.Inherit(parent, acl.Mode{Owner: acl.Read | acl.Write, Group: acl.Read, Other: 0}, false)
	if !child.MaskPresent {
		t.Fatal("MaskPresent = false")
	}
	if m, ok := child.Mask(); !ok || m.Perm != acl.Read {
		t.Fatalf("mask = %+v, %v", m, ok)
	}
	owner, _ := child.Owner()
	if owner.Perm != acl.Read|acl.Write {
		t.Fatalf("owner = %v", owner.Perm)
	}
	group, _ := child.OwningGroup()
	if group.Perm != acl.Read {
		t.Fatalf("group = %v", group.Perm)
	}
	users := child.NamedUsers()
	if len(users) != 1 || users[0].Name != "alice" || users[0].Perm != acl.Read {
		t.Fatalf("named users = %+v", users)
	}
	other, _ := child.Other()
	if other.Perm != 0 {
		t.Fatalf("other = %v", other.Perm)
	}
}

func TestInheritDirRetainsDefaultMask(t *testing.T) {
	parent := mustACL(t, "user::rwx\ngroup::rwx\nother::---\n"+
		"default:user::rwx\ndefault:user:alice:r--\ndefault:group::rwx\ndefault:mask::r-x\ndefault:other::---\n")
	child := tree.Inherit(parent, acl.Mode{Owner: acl.AllPerms, Group: acl.AllPerms, Other: 0}, true)
	if !child.DefaultMaskPresent {
		t.Fatal("DefaultMaskPresent = false")
	}
	if _, ok := child.DefaultMask(); !ok {
		t.Fatal("default mask missing")
	}
}

func TestAncestorExecuteRequired(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::r-x\n"), nil)
	a := tree.NewDir(2, "a", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::---\n"), nil)
	f := tree.NewFile(3, "b.txt", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::r--\n"))
	a.AddChild(f)
	root.AddChild(a)
	h := NewHandler(root)
	d := h.Handle(Request{Cred: acl.Cred{UID: 5, GID: 5}, Path: "/a/b.txt", Want: acl.Read})
	if d.Allowed {
		t.Fatalf("read allowed through non-searchable parent: %+v", d)
	}
}

func TestSupplementaryGroupsHonored(t *testing.T) {
	a := mustACL(t, "user::---\ngroup::---\ngroup:dev:rw-\nmask::rw-\nother::---\n")
	searchRoot := mustACL(t, "user::rwx\ngroup::---\nother::r-x\n")
	root := tree.NewDir(1, "/", 0, 0, searchRoot, nil)
	file := tree.NewFile(2, "f", 0, 0, a)
	root.AddChild(file)
	h := NewHandler(root)
	d := h.Handle(Request{Cred: acl.Cred{UID: 7, GID: 8, Groups: []uint32{99}, GroupNames: []string{"dev"}}, Path: "/f", Want: acl.Read})
	if !d.Allowed {
		t.Fatalf("supplementary named group not honored: %+v", d)
	}

	// Owning group via a supplementary gid.
	a2 := mustACL(t, "user::---\ngroup::rwx\nmask::rwx\nother::---\n")
	root2 := tree.NewDir(1, "/", 0, 1000, a2, nil)
	h2 := NewHandler(root2)
	d2 := h2.Handle(Request{Cred: acl.Cred{UID: 7, GID: 8, Groups: []uint32{1000}}, Path: "/", Want: acl.Read})
	if !d2.Allowed {
		t.Fatalf("owning group via supplementary gid not honored: %+v", d2)
	}
}

func TestCacheKeysCallerAndVersion(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::r-x\nother::r-x\n"), nil)
	file := tree.NewFile(2, "f", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::---\n"))
	root.AddChild(file)
	h := NewHandler(root)
	if d := h.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/f", Want: acl.Read}); !d.Allowed {
		t.Fatalf("owner: %+v", d)
	}
	if d := h.Handle(Request{Cred: acl.Cred{UID: 42, GID: 42}, Path: "/f", Want: acl.Read}); d.Allowed {
		t.Fatalf("second caller reused first decision: %+v", d)
	}

	file.SetACL(mustACL(t, "user::rwx\ngroup::---\nother::r--\n"))
	if d := h.Handle(Request{Cred: acl.Cred{UID: 42, GID: 42}, Path: "/f", Want: acl.Read}); !d.Allowed {
		t.Fatalf("stale decision after SetACL: %+v", d)
	}
}

func TestAncestorVersionInvalidatesCache(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::r-x\n"), nil)
	file := tree.NewFile(2, "f", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::r--\n"))
	root.AddChild(file)
	h := NewHandler(root)

	if d := h.Handle(Request{Cred: acl.Cred{UID: 42, GID: 42}, Path: "/f", Want: acl.Read}); !d.Allowed {
		t.Fatalf("initial read: %+v", d)
	}

	root.SetACL(mustACL(t, "user::rwx\ngroup::---\nother::---\n"))
	if d := h.Handle(Request{Cred: acl.Cred{UID: 42, GID: 42}, Path: "/f", Want: acl.Read}); d.Allowed {
		t.Fatalf("stale decision after ancestor SetACL: %+v", d)
	}
}
