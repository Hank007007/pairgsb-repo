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

// Evaluate decides whether subj may perform action under p. Rules for the
// action are ranked independently of file order: higher priority first, then
// more subject conditions (specificity), then deny before allow at equal
// priority and specificity, with the rule id as the final deterministic
// tie-break. The first applicable rule in that ranking decides.
func Evaluate(p *Policy, action string, subj peer.Subject) Decision {
	if p == nil {
		return Decision{Allowed: false}
	}

	dec := Decision{Version: p.Version}
	ranked := p.RulesFor(action)
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		if aConditions, bConditions := a.Conditions(), b.Conditions(); aConditions != bConditions {
			return aConditions > bConditions
		}
		if a.Allow != b.Allow {
			return !a.Allow
		}
		return a.ID < b.ID
	})
	for _, rule := range ranked {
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
