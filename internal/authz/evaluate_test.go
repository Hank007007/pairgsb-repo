package authz

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"iamweave/internal/audit"
	"iamweave/internal/policy"
)

const identityRead = `Version: "2012-10-17"
Id: demo-identity
Statement:
  - Sid: ReadDemo
    Effect: Allow
    Action: "s3:GetObject"
    Resource: "arn:aws:s3:::demo/*"
`

const boundaryStorage = `Version: "2012-10-17"
Id: boundary-storage
Statement:
  - Sid: OnlyStorage
    Effect: Allow
    Action: ["s3:*"]
    Resource: "*"
`

func mustLoad(t *testing.T, id, src string) *policy.Policy {
	t.Helper()
	p, err := policy.LoadPolicy(id, []byte(src))
	if err != nil {
		t.Fatalf("LoadPolicy(%s): %v", id, err)
	}
	return p
}

func TestEvaluateIdentityAllow(t *testing.T) {
	ev := &Evaluator{Policies: []*PolicySet{{
		Version:          "v1",
		IdentityPolicies: []*policy.Policy{mustLoad(t, "identity:alice", identityRead)},
	}}}
	d, err := ev.Evaluate(Request{
		Principal: "user:alice",
		Action:    "s3:GetObject",
		Resource:  "arn:aws:s3:::demo/reports/q1.csv",
		Context:   policy.Context{},
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if !d.Allowed {
		t.Fatalf("expected allow, got %+v", d)
	}
	if d.MatchedPolicyID != "identity:alice:ReadDemo" {
		t.Fatalf("matched = %q", d.MatchedPolicyID)
	}
}

func TestEvaluateIdentityMiss(t *testing.T) {
	ev := &Evaluator{Policies: []*PolicySet{{
		Version:          "v1",
		IdentityPolicies: []*policy.Policy{mustLoad(t, "identity:alice", identityRead)},
	}}}
	d, err := ev.Evaluate(Request{
		Principal: "user:alice",
		Action:    "s3:PutObject",
		Resource:  "arn:aws:s3:::demo/reports/q1.csv",
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if d.Allowed {
		t.Fatalf("expected deny, got %+v", d)
	}
}

func TestEvaluateBoundaryAllowsStorage(t *testing.T) {
	ev := &Evaluator{Policies: []*PolicySet{{
		Version:            "v1",
		IdentityPolicies:   []*policy.Policy{mustLoad(t, "identity:alice", identityRead)},
		PermissionBoundary: mustLoad(t, "boundary:storage", boundaryStorage),
	}}}
	d, err := ev.Evaluate(Request{
		Principal: "user:alice",
		Action:    "s3:GetObject",
		Resource:  "arn:aws:s3:::demo/reports/q1.csv",
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if !d.Allowed {
		t.Fatalf("expected allow, got %+v", d)
	}
}

func TestIntersectScopesEmptyScopeImposesNoLimit(t *testing.T) {
	ok, _ := intersectScopes([]*Scope{{}}, "s3:GetObject", "arn:aws:s3:::demo/x", policy.Context{})
	if !ok {
		t.Fatal("empty scope should not narrow")
	}
}

func TestIntersectScopesRequiresEveryScope(t *testing.T) {
	allowAll := mustLoad(t, "boundary:storage", boundaryStorage)
	denyEC2 := mustLoad(t, "boundary:ec2", `Statement:
  - Effect: Allow
    Action: ["ec2:*"]
    Resource: "*"
`)
	ok, _ := intersectScopes(
		[]*Scope{{Policies: []*policy.Policy{allowAll}}, {Policies: []*policy.Policy{denyEC2}}},
		"s3:GetObject", "arn:aws:s3:::demo/x", policy.Context{})
	if ok {
		t.Fatal("request must fail a scope that does not admit it")
	}
}

func TestDecisionCacheRoundTrip(t *testing.T) {
	c := NewDecisionCache()
	want := Decision{Allowed: true, MatchedPolicyID: "identity:alice:ReadDemo"}
	if _, ok := c.Get("user:alice", "s3:GetObject", "arn:aws:s3:::demo/x"); ok {
		t.Fatal("empty cache should miss")
	}
	c.Put("user:alice", "s3:GetObject", "arn:aws:s3:::demo/x", want)
	got, ok := c.Get("user:alice", "s3:GetObject", "arn:aws:s3:::demo/x")
	if !ok || got != want {
		t.Fatalf("cache get = %+v, %v", got, ok)
	}
	c.Clear()
	if c.Len() != 0 {
		t.Fatalf("cache len after clear = %d", c.Len())
	}
}

func TestAuditLineOmitsContextValues(t *testing.T) {
	var buf bytes.Buffer
	ev := &Evaluator{
		Policies: []*PolicySet{{
			Version:          "v1",
			IdentityPolicies: []*policy.Policy{mustLoad(t, "identity:alice", identityRead)},
		}},
		Audit: audit.NewWriter(&buf),
	}
	_, err := ev.Evaluate(Request{
		Principal: "user:alice",
		Action:    "s3:GetObject",
		Resource:  "arn:aws:s3:::demo/reports/q1.csv",
		Source:    "console",
		Context: policy.Context{
			"aws:PrincipalTag/team": {"platform"},
			"aws:SourceIp":          {"10.1.2.3"},
		},
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatal("expected an audit line")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("audit line is not JSON: %v", err)
	}
	if got := decoded["matched_policy_id"]; got != "identity:alice:ReadDemo" {
		t.Fatalf("matched_policy_id = %v", got)
	}
	if strings.Contains(line, "10.1.2.3") || strings.Contains(line, "platform") {
		t.Fatalf("audit line leaked context values: %s", line)
	}
}
