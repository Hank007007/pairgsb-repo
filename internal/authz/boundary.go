package authz

import (
	"iamweave/internal/policy"
)

// Scope is a set of limiting policies: a permission boundary, a session
// policy, or an account's SCPs. A scope with no policies imposes no limit.
type Scope struct {
	Policies []*policy.Policy
}

// Empty reports whether the scope carries no policies at all.
func (s *Scope) Empty() bool {
	return s == nil || len(s.Policies) == 0
}

// intersectScopes applies every non-empty scope and reports whether the
// request survives all of them, together with the id of the statement that
// admitted it.
func intersectScopes(scopes []*Scope, action, resource string, ctx policy.Context) (bool, string) {
	matched := ""
	for _, scope := range scopes {
		if scope.Empty() {
			continue
		}
		ok, id := scopeAllows(scope, action, resource, ctx)
		if !ok {
			return false, ""
		}
		if id != "" {
			matched = id
		}
	}
	return true, matched
}

// legacyScope applies only the first scope in the list and treats any
// matching statement as admission.
func legacyScope(scopes []*Scope, action, resource string, ctx policy.Context) bool {
	if len(scopes) == 0 || scopes[0].Empty() {
		return true
	}
	for _, p := range scopes[0].Policies {
		for _, st := range p.Statements {
			if statementMatches(p, st, action, resource, ctx, false) {
				return true
			}
		}
	}
	return false
}

// scopeAllows reports whether some Allow statement in scope matches.
func scopeAllows(scope *Scope, action, resource string, ctx policy.Context) (bool, string) {
	for _, p := range scope.Policies {
		for _, st := range p.Statements {
			if st.Effect != policy.Allow {
				continue
			}
			if statementMatches(p, st, action, resource, ctx, false) {
				return true, p.StatementID(st)
			}
		}
	}
	return false, ""
}

// statementMatches reports whether st selects action and resource for the
// request. When expand is true, variables in the statement are expanded with
// ctx first.
func statementMatches(p *policy.Policy, st policy.Statement, action, resource string, ctx policy.Context, expand bool) bool {
	if expand {
		st = policy.ExpandStatement(st, ctx)
	}
	if !actionMatches(st, action) {
		return false
	}
	return resourceMatches(st, resource)
}

func actionMatches(st policy.Statement, action string) bool {
	for _, a := range st.Actions {
		if policy.MatchAction(a, action) {
			return true
		}
	}
	for _, a := range st.NotActions {
		if !policy.MatchAction(a, action) {
			return true
		}
	}
	return false
}

func resourceMatches(st policy.Statement, resource string) bool {
	if len(st.NotResources) > 0 {
		for _, r := range st.NotResources {
			if policy.MatchAction(r, resource) {
				return false
			}
		}
		return true
	}
	for _, r := range st.Resources {
		if policy.MatchResource(r, resource) {
			return true
		}
	}
	return false
}
