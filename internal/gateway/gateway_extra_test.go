package gateway

import (
	"testing"

	"aclwarden/internal/acl"
	"aclwarden/internal/tree"
)

func TestHandleUsesTargetACL(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::r-x\nother::r-x\n"), nil)
	file := tree.NewFile(2, "report.txt", 0, 0, mustACL(t, "user::r--\ngroup::r--\nother::---\n"))
	root.AddChild(file)

	owner := NewHandler(root)
	dec := owner.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/report.txt", Want: acl.Read})
	if !dec.Allowed {
		t.Fatalf("owner read on file: %+v", dec)
	}

	other := NewHandler(root)
	dec = other.Handle(Request{Cred: acl.Cred{UID: 5, GID: 5}, Path: "/report.txt", Want: acl.Read})
	if dec.Allowed {
		t.Fatalf("other read on owner-only file: %+v", dec)
	}
}

func TestHandleNestedPathIsResolved(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::r-x\nother::r-x\n"), nil)
	d := tree.NewDir(2, "a", 0, 0, mustACL(t, "user::rwx\ngroup::r-x\nother::r-x\n"), nil)
	root.AddChild(d)
	f := tree.NewFile(3, "b.txt", 0, 0, mustACL(t, "user::rwx\ngroup::r--\nother::r--\n"))
	d.AddChild(f)
	h := NewHandler(root)

	dec := h.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/a/b.txt", Want: acl.Read})
	if !dec.Allowed {
		t.Fatalf("read on nested file: %+v", dec)
	}
}
