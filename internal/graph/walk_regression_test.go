package graph_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"grantmesh/internal/graph"
	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

type walkResult struct {
	allowed bool
	err     error
}

func regLoadSchema(t *testing.T) *schema.Schema {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "schema", "grants.schema"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	s, err := schema.Parse(string(b))
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return s
}

func regRepoSource(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "schema", "grants.schema"))
	if err != nil {
		t.Fatalf("read schema source: %v", err)
	}
	return string(b)
}

func regObj(typ, id string) tuple.Object { return tuple.Object{Type: typ, ID: id} }

func regDirect(typ, id string) tuple.Subject { return tuple.Subject{Type: typ, ID: id} }

func regUserset(typ, id, relation string) tuple.Subject {
	return tuple.Subject{Type: typ, ID: id, Relation: relation}
}

func regInsert(st *tuple.Store, o tuple.Object, relation string, sub tuple.Subject) {
	st.Insert(tuple.Tuple{Object: o, Relation: relation, Subject: sub})
}

func regWalkTimeout(t *testing.T, s *schema.Schema, st *tuple.Store, o tuple.Object, permission string, target tuple.Subject, within time.Duration) (bool, error) {
	t.Helper()
	done := make(chan walkResult, 1)
	go func() {
		allowed, err := graph.Walk(s, st, o, permission, target)
		done <- walkResult{allowed: allowed, err: err}
	}()
	select {
	case res := <-done:
		return res.allowed, res.err
	case <-time.After(within):
		t.Fatalf("graph.Walk(%s %s %s) did not return within %s", o, permission, target, within)
		return false, nil
	}
}

func TestWalkNestedUsersetChain(t *testing.T) {
	s := regLoadSchema(t)
	st := tuple.NewStore()
	regInsert(st, regObj("group", "platform"), "member", regUserset("group", "eng", "member"))
	regInsert(st, regObj("group", "eng"), "member", regDirect("user", "zoe"))
	regInsert(st, regObj("document", "7"), "viewer", regUserset("group", "platform", "member"))

	allowed, err := graph.Walk(s, st, regObj("document", "7"), "view", regDirect("user", "zoe"))
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if !allowed {
		t.Fatal("zoe must be reached through recursively expanded nested usersets")
	}
}

func TestWalkUsersetCycleKeepsOutsideGrant(t *testing.T) {
	s := regLoadSchema(t)
	st := tuple.NewStore()
	// ga <-> gb member cycle, plus a legal direct member on ga.
	regInsert(st, regObj("group", "ga"), "member", regUserset("group", "gb", "member"))
	regInsert(st, regObj("group", "gb"), "member", regUserset("group", "ga", "member"))
	regInsert(st, regObj("group", "ga"), "member", regDirect("user", "zoe"))
	regInsert(st, regObj("document", "20"), "viewer", regUserset("group", "ga", "member"))

	allowed, err := regWalkTimeout(t, s, st, regObj("document", "20"), "view", regDirect("user", "zoe"), 5*time.Second)
	if err != nil {
		t.Fatalf("Walk with userset cycle: %v", err)
	}
	if !allowed {
		t.Fatal("cycle back-edges must be skipped while the outside grant user:zoe still resolves")
	}

	// A cycle with no reachable leaf is a miss, not a hang or error.
	pure := tuple.NewStore()
	regInsert(pure, regObj("group", "g1"), "member", regUserset("group", "g2", "member"))
	regInsert(pure, regObj("group", "g2"), "member", regUserset("group", "g1", "member"))
	regInsert(pure, regObj("document", "21"), "viewer", regUserset("group", "g1", "member"))
	allowed, err = regWalkTimeout(t, s, pure, regObj("document", "21"), "view", regDirect("user", "bob"), 5*time.Second)
	if err != nil {
		t.Fatalf("Walk pure userset cycle: %v", err)
	}
	if allowed {
		t.Fatal("bob is not reachable from the pure cycle")
	}
}

func TestWalkParentCycleTerminates(t *testing.T) {
	s := regLoadSchema(t)
	st := tuple.NewStore()
	regInsert(st, regObj("folder", "cyca"), "parent", regDirect("folder", "cycb"))
	regInsert(st, regObj("folder", "cycb"), "parent", regDirect("folder", "cycc"))
	regInsert(st, regObj("folder", "cycc"), "parent", regDirect("folder", "cyca"))
	regInsert(st, regObj("folder", "cycb"), "viewer", regDirect("user", "loop"))

	allowed, err := regWalkTimeout(t, s, st, regObj("folder", "cyca"), "view", regDirect("user", "loop"), 5*time.Second)
	if err != nil {
		t.Fatalf("Walk ring: %v", err)
	}
	if !allowed {
		t.Fatal("loop is a viewer on cycb reachable via the ring edge")
	}
	allowed, err = regWalkTimeout(t, s, st, regObj("folder", "cyca"), "view", regDirect("user", "nobody"), 5*time.Second)
	if err != nil {
		t.Fatalf("Walk ring missing target: %v", err)
	}
	if allowed {
		t.Fatal("nobody must not be authorized by a parent ring")
	}
}

