package policy

import (
	"sockcustody/internal/peer"
)

// Decision is the outcome of evaluating one action for one subject.
type Decision struct {
	Allowed bool
	RuleID  string
	Matched bool
	Version uint64
}

// Evaluate decides whether subj may perform action under p. Rules are
// considered in the order the policy file lists them and the first applicable
// rule decides the outcome.
func Evaluate(p *Policy, action string, subj peer.Subject) Decision {
	if p == nil {
		return Decision{Allowed: false}
	}

	dec := Decision{Version: p.Version}
	for _, rule := range p.Rules {
		if rule.Action != action {
			continue
		}
		if !ruleApplies(rule, subj) {
			continue
		}
		dec.Matched = true
		dec.RuleID = rule.ID
		dec.Allowed = rule.Allow
		return dec
	}

	dec.Allowed = p.Default == Allow
	return dec
}

func ruleApplies(r Rule, subj peer.Subject) bool {
	if r.Uid != nil && *r.Uid != subj.Uid {
		return false
	}
	if r.Gid != nil && *r.Gid != subj.Gid {
		return false
	}
	if !MatchGroups(r.Groups, subj.Groups) {
		return false
	}
	if !MatchExe(r.Exe, subj.Exe) {
		return false
	}
	if !MatchCgroup(r.Cgroup, subj.Cgroup) {
		return false
	}
	return true
}
