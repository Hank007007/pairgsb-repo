package policy

import (
	"strings"
	"testing"
)

const samplePolicy = `{
  "default": "deny",
  "rules": [
    {"id": "admins", "action": "disk.write", "allow": true, "priority": 10, "groups": [44]},
    {"id": "curl-unit", "action": "unit.restart", "allow": true, "exe": "/usr/bin/systemctl"},
    {"id": "block-bad", "action": "device.open", "allow": false, "priority": 5, "uid": 1234}
  ]
}`

func TestParsePolicy(t *testing.T) {
	p, err := Parse([]byte(samplePolicy))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if p.Default != Deny {
		t.Errorf("Default = %q, want deny", p.Default)
	}
	if len(p.Rules) != 3 {
		t.Fatalf("rules = %d, want 3", len(p.Rules))
	}
	if p.Rules[1].ID != "curl-unit" || p.Rules[1].Exe != "/usr/bin/systemctl" {
		t.Errorf("rule 1 = %+v", p.Rules[1])
	}
	if got := p.RulesFor("unit.restart"); len(got) != 1 || got[0].ID != "curl-unit" {
		t.Errorf("RulesFor(unit.restart) = %+v", got)
	}
	if acts := p.Actions(); len(acts) != 3 {
		t.Errorf("Actions = %v", acts)
	}
}

func TestParseDefaultAllow(t *testing.T) {
	p, err := Parse([]byte(`{"default":"allow","rules":[]}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if p.Default != Allow {
		t.Errorf("Default = %q, want allow", p.Default)
	}
}

func TestParseRejectsBadDefault(t *testing.T) {
	if _, err := Parse([]byte(`{"default":"maybe","rules":[]}`)); err == nil {
		t.Fatal("accepted unknown default")
	}
}

func TestParseRejectsRuleWithoutAction(t *testing.T) {
	_, err := Parse([]byte(`{"default":"deny","rules":[{"allow":true}]}`))
	if err == nil || !strings.Contains(err.Error(), "action") {
		t.Fatalf("err = %v, want missing action", err)
	}
}

func TestParseRejectsDuplicateID(t *testing.T) {
	_, err := Parse([]byte(`{"default":"deny","rules":[
		{"id":"a","action":"x","allow":true},
		{"id":"a","action":"y","allow":true}]}`))
	if err == nil {
		t.Fatal("accepted duplicate rule id")
	}
}

func TestParseRejectsRelativePaths(t *testing.T) {
	_, err := Parse([]byte(`{"default":"deny","rules":[
		{"id":"a","action":"x","allow":true,"exe":"usr/bin/ls"}]}`))
	if err == nil {
		t.Fatal("accepted relative exe")
	}
}

func TestParseAssignsDefaultIDs(t *testing.T) {
	p, err := Parse([]byte(`{"default":"deny","rules":[{"action":"x","allow":true}]}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if p.Rules[0].ID != "rule-0" {
		t.Errorf("ID = %q, want rule-0", p.Rules[0].ID)
	}
}

func TestRuleConditions(t *testing.T) {
	uid := uint32(1)
	r := Rule{Uid: &uid, Groups: []uint32{1}, Exe: "/bin/sh"}
	if got := r.Conditions(); got != 3 {
		t.Errorf("Conditions = %d, want 3", got)
	}
	if (Rule{}).Conditions() != 0 {
		t.Error("empty rule should declare no conditions")
	}
}
