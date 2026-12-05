package policy

import (
	"testing"

	"sockcustody/internal/peer"
)

func specPolicy(t *testing.T, doc string) *Policy {
	t.Helper()
	p, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return p
}

func TestSpecSegmentPathMatching(t *testing.T) {
	exeCases := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"/usr/bin/*", "/usr/bin/apt", true},
		{"/usr/bin/*", "/usr/bin/subdir/evil", false},
		{"/usr/bin/*", "/usr/bin/../../tmp/lp", false},
		{"/usr/bin/py*", "/usr/bin/python3", true},
		{"/usr/bin/py*", "/usr/bin/python3.11", true},
		{"/usr/bin/python3", "/usr/bin/python3.11", false},
		{"/usr/bin/**", "/usr/bin", true},
		{"/usr/bin/**", "/usr/bin/subdir/evil", true},
		{"/usr/bin/app-?", "/usr/bin/app-x", true},
		{"/usr/bin/app-?", "/usr/bin/app-xy", false},
		{"/usr/bin/./systemctl", "/usr/bin/systemctl/", true},
		{"/usr/bin/../bin/systemctl", "/usr/bin/systemctl", true},
		{"/usr/bin/systemctl", "/usr/bin/systemctl", true},
		{"/usr/bin/systemctl", "/usr/bin/bash", false},
	}
	for _, tc := range exeCases {
		if got := MatchExe(tc.pattern, tc.path); got != tc.want {
			t.Errorf("MatchExe(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}

	cgroupCases := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"/system.slice/tooling", "/system.slice/tooling", true},
		{"/system.slice/tooling", "/system.slice/tooling.service", false},
		{"/system.slice/tooling", "/system.slice/tooling/sub", true},
		{"/system.slice/tooling", "/system.slice/tooling-evil", false},
		{"/system.slice/tooling", "/system.slice/other", false},
		{"/sys/fs/cgroup/app", "/sys/fs/cgroup/app/sub", true},
		{"/system.slice/**", "/system.slice/tooling/a/b", true},
		{"/system.slice/tooling", "", false},
	}
	for _, tc := range cgroupCases {
		if got := MatchCgroup(tc.pattern, tc.path); got != tc.want {
			t.Errorf("MatchCgroup(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}

func TestSpecRankingIsIndependentOfFileOrder(t *testing.T) {
	docA := `{"default":"deny","rules":[
		{"id":"allow-first","action":"package.install","allow":true,"priority":10,"exe":"/usr/bin/*"},
		{"id":"deny-last","action":"package.install","allow":false,"priority":10,"groups":[44]}
	]}`
	docB := `{"default":"deny","rules":[
		{"id":"deny-last","action":"package.install","allow":false,"priority":10,"groups":[44]},
		{"id":"allow-first","action":"package.install","allow":true,"priority":10,"exe":"/usr/bin/*"}
	]}`
	subj := peer.Subject{Uid: 1500, Groups: []uint32{1500, 44}, Exe: "/usr/bin/apt"}

	for name, doc := range map[string]string{"orderA": docA, "orderB": docB} {
		dec := Evaluate(specPolicy(t, doc), "package.install", subj)
		if dec.Allowed || dec.RuleID != "deny-last" {
			t.Errorf("%s: decision = %+v, want deny by deny-last", name, dec)
		}
	}
}

func TestSpecHigherPriorityDenyBeatsLowPriorityAllow(t *testing.T) {
	p := specPolicy(t, `{"default":"deny","rules":[
		{"id":"broad-allow","action":"disk.sync","allow":true,"priority":1,"groups":[1500]},
		{"id":"locked-deny","action":"disk.sync","allow":false,"priority":99,"uid":1500}
	]}`)
	dec := Evaluate(p, "disk.sync", peer.Subject{Uid: 1500, Gid: 1500, Groups: []uint32{1500}})
	if dec.Allowed || dec.RuleID != "locked-deny" {
		t.Fatalf("decision = %+v, want deny by locked-deny", dec)
	}
}

func TestSpecSpecificityOrdersEqualPriorityRules(t *testing.T) {
	p := specPolicy(t, `{"default":"deny","rules":[
		{"id":"exe-only-allow","action":"unit.restart","allow":true,"priority":10,"exe":"/usr/bin/systemctl"},
		{"id":"exe-cgroup-deny","action":"unit.restart","allow":false,"priority":10,"exe":"/usr/bin/systemctl","cgroup":"/system.slice/ops.service"}
	]}`)
	subj := peer.Subject{Exe: "/usr/bin/systemctl", Cgroup: "/system.slice/ops.service"}
	dec := Evaluate(p, "unit.restart", subj)
	if dec.Allowed || dec.RuleID != "exe-cgroup-deny" {
		t.Fatalf("decision = %+v, want deny by more specific exe-cgroup rule", dec)
	}

	subj.Cgroup = "/system.slice/other.service"
	dec = Evaluate(p, "unit.restart", subj)
	if !dec.Allowed || dec.RuleID != "exe-only-allow" {
		t.Fatalf("decision = %+v, want allow by exe-only rule", dec)
	}
}

func TestSpecDenyWinsTieAtEqualPriorityAndSpecificity(t *testing.T) {
	p := specPolicy(t, `{"default":"allow","rules":[
		{"id":"z-allow","action":"device.open","allow":true,"priority":5,"groups":[44]},
		{"id":"a-deny","action":"device.open","allow":false,"priority":5,"groups":[44]}
	]}`)
	dec := Evaluate(p, "device.open", peer.Subject{Groups: []uint32{44}})
	if dec.Allowed || dec.RuleID != "a-deny" {
		t.Fatalf("decision = %+v, want deny by a-deny (deny before allow, id tiebreak)", dec)
	}
}

func TestSpecNoApplicableRuleUsesDefault(t *testing.T) {
	p := specPolicy(t, `{"default":"deny","rules":[
		{"id":"root","action":"disk.write","allow":true,"priority":100,"uid":0}]}`)
	dec := Evaluate(p, "disk.write", peer.Subject{Uid: 100431})
	if dec.Allowed || dec.Matched || dec.RuleID != "" {
		t.Fatalf("decision = %+v, want default deny with no match", dec)
	}
}
