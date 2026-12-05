package policy

import (
	"relabel/internal/session"
)

// Eval evaluates p against a session that the request path has loaded, and
// returns allow or deny.
//
// The principal is assembled from the session's current effective label set,
// reconciled from its sources at the moment of evaluation. Raw source lists
// and any cached principal are never used (docs/reconcile.md section 6.2).
func Eval(p *Policy, s *session.Session, action, resource string) Effect {
	if s == nil {
		return Deny
	}

	labels := session.EffectiveLabels(s)
	principal := Principal{
		Roles:  labels,
		Tenant: session.Tenant(labels),
	}

	return p.Eval(Request{
		Principal: principal,
		Action:    action,
		Resource:  resource,
	})
}
