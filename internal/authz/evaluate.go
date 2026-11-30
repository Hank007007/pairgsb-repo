package authz

import (
	"errors"

	"iamweave/internal/audit"
	"iamweave/internal/policy"
)

// Request is one authorization question.
type Request struct {
	Principal string
	Action    string
	Resource  string
	Context   policy.Context

	// Account is the account the principal belongs to.
	Account string
	// Source labels the caller in the audit trail, e.g. "console".
	Source string
}

// PolicySet is every policy layer that participates in one evaluation.
type PolicySet struct {
	Version            string
	IdentityPolicies   []*policy.Policy
	ResourcePolicies   []*policy.Policy
	PermissionBoundary *policy.Policy
	SessionPolicies    []*policy.Policy
	SCPs               []*policy.Policy
	// AccountHasSCP reports whether the account is governed by an
	// organization. When false the evaluation applies the account's
	// hardening baseline.
	AccountHasSCP bool
}

// Evaluator is the entry point used by the console.
type Evaluator struct {
	Policies []*PolicySet
	Cache    *DecisionCache
	Audit    *audit.Writer
}

// Evaluate answers req against the policy layers in eval.Policies.
func (e *Evaluator) Evaluate(req Request) (Decision, error) {
	if len(e.Policies) == 0 {
		return Decision{}, errors.New("authz: no policy set configured")
	}
	set := e.Policies[0]

	ctx := req.Context
	if ctx == nil {
		ctx = policy.Context{}
	}

	version := set.Version
	if e.Cache != nil {
		e.Cache.SetVersion(version)
		if d, ok := e.Cache.get(version, req.Principal, req.Action, req.Resource, ctx); ok {
			e.record(req, d, true)
			return d, nil
		}
	}

	// Explicit denies in any layer take precedence over every Allow.
	for _, p := range allPolicies(set) {
		if id, ok := matchDeny(p, req.Action, req.Resource, ctx); ok {
			d := Decision{Allowed: false, MatchedPolicyID: id}
			e.storeAndRecord(req, d, version, ctx)
			return d, nil
		}
	}

	// SCPs are a ceiling. An account with no SCP has no permissions at all.
	if !scpAllows(set, req, ctx) {
		d := Decision{Allowed: false}
		e.storeAndRecord(req, d, version, ctx)
		return d, nil
	}

	// Permission boundaries and session policies narrow the grant.
	boundary := &Scope{}
	if set.PermissionBoundary != nil {
		boundary.Policies = []*policy.Policy{set.PermissionBoundary}
	}
	scopes := []*Scope{boundary, {Policies: set.SessionPolicies}}
	if ok, _ := intersectScopes(scopes, req.Action, req.Resource, ctx); !ok {
		d := Decision{Allowed: false}
		e.storeAndRecord(req, d, version, ctx)
		return d, nil
	}

	// Identity and resource policies are an OR for granting access.
	identityAllowed, identityID := allowIn(set.IdentityPolicies, req.Action, req.Resource, ctx)
	resourceAllowed, resourceID := allowIn(set.ResourcePolicies, req.Action, req.Resource, ctx)
	if !identityAllowed && !resourceAllowed {
		d := Decision{Allowed: false}
		e.storeAndRecord(req, d, version, ctx)
		return d, nil
	}

	matchedID := identityID
	if !identityAllowed {
		matchedID = resourceID
	}
	d := Decision{Allowed: true, MatchedPolicyID: matchedID}
	e.storeAndRecord(req, d, version, ctx)
	return d, nil
}

// allPolicies returns every policy layer in a stable order.
func allPolicies(set *PolicySet) []*policy.Policy {
	layers := make([]*policy.Policy, 0, len(set.IdentityPolicies)+len(set.ResourcePolicies)+len(set.SCPs)+len(set.SessionPolicies)+1)
	layers = append(layers, set.IdentityPolicies...)
	if set.PermissionBoundary != nil {
		layers = append(layers, set.PermissionBoundary)
	}
	layers = append(layers, set.ResourcePolicies...)
	layers = append(layers, set.SCPs...)
	layers = append(layers, set.SessionPolicies...)
	return layers
}

// scpAllows reports whether the SCP ceiling admits the request. Accounts not
// yet in an organization are denied; when no account is supplied the unit
// evaluation keeps the SCP layer unset rather than treating it as empty.
func scpAllows(set *PolicySet, req Request, ctx policy.Context) bool {
	if !set.AccountHasSCP {
		return req.Account == "" && len(set.SCPs) == 0
	}
	if len(set.SCPs) == 0 {
		return false
	}
	ok, _ := scopeAllows(&Scope{Policies: set.SCPs}, req.Action, req.Resource, ctx)
	return ok
}

// allowIn reports whether any Allow statement in policies matches.
func allowIn(policies []*policy.Policy, action, resource string, ctx policy.Context) (bool, string) {
	for _, p := range policies {
		for _, st := range p.Statements {
			if st.Effect != policy.Allow {
				continue
			}
			if statementMatches(p, st, action, resource, ctx) {
				return true, p.StatementID(st)
			}
		}
	}
	return false, ""
}

// matchDeny reports whether p holds a Deny statement that matches.
func matchDeny(p *policy.Policy, action, resource string, ctx policy.Context) (string, bool) {
	for _, st := range p.Statements {
		if st.Effect != policy.Deny {
			continue
		}
		if statementMatches(p, st, action, resource, ctx) {
			return p.StatementID(st), true
		}
	}
	return "", false
}

func (e *Evaluator) storeAndRecord(req Request, d Decision, version string, ctx policy.Context) {
	if e.Cache != nil {
		e.Cache.put(version, req.Principal, req.Action, req.Resource, ctx, d)
	}
	e.record(req, d, false)
}

func (e *Evaluator) record(req Request, d Decision, cached bool) {
	if e.Audit == nil {
		return
	}
	source := req.Source
	if source == "" {
		source = "console"
	}
	e.Audit.Write(audit.Entry{
		Principal:       req.Principal,
		Action:          req.Action,
		Resource:        req.Resource,
		Allowed:         d.Allowed,
		MatchedPolicyID: d.MatchedPolicyID,
		Cached:          cached,
		Source:          source,
		ContextKeys:     contextKeys(req.Context),
	})
}

func contextKeys(ctx policy.Context) []string {
	if len(ctx) == 0 {
		return nil
	}
	keys := make([]string, 0, len(ctx))
	for k := range ctx {
		keys = append(keys, k)
	}
	return keys
}
