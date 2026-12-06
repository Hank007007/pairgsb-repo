package policy

import (
	"relabel/internal/session"
)

// Eval evaluates p against a session that the request path has loaded, and
// returns allow or deny.
//
// The principal is assembled from the session's current effective label set
// (docs/reconcile.md section 6.2): a label revoked between two requests must
// stop matching on the very next request, so the raw source lists are never
// read directly.
func Eval(p *Policy, s *session.Session, action, resource string) Effect {
	if s == nil {
		return Deny
	}

	labels := session.Reconcile(s)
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
