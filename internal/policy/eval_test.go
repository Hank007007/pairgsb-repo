package policy

import (
	"testing"

	"sockcustody/internal/peer"
)

func mustParse(t *testing.T, doc string) *Policy {
	t.Helper()
	p, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return p
}

func TestEvaluateSingleAllowRuleUsesDefault(t *testing.T) {
	p := mustParse(t, `{"default":"deny","rules":[
		{"id":"admins","action":"disk.read","allow":true,"groups":[44]}]}`)

	subj := peer.Subject{Uid: 1000, Gid: 1000, Groups: []uint32{1000, 44}}
	if got := Evaluate(p, "disk.read", subj); !got.Allowed || got.RuleID != "admins" {
		t.Fatalf("decision = %+v, want allow by admins", got)
	}
}

func TestEvaluateFallsThroughToDefault(t *testing.T) {
	p := mustParse(t, `{"default":"deny","rules":[
		{"id":"admins","action":"disk.read","allow":true,"groups":[44]}]}`)

	subj := peer.Subject{Uid: 1000, Gid: 1000, Groups: []uint32{1000}}
	if got := Evaluate(p, "disk.read", subj); got.Allowed || got.Matched {
		t.Fatalf("decision = %+v, want default deny", got)
	}
}

func TestEvaluateDefaultAllow(t *testing.T) {
	p := mustParse(t, `{"default":"allow","rules":[]}`)
	if got := Evaluate(p, "unit.restart", peer.Subject{Uid: 1000}); !got.Allowed {
		t.Fatalf("decision = %+v, want default allow", got)
	}
}

func TestEvaluateUnknownActionUsesDefault(t *testing.T) {
	p := mustParse(t, `{"default":"deny","rules":[
		{"id":"x","action":"disk.read","allow":true}]}`)
	if got := Evaluate(p, "disk.write", peer.Subject{Uid: 0}); got.Allowed {
		t.Fatalf("decision = %+v, want default deny", got)
	}
}

func TestEvaluateExeCondition(t *testing.T) {
	p := mustParse(t, `{"default":"deny","rules":[
		{"id":"unitctl","action":"unit.restart","allow":true,"exe":"/usr/bin/systemctl"}]}`)

	subj := peer.Subject{Exe: "/usr/bin/systemctl"}
	if got := Evaluate(p, "unit.restart", subj); !got.Allowed || got.RuleID != "unitctl" {
		t.Fatalf("decision = %+v, want allow by unitctl", got)
	}

	subj.Exe = "/usr/bin/bash"
	if got := Evaluate(p, "unit.restart", subj); got.Allowed {
		t.Fatalf("decision = %+v, want default deny", got)
	}
}

func TestEvaluateGidCondition(t *testing.T) {
	p := mustParse(t, `{"default":"deny","rules":[
		{"id":"disk","action":"disk.read","allow":true,"gid":6}]}`)

	if got := Evaluate(p, "disk.read", peer.Subject{Gid: 6}); !got.Allowed {
		t.Fatalf("decision = %+v, want allow", got)
	}
	if got := Evaluate(p, "disk.read", peer.Subject{Gid: 7}); got.Allowed {
		t.Fatalf("decision = %+v, want deny", got)
	}
}

func TestEvaluateUidCondition(t *testing.T) {
	p := mustParse(t, `{"default":"deny","rules":[
		{"id":"root","action":"disk.write","allow":true,"uid":0}]}`)

	if got := Evaluate(p, "disk.write", peer.Subject{Uid: 0}); !got.Allowed {
		t.Fatalf("decision = %+v, want allow", got)
	}
	if got := Evaluate(p, "disk.write", peer.Subject{Uid: 1000}); got.Allowed {
		t.Fatalf("decision = %+v, want deny", got)
	}
}

func TestEvaluateNilPolicyDenies(t *testing.T) {
	if got := Evaluate(nil, "disk.read", peer.Subject{Uid: 0}); got.Allowed {
		t.Fatal("nil policy allowed a request")
	}
}
