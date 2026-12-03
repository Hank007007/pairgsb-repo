package policy

import (
	"relabel/internal/session"
)

// Eval evaluates p against a session that the request path has loaded, and
// returns allow or deny.
//
// The principal is assembled from the labels carried on the session value
// handed in by the caller.
func Eval(p *Policy, s *session.Session, action, resource string) Effect {
	if s == nil {
		return Deny
	}

	labels := s.Labels()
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