func TestWalkWildcardAndExclusion(t *testing.T) {
	s := regLoadSchema(t)
	st := tuple.NewStore()
	regInsert(st, regObj("document", "5"), "viewer", tuple.Subject{Type: "user", ID: "*", Wildcard: true})

	allowed, err := graph.Walk(s, st, regObj("document", "5"), "view", regDirect("user", "bob"))
	if err != nil {
		t.Fatalf("Walk wildcard: %v", err)
	}
	if !allowed {
		t.Fatal("user:* must match user:bob")
	}
	allowed, err = graph.Walk(s, st, regObj("document", "5"), "view", regDirect("group", "eng"))
	if err != nil {
		t.Fatalf("Walk wildcard non-user target: %v", err)
	}
	if allowed {
		t.Fatal("user:* must not match group:eng")
	}

	blocked := tuple.NewStore()
	regInsert(blocked, regObj("document", "6"), "viewer", tuple.Subject{Type: "user", ID: "*", Wildcard: true})
	regInsert(blocked, regObj("document", "6"), "blocked", regDirect("user", "bob"))
	allowed, err = graph.Walk(s, blocked, regObj("document", "6"), "view", regDirect("user", "bob"))
	if err != nil {
		t.Fatalf("Walk exclusion: %v", err)
	}
	if allowed {
		t.Fatal("named blocked subject must subtract bob from the wildcard union")
	}
	allowed, err = graph.Walk(s, blocked, regObj("document", "6"), "view", regDirect("user", "carol"))
	if err != nil {
		t.Fatalf("Walk exclusion other user: %v", err)
	}
	if !allowed {
		t.Fatal("carol matches user:* and is not blocked")
	}

	// Wildcard reached through a recursive userset expansion (spec 3.5 + 4.2).
	viaUserset := tuple.NewStore()
	regInsert(viaUserset, regObj("group", "all"), "member", tuple.Subject{Type: "user", ID: "*", Wildcard: true})
	regInsert(viaUserset, regObj("document", "8"), "viewer", regUserset("group", "all", "member"))
	allowed, err = graph.Walk(s, viaUserset, regObj("document", "8"), "view", regDirect("user", "carol"))
	if err != nil {
		t.Fatalf("Walk wildcard through userset: %v", err)
	}
	if !allowed {
		t.Fatal("carol must match user:* reached via group:all#member")
	}
}

func TestWalkDepthBoundFromSchema(t *testing.T) {
	// Repo schema maxDepth=64 must admit a 60-edge chain (the old hardcoded
	// walkLimit of 50 rejected it).
	s := regLoadSchema(t)
	st := tuple.NewStore()
	for i := 0; i < 60; i++ {
		regInsert(st, regObj("folder", "d"+strconv.Itoa(i)), "parent", regDirect("folder", "d"+strconv.Itoa(i+1)))
	}
	regInsert(st, regObj("folder", "d60"), "viewer", regDirect("user", "deep"))
	allowed, err := graph.Walk(s, st, regObj("folder", "d0"), "view", regDirect("user", "deep"))
	if err != nil {
		t.Fatalf("Walk 60-chain under maxDepth=64: %v", err)
	}
	if !allowed {
		t.Fatal("60-edge chain must resolve with schema maxDepth 64")
	}

	// A schema copy declaring a small maxDepth cuts the chain off as a miss.
	src := regRepoSource(t)
	smallSrc := strings.Replace(src, "maxDepth 64", "maxDepth 3", 1)
	small, err := schema.Parse(smallSrc)
	if err != nil {
		t.Fatalf("parse small schema: %v", err)
	}
	smallStore := tuple.NewStore()
	for i := 0; i < 10; i++ {
		regInsert(smallStore, regObj("folder", "z"+strconv.Itoa(i)), "parent", regDirect("folder", "z"+strconv.Itoa(i+1)))
	}
	regInsert(smallStore, regObj("folder", "z10"), "viewer", regDirect("user", "deep"))
	allowed, err = graph.Walk(small, smallStore, regObj("folder", "z0"), "view", regDirect("user", "deep"))
	if err != nil {
		t.Fatalf("depth exhaustion must be a miss, not error: %v", err)
	}
	if allowed {
		t.Fatal("10-edge chain exceeds maxDepth=3 and must miss")
	}
}
