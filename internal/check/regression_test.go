package check_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"grantmesh/internal/check"
	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

type checkResult struct {
	allowed bool
	err     error
}

func regParseSubject(t *testing.T, raw string) tuple.Subject {
	t.Helper()
	sub, err := tuple.ParseSubject(raw)
	if err != nil {
		t.Fatalf("ParseSubject(%q): %v", raw, err)
	}
	return sub
}

func regCheck(t *testing.T, c *check.Checker, o tuple.Object, permission string, sub tuple.Subject) bool {
	t.Helper()
	allowed, err := c.Check(check.Request{Object: o, Permission: permission, Subject: sub})
	if err != nil {
		t.Fatalf("check %s %s %s: unexpected error: %v", o, permission, sub, err)
	}
	return allowed
}

// regCheckTimeout runs a check and fails the test if it does not return within
// within; it guards against cycle-induced hangs (spec 5.1, report item 8).
func regCheckTimeout(t *testing.T, c *check.Checker, req check.Request, within time.Duration) bool {
	t.Helper()
	done := make(chan checkResult, 1)
	go func() {
		allowed, err := c.Check(req)
		done <- checkResult{allowed: allowed, err: err}
	}()
	select {
	case res := <-done:
		if res.err != nil {
			t.Fatalf("check %s %s %s: unexpected error: %v", req.Object, req.Permission, req.Subject, res.err)
		}
		return res.allowed
	case <-time.After(within):
		t.Fatalf("check %s %s %s did not return within %s (possible cycle hang)",
			req.Object, req.Permission, req.Subject, within)
		return false
	}
}

func regParentChain(t *testing.T, c *check.Checker, prefix string, edges int, bottomUser string) {
	t.Helper()
	for i := 0; i < edges; i++ {
		child := obj("folder", fmt.Sprintf("%s%d", prefix, i))
		parent := subj("folder", fmt.Sprintf("%s%d", prefix, i+1))
		mustWrite(t, c, tupleOf(child, "parent", parent))
	}
	bottom := obj("folder", fmt.Sprintf("%s%d", prefix, edges))
	mustWrite(t, c, tupleOf(bottom, "viewer", subj("user", bottomUser)))
}

func regSchemaWithMaxDepth(t *testing.T, maxDepth int) *schema.Schema {
	t.Helper()
	b, err := os.ReadFile("../../schema/grants.schema")
	if err != nil {
		t.Fatalf("read repo schema: %v", err)
	}
	src := strings.Replace(string(b), "maxDepth 64", fmt.Sprintf("maxDepth %d", maxDepth), 1)
	s, err := schema.Parse(src)
	if err != nil {
		t.Fatalf("parse schema with maxDepth=%d: %v", maxDepth, err)
	}
	return s
}

// Report item 1: parent-folder rules must be evaluated under the parent's
// own type, including the parent's blocked exclusion and auditor relation.
func TestRegressionParentRulesPropagate(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c,
		tupleOf(obj("folder", "legal"), "viewer", subj("user", "x")),
		tupleOf(obj("folder", "legal"), "blocked", subj("user", "x")),
		tupleOf(obj("document", "311"), "parent", subj("folder", "legal")),
	)
	if regCheck(t, c, obj("document", "311"), "view", subj("user", "x")) {
		t.Fatal("user:x is blocked on folder:legal; document:311 view must be denied")
	}

	mustWrite(t, c, tupleOf(obj("folder", "legal"), "viewer", subj("user", "y")))
	if !regCheck(t, c, obj("document", "311"), "view", subj("user", "y")) {
		t.Fatal("user:y is a viewer of folder:legal and must inherit view on document:311")
	}
	if regCheck(t, c, obj("folder", "legal"), "view", subj("user", "x")) {
		t.Fatal("user:x must be denied view on folder:legal itself through blocked")
	}

	eng := newChecker(t)
	mustWrite(t, eng,
		tupleOf(obj("folder", "eng"), "auditor", subj("user", "amy")),
		tupleOf(obj("document", "42"), "parent", subj("folder", "eng")),
	)
	if !regCheck(t, eng, obj("document", "42"), "view", subj("user", "amy")) {
		t.Fatal("amy is auditor on folder:eng; document:42 must inherit view via folder.view")
	}
}

