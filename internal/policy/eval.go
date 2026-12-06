package policy

import (
	"sort"

	"sockcustody/internal/peer"
)

// Decision is the outcome of evaluating one action for one subject.
type Decision struct {
	Allowed bool
	RuleID  string
	Matched bool
	Version uint64
}

// Evaluate decides whether subj may perform action under p. Applicable rules
// are ranked by priority, then specificity, then deny-before-allow, and the
// top-ranked rule decides the outcome; file order has no effect.
func Evaluate(p *Policy, action string, subj peer.Subject) Decision {
	if p == nil {
		return Decision{Allowed: false}
	}

	dec := Decision{Version: p.Version}
	var applicable []Rule
	for _, rule := range p.Rules {
		if rule.Action != action {
			continue
		}
		if !ruleApplies(rule, subj) {
			continue
		}
		applicable = append(applicable, rule)
	}
	if len(applicable) == 0 {
		dec.Allowed = p.Default == Allow
		return dec
	}

	sort.SliceStable(applicable, func(i, j int) bool {
		a, b := applicable[i], applicable[j]
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		if ca, cb := a.Conditions(), b.Conditions(); ca != cb {
			return ca > cb
		}
		if a.Allow != b.Allow {
			return !a.Allow
		}
		return a.ID < b.ID
	})

	dec.Matched = true
	dec.RuleID = applicable[0].ID
	dec.Allowed = applicable[0].Allow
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
