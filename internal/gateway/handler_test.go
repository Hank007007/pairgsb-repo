package gateway

import (
	"testing"

	"aclwarden/internal/acl"
	"aclwarden/internal/tree"
)

func mustACL(t *testing.T, text string) *acl.ACL {
	t.Helper()
	a, err := acl.Parse(text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return a
}

func TestHandlePermitsOwner(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::---\n"), nil)
	h := NewHandler(root)

	dec := h.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/", Want: acl.Read})
	if !dec.Allowed {
		t.Fatalf("Decision = %+v, want allowed", dec)
	}
}

func TestHandleDeniesOther(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::---\n"), nil)
	h := NewHandler(root)

	dec := h.Handle(Request{Cred: acl.Cred{UID: 42, GID: 42}, Path: "/", Want: acl.Read})
	if dec.Allowed {
		t.Fatalf("Decision = %+v, want denied", dec)
	}
}

func TestHandleNotFound(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::r-x\nother::r-x\n"), nil)
	h := NewHandler(root)

	dec := h.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/missing", Want: acl.Read})
	if dec.Allowed {
		t.Fatalf("Decision = %+v, want denied", dec)
	}
	if dec.Reason != "path not found" {
		t.Fatalf("Reason = %q", dec.Reason)
	}
}

func TestHandleCachesDecision(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::---\n"), nil)
	h := NewHandler(root)

	first := h.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/", Want: acl.Read})
	second := h.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/", Want: acl.Read})
	if !first.Allowed || !second.Allowed {
		t.Fatalf("decisions = %+v, %+v", first, second)
	}
	if second.Reason != "cached" {
		t.Fatalf("second Reason = %q, want cached", second.Reason)
	}
}

func TestInvalidateDropsNodeDecisions(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::---\nother::---\n"), nil)
	h := NewHandler(root)

	h.Handle(Request{Cred: acl.Cred{UID: 0, GID: 0}, Path: "/", Want: acl.Read})
	if h.CacheLen() == 0 {
		t.Fatal("cache is empty after a decision")
	}
	h.Invalidate(root.ID)
	if h.CacheLen() != 0 {
		t.Fatalf("cache length = %d after invalidate", h.CacheLen())
	}
}

func TestHandleNamedGroupWithGroups(t *testing.T) {
	root := tree.NewDir(1, "/", 0, 0, mustACL(t, "user::rwx\ngroup::r-x\nother::---\n"), nil)
	child := root.Create(2, "f", tree.File, 0, 0, acl.Mode{Owner: acl.AllPerms, Group: acl.Read, Other: 0})
	h := NewHandler(root)

	dec := h.Handle(Request{
		Cred: acl.Cred{UID: 7, GID: 0},
		Path: "/f",
		Want: acl.Read,
	})
	if !dec.Allowed {
		t.Fatalf("Decision = %+v, want allowed via owning group", dec)
	}
	_ = child
}