// Report item 2: union must consult every branch, and but_not must subtract.
func TestRegressionUnionAllBranchesAndExclusion(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c,
		tupleOf(obj("document", "42"), "viewer", subj("user", "alice")),
		tupleOf(obj("document", "42"), "editor", subj("user", "bob")),
	)
	if !regCheck(t, c, obj("document", "42"), "view", subj("user", "bob")) {
		t.Fatal("bob matches the editor branch even though viewer branch also has tuples")
	}
	if !regCheck(t, c, obj("document", "42"), "view", subj("user", "alice")) {
		t.Fatal("alice must still match the viewer branch")
	}
	if regCheck(t, c, obj("document", "42"), "view", subj("user", "carol")) {
		t.Fatal("carol has no grant on document:42")
	}

	blocked := newChecker(t)
	mustWrite(t, blocked,
		tupleOf(obj("document", "99"), "viewer", subj("user", "bob")),
		tupleOf(obj("document", "99"), "blocked", subj("user", "bob")),
	)
	if regCheck(t, blocked, obj("document", "99"), "view", subj("user", "bob")) {
		t.Fatal("bob is in both viewer and blocked; but_not blocked must deny")
	}
}

// Report item 3: nested usersets expand recursively to direct subjects.
func TestRegressionNestedUsersetExpansion(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c,
		tupleOf(obj("group", "platform"), "member", regParseSubject(t, "group:eng#member")),
		tupleOf(obj("group", "eng"), "member", subj("user", "zoe")),
		tupleOf(obj("document", "7"), "viewer", regParseSubject(t, "group:platform#member")),
	)
	if !regCheck(t, c, obj("document", "7"), "view", subj("user", "zoe")) {
		t.Fatal("zoe is reachable through two nested userset layers and must be allowed")
	}
	if regCheck(t, c, obj("document", "7"), "view", subj("user", "nobody")) {
		t.Fatal("nobody is not a member of the nested groups")
	}
}

// Report item 4: user:* matches any concrete user regardless of id literal.
func TestRegressionWildcardSubject(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c, tupleOf(obj("document", "5"), "viewer", regParseSubject(t, "user:*")))
	for _, id := range []string{"bob", "alice", "u-42"} {
		if !regCheck(t, c, obj("document", "5"), "view", subj("user", id)) {
			t.Fatalf("user:%s must match user:* viewer grant", id)
		}
	}
	if regCheck(t, c, obj("document", "5"), "view", subj("group", "eng")) {
		t.Fatal("user:* must not match a non-user subject")
	}
}

// Report item 5: writes are validated against the schema allowed set and
// userset relation declarations; invalid writes change nothing.
func TestRegressionWriteValidation(t *testing.T) {
	c := newChecker(t)
	badUserset := tupleOf(obj("document", "42"), "viewer", regParseSubject(t, "group:eng#admin"))
	if err := c.Write(badUserset); err == nil {
		t.Fatal("write document:42 viewer group:eng#admin must be rejected (admin is not a group relation / not allowed)")
	}
	badDirect := tupleOf(obj("document", "42"), "viewer", subj("folder", "eng"))
	if err := c.Write(badDirect); err == nil {
		t.Fatal("write document:42 viewer folder:eng must be rejected (folder not an allowed direct viewer type)")
	}
	badPermissionUserset := tupleOf(obj("document", "1"), "viewer", regParseSubject(t, "document:2#view"))
	if err := c.Write(badPermissionUserset); err == nil {
		t.Fatal("userset referencing permission document#view must be rejected")
	}
	if got := c.Store.Version(); got != 0 {
		t.Fatalf("rejected writes must not advance tuple version, got %d", got)
	}

	// Schema-valid forms are accepted and advance the version.
	mustWrite(t, c, tupleOf(obj("document", "42"), "viewer", regParseSubject(t, "group:eng#member")))
	mustWrite(t, c, tupleOf(obj("document", "42"), "viewer", subj("user", "alice")))
	if got := c.Store.Version(); got != 2 {
		t.Fatalf("valid writes should advance version to 2, got %d", got)
	}
	if !regCheck(t, c, obj("document", "42"), "view", subj("user", "alice")) {
		t.Fatal("alice written after rejected writes must be allowed")
	}
}

// Report item 6 / INC-2024-0402: deletion advances the store version and the
// versioned cache re-evaluates, so revocation takes effect immediately.
func TestRegressionRevokeInvalidatesCachedDecision(t *testing.T) {
	c := newChecker(t)
	erin := subj("user", "erin")
	grant := tupleOf(obj("document", "88"), "editor", erin)
	mustWrite(t, c, grant)
	if got := c.Store.Version(); got != 1 {
		t.Fatalf("after insert version = %d, want 1", got)
	}
	for i := 0; i < 2; i++ {
		if !regCheck(t, c, obj("document", "88"), "edit", erin) {
			t.Fatalf("pre-revoke check %d: erin should have edit", i)
		}
	}
	if !c.Remove(grant) {
		t.Fatal("delete of existing grant should report removed=true")
	}
	if got := c.Store.Version(); got != 2 {
		t.Fatalf("after delete version = %d, want 2 (deletion must advance version)", got)
	}
	if regCheck(t, c, obj("document", "88"), "edit", erin) {
		t.Fatal("erin's revoked edit must be denied; stale cached allow decision must not be served")
	}
	if c.Remove(grant) {
		t.Fatal("second delete of the same tuple should report removed=false")
	}
	if got := c.Store.Version(); got != 2 {
		t.Fatalf("no-op delete must not advance version, got %d", got)
	}
}

