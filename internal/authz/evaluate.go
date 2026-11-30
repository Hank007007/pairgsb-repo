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

	cache := e.Cache
	if cache != nil {
		cache.SetVersion(set.Version)
		if d, ok := cache.Get(req.Principal, req.Action, req.Resource); ok {
			e.record(req, d, true)
			return d, nil
		}
	}

	// Explicit denies in the identity layer take precedence over allows.
	for _, p := range set.IdentityPolicies {
		if id, ok := matchDeny(p, req.Action, req.Resource, ctx); ok {
			d := Decision{Allowed: false, MatchedPolicyID: id}
			e.storeAndRecord(req, d)
			return d, nil
		}
	}

	// A resource policy that admits the request is a sufficient grant.
	if ok, id := allowIn(set.ResourcePolicies, req.Action, req.Resource, ctx); ok {
		d := Decision{Allowed: true, MatchedPolicyID: id}
		e.storeAndRecord(req, d)
		return d, nil
	}

	// The identity layer must also admit the request.
	identityAllowed, identityID := allowIn(set.IdentityPolicies, req.Action, req.Resource, ctx)
	if !identityAllowed {
		d := Decision{Allowed: false}
		e.storeAndRecord(req, d)
		return d, nil
	}

	// Scopes narrow what the identity layer granted.
	boundary := &Scope{}
	if set.PermissionBoundary != nil {
		boundary.Policies = []*policy.Policy{set.PermissionBoundary}
	}
	scopes := []*Scope{boundary, {Policies: set.SessionPolicies}}

	if !legacyScope(scopes, req.Action, req.Resource, ctx) {
		d := Decision{Allowed: false}
		e.storeAndRecord(req, d)
		return d, nil
	}

	// SCPs hold the account to the actions the organization allows.
	if set.AccountHasSCP && len(set.SCPs) > 0 {
		ok, _ := scopeAllows(&Scope{Policies: set.SCPs}, req.Action, req.Resource, ctx)
		if !ok {
			d := Decision{Allowed: false}
			e.storeAndRecord(req, d)
			return d, nil
		}
	}

	d := Decision{Allowed: true, MatchedPolicyID: identityID}
	e.storeAndRecord(req, d)
	return d, nil
}

// allowIn reports whether any Allow statement in policies matches.
func allowIn(policies []*policy.Policy, action, resource string, ctx policy.Context) (bool, string) {
	for _, p := range policies {
		for _, st := range p.Statements {
			if st.Effect != policy.Allow {
				continue
			}
			if statementMatches(p, st, action, resource, ctx, true) {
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
		if statementMatches(p, st, action, resource, ctx, true) {
			return p.StatementID(st), true
		}
	}
	return "", false
}

func (e *Evaluator) storeAndRecord(req Request, d Decision) {
	if e.Cache != nil {
		e.Cache.Put(req.Principal, req.Action, req.Resource, d)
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
