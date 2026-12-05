// Package server wires sessions, labels, tokens and policies into the request
// path used by the front end.
package server

import (
	"time"

	"relabel/internal/policy"
	"relabel/internal/session"
	"relabel/internal/token"
)

// Middleware is the request gate. Every inbound request on a session passes
// through Handle.
type Middleware struct {
	store    *session.Store
	labels   *session.Reconciler
	tokens   *token.Registry
	policies *policy.Policy
}

// New returns a middleware bound to the given components.
func New(store *session.Store, labels *session.Reconciler, tokens *token.Registry, policies *policy.Policy) *Middleware {
	return &Middleware{store: store, labels: labels, tokens: tokens, policies: policies}
}

// Result is the outcome of a request.
type Result struct {
	Allowed bool
	Reason  string
	Labels  []string
	Version uint64
	Tenant  string
}

// Handle decides whether the session identified by sessionID may act on
// resource with action at the instant now.
//
// The order is: session present, session unexpired, labels reconciled, policy
// evaluated. See docs/reconcile.md section 7.
func (m *Middleware) Handle(sessionID, action, resource string, now time.Time) Result {
	s, ok := m.store.Get(sessionID)
	if !ok {
		return Result{Allowed: false, Reason: "unknown session"}
	}
	if session.Expired(s, now) {
		return Result{Allowed: false, Reason: "session expired"}
	}

	effective := m.labels.Reconcile(s)
	principal := policy.Principal{
		Roles:  effective,
		Tenant: session.Tenant(effective),
	}
	if m.policies.Eval(policy.Request{
		Principal: principal,
		Action:    action,
		Resource:  resource,
	}) != policy.Allow {
		return Result{
			Allowed: false,
			Reason:  "denied by policy",
			Labels:  effective,
			Version: s.Version,
			Tenant:  s.Tenant,
		}
	}

	if err := m.store.Touch(sessionID, now); err != nil {
		return Result{Allowed: false, Reason: "unknown session"}
	}

	return Result{
		Allowed: true,
		Reason:  "allowed",
		Labels:  effective,
		Version: s.Version,
		Tenant:  s.Tenant,
	}
}

// MintToken issues a downstream token on behalf of a session, after checking
// that the session is live. It returns nil if the session may not mint.
func (m *Middleware) MintToken(sessionID string, now time.Time) *token.Token {
	s, ok := m.store.Get(sessionID)
	if !ok || session.Expired(s, now) {
		return nil
	}
	return m.tokens.Mint(s, now)
}

// AcceptToken reports whether a downstream token is still usable at now.
func (m *Middleware) AcceptToken(tokenID string, now time.Time) bool {
	return m.tokens.Accept(tokenID, now)
}