// Report item 7: traversal depth is the schema maxDepth, not a fixed 50.
// A 60-edge parent chain (within the repo schema's maxDepth=64) must resolve.
func TestRegressionDeepChainUsesSchemaMaxDepth(t *testing.T) {
	c := newChecker(t)
	regParentChain(t, c, "deep", 60, "deep")
	if !regCheck(t, c, obj("folder", "deep0"), "view", subj("user", "deep")) {
		t.Fatal("60-edge parent chain with grant at the bottom must resolve under maxDepth=64")
	}

	// A schema copy with a raised maxDepth must be honored: 60 edges fit 100.
	raised := check.New(regSchemaWithMaxDepth(t, 100), tuple.NewStore())
	regParentChain(t, raised, "rise", 60, "deep")
	if !regCheck(t, raised, obj("folder", "rise0"), "view", subj("user", "deep")) {
		t.Fatal("60-edge chain must resolve when schema maxDepth is raised to 100")
	}

	// A chain beyond the declared maxDepth terminates that branch as a miss,
	// without an error (spec 5.1).
	capped := check.New(regSchemaWithMaxDepth(t, 4), tuple.NewStore())
	regParentChain(t, capped, "cap", 10, "deep")
	allowed, err := capped.Check(check.Request{
		Object:     obj("folder", "cap0"),
		Permission: "view",
		Subject:    subj("user", "deep"),
	})
	if err != nil {
		t.Fatalf("depth exhaustion must not be an error: %v", err)
	}
	if allowed {
		t.Fatal("10-edge chain exceeds maxDepth=4 and must be treated as a miss")
	}
}

// Report item 8: parent cycles must not hang the check, and grants reachable
// outside the cyclic back-edges still decide correctly.
func TestRegressionParentCycleTerminates(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c,
		tupleOf(obj("folder", "cyca"), "parent", subj("folder", "cycb")),
		tupleOf(obj("folder", "cycb"), "parent", subj("folder", "cycc")),
		tupleOf(obj("folder", "cycc"), "parent", subj("folder", "cyca")),
		tupleOf(obj("folder", "cycb"), "viewer", subj("user", "loop")),
	)
	reqLoop := check.Request{Object: obj("folder", "cyca"), Permission: "view", Subject: subj("user", "loop")}
	if !regCheckTimeout(t, c, reqLoop, 5*time.Second) {
		t.Fatal("loop user has a viewer grant on cycb reachable through the ring")
	}
	reqNobody := check.Request{Object: obj("folder", "cyca"), Permission: "view", Subject: subj("user", "nobody")}
	if regCheckTimeout(t, c, reqNobody, 5*time.Second) {
		t.Fatal("nobody has no grant anywhere in the ring")
	}
}

// TestRegressionCrossTypeJumpUsesTargetRules mirrors INC-2024-0117: a
// project-side group grant must not leak into a document that only points at
// the shared folder, while both project and document evaluate the folder's
// own view rule (including its nested userset) through the parent jump.
func TestRegressionCrossTypeJumpUsesTargetRules(t *testing.T) {
	c := newChecker(t)
	mustWrite(t, c,
		tupleOf(obj("folder", "legal-private"), "viewer", regParseSubject(t, "group:legal#member")),
		tupleOf(obj("group", "legal"), "member", subj("user", "carol")),
		tupleOf(obj("project", "apollo"), "viewer", regParseSubject(t, "group:apollo-share#member")),
		tupleOf(obj("group", "apollo-share"), "member", subj("user", "dave")),
		tupleOf(obj("project", "apollo"), "parent", subj("folder", "legal-private")),
		tupleOf(obj("document", "311"), "parent", subj("folder", "legal-private")),
	)

	if regCheck(t, c, obj("document", "311"), "view", subj("user", "dave")) {
		t.Fatal("dave's project:apollo group grant must not cross into document:311")
	}
	if !regCheck(t, c, obj("document", "311"), "view", subj("user", "carol")) {
		t.Fatal("carol reaches folder:legal-private#viewer via group:legal and inherits on document:311")
	}
	if !regCheck(t, c, obj("project", "apollo"), "view", subj("user", "dave")) {
		t.Fatal("dave must keep project:apollo view through the project's own viewer group")
	}
	if !regCheck(t, c, obj("project", "apollo"), "view", subj("user", "carol")) {
		t.Fatal("carol must inherit folder:legal-private view through project parent->view evaluated on folder type")
	}
}
