package policy

import (
	"os"
	"path/filepath"
	"testing"
)

const identityRead = `Version: "2012-10-17"
Id: demo-identity
Statement:
  - Sid: ReadDemo
    Effect: Allow
    Action: "s3:GetObject"
    Resource: "arn:aws:s3:::demo/*"
`

func TestLoadPolicySingleStatement(t *testing.T) {
	p, err := LoadPolicy("identity:alice", []byte(identityRead))
	if err != nil {
		t.Fatalf("LoadPolicy: %v", err)
	}
	if p.ID != "identity:alice" {
		t.Fatalf("policy id = %q", p.ID)
	}
	if p.Version != "2012-10-17" {
		t.Fatalf("version = %q", p.Version)
	}
	if len(p.Statements) != 1 {
		t.Fatalf("statements = %d, want 1", len(p.Statements))
	}
	st := p.Statements[0]
	if st.Effect != Allow {
		t.Fatalf("effect = %q", st.Effect)
	}
	if len(st.Actions) != 1 || st.Actions[0] != "s3:GetObject" {
		t.Fatalf("actions = %v", st.Actions)
	}
	if len(st.Resources) != 1 || st.Resources[0] != "arn:aws:s3:::demo/*" {
		t.Fatalf("resources = %v", st.Resources)
	}
	if got := p.StatementID(st); got != "identity:alice:ReadDemo" {
		t.Fatalf("statement id = %q", got)
	}
}

func TestLoadPolicyFromTestdata(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "policies", "identity-read.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	p, err := LoadPolicy("identity-read", data)
	if err != nil {
		t.Fatalf("LoadPolicy: %v", err)
	}
	if len(p.Statements) != 1 || p.Statements[0].ID != "ReadDemo" {
		t.Fatalf("unexpected statements: %+v", p.Statements)
	}
}

func TestLoadPolicyConditionAndListAction(t *testing.T) {
	src := `Statement:
  - Effect: Allow
    Action: ["s3:GetObject", "s3:ListBucket"]
    Resource: "arn:aws:s3:::demo/*"
    Condition:
      StringEquals:
        aws:PrincipalTag/team: platform
`
	p, err := LoadPolicy("bucket", []byte(src))
	if err != nil {
		t.Fatalf("LoadPolicy: %v", err)
	}
	st := p.Statements[0]
	if len(st.Actions) != 2 {
		t.Fatalf("actions = %v", st.Actions)
	}
	vals := st.Condition["StringEquals"]["aws:PrincipalTag/team"]
	if len(vals) != 1 || vals[0] != "platform" {
		t.Fatalf("condition = %v", st.Condition)
	}
	if got := p.StatementID(st); got != "bucket:#0" {
		t.Fatalf("statement id = %q", got)
	}
}

func TestMatchActionExactAndPrefix(t *testing.T) {
	cases := []struct {
		pattern, action string
		want            bool
	}{
		{"s3:GetObject", "s3:GetObject", true},
		{"s3:GetObject", "s3:PutObject", false},
		{"*", "s3:GetObject", true},
	}
	for _, c := range cases {
		if got := MatchAction(c.pattern, c.action); got != c.want {
			t.Errorf("MatchAction(%q, %q) = %v, want %v", c.pattern, c.action, got, c.want)
		}
	}
}

func TestMatchResourceWildcard(t *testing.T) {
	if !MatchResource("arn:aws:s3:::demo/*", "arn:aws:s3:::demo/reports/q1.csv") {
		t.Fatal("expected demo/* to match")
	}
	if MatchResource("arn:aws:s3:::demo/*", "arn:aws:s3:::other/reports/q1.csv") {
		t.Fatal("expected other bucket not to match")
	}
	if !MatchResource("*", "arn:aws:s3:::anything") {
		t.Fatal("expected * to match")
	}
}

func TestExpandVarsSubstitutesKnownKey(t *testing.T) {
	ctx := Context{"aws:PrincipalTag/team": {"platform"}}
	got := ExpandVars("${aws:PrincipalTag/team}/report", ctx)
	if got != "platform/report" {
		t.Fatalf("ExpandVars = %q", got)
	}
}

func TestExpandVarsLeavesUnknownPlaceholder(t *testing.T) {
	got := ExpandVars("${aws:PrincipalTag/missing}", Context{})
	if got != "${aws:PrincipalTag/missing}" {
		t.Fatalf("ExpandVars = %q", got)
	}
}

func TestEvalConditionEmptyIsTrue(t *testing.T) {
	if !EvalCondition(nil, Context{}) {
		t.Fatal("empty condition should be satisfied")
	}
}

func TestEvalConditionStringEquals(t *testing.T) {
	ctx := Context{"aws:PrincipalTag/team": {"platform"}}
	cond := ConditionBlock{"StringEquals": {"aws:PrincipalTag/team": {"platform"}}}
	if !EvalCondition(cond, ctx) {
		t.Fatal("expected condition to hold")
	}
	ctx["aws:PrincipalTag/team"] = []string{"other"}
	if EvalCondition(cond, ctx) {
		t.Fatal("expected condition not to hold")
	}
}
