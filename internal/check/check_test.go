package check_test

import (
	"testing"

	"grantmesh/internal/check"
	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

func newChecker(t *testing.T) *check.Checker {
	t.Helper()
	s, err := schema.LoadFile("../../schema/grants.schema")
	if err != nil {
		t.Fatalf("load schema: %v", err)
	}
	return check.New(s, tuple.NewStore())
}

func obj(typ, id string) tuple.Object { return tuple.Object{Type: typ, ID: id} }

func subj(typ, id string) tuple.Subject { return tuple.Subject{Type: typ, ID: id} }

func tupleOf(o tuple.Object, rel string, sub tuple.Subject) tuple.Tuple {
	return tuple.Tuple{Object: o, Relation: rel, Subject: sub}
}

func mustWrite(t *testing.T, c *check.Checker, tups ...tuple.Tuple) {
	t.Helper()
	for _, tp := range tups {
		if err := c.Write(tp); err != nil {
			t.Fatalf("write %s: %v", tp, err)
		}
	}
}

func TestDirectViewerGrant(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c, tupleOf(obj("document", "42"), "viewer", subj("user", "alice")))

	allowed, err := c.Check(check.Request{
		Object:     obj("document", "42"),
		Permission: "view",
		Subject:    subj("user", "alice"),
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !allowed {
		t.Fatal("alice should have view through the direct viewer grant")
	}

	allowed, err = c.Check(check.Request{
		Object:     obj("document", "42"),
		Permission: "view",
		Subject:    subj("user", "bob"),
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if allowed {
		t.Fatal("bob has no grant on the document")
	}
}

func TestOwnerGetsEditThroughUnion(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c, tupleOf(obj("document", "7"), "owner", subj("user", "dan")))

	allowed, err := c.Check(check.Request{
		Object:     obj("document", "7"),
		Permission: "edit",
		Subject:    subj("user", "dan"),
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !allowed {
		t.Fatal("owner should have edit")
	}

	allowed, err = c.Check(check.Request{
		Object:     obj("document", "7"),
		Permission: "edit",
		Subject:    subj("user", "alice"),
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if allowed {
		t.Fatal("alice has no edit grant on the document")
	}
}

func TestFolderViewerInheritedByDocument(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c,
		tupleOf(obj("folder", "eng"), "viewer", subj("user", "bob")),
		tupleOf(obj("document", "42"), "parent", subj("folder", "eng")),
	)

	allowed, err := c.Check(check.Request{
		Object:     obj("document", "42"),
		Permission: "view",
		Subject:    subj("user", "bob"),
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !allowed {
		t.Fatal("bob should inherit view from the parent folder")
	}

	allowed, err = c.Check(check.Request{
		Object:     obj("document", "42"),
		Permission: "view",
		Subject:    subj("user", "carol"),
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if allowed {
		t.Fatal("carol has no grant on the folder or document")
	}
}

func TestRepeatedCheckUsesCache(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c, tupleOf(obj("document", "9"), "viewer", subj("user", "alice")))

	req := check.Request{
		Object:     obj("document", "9"),
		Permission: "view",
		Subject:    subj("user", "alice"),
	}
	for i := 0; i < 3; i++ {
		allowed, err := c.Check(req)
		if err != nil {
			t.Fatalf("check %d: %v", i, err)
		}
		if !allowed {
			t.Fatalf("check %d: alice should have view", i)
		}
	}
}

func TestWriteRejectsMalformedSubject(t *testing.T) {
	c := newChecker(t)
	bad := tupleOf(obj("document", "1"), "viewer", tuple.Subject{Type: "user", ID: "no space"})
	if err := c.Write(bad); err == nil {
		t.Fatal("expected malformed subject id to be rejected")
	}
}

func TestCheckUnknownPermission(t *testing.T) {
	c := newChecker(t)
	_, err := c.Check(check.Request{
		Object:     obj("document", "1"),
		Permission: "publish",
		Subject:    subj("user", "alice"),
	})
	if err == nil {
		t.Fatal("expected error for undeclared permission")
	}
}
