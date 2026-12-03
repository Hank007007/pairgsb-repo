// Command relabel is a small demonstration of the session and policy stack.
package main

import (
	"fmt"
	"log"
	"time"

	"relabel/internal/policy"
	"relabel/internal/server"
	"relabel/internal/session"
	"relabel/internal/token"
)

const demoPolicy = `
permit(principal, action, resource) when { principal.roles.contains("role=admin") };
permit(principal, action, resource) when { principal.tenant == "acme" && action == "read" };
`

func main() {
	pol, err := policy.Parse(demoPolicy)
	if err != nil {
		log.Fatalf("parse policy: %v", err)
	}

	tokens := token.NewRegistry()
	store := session.NewStore(tokens)
	reconciler := session.NewReconciler()
	mw := server.New(store, reconciler, tokens, pol)

	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	s := store.Create("u-1001", "acme", []string{"role=agent"}, now)

	fmt.Printf("session %s user=%s tenant=%s labels=%v\n", s.ID, s.UserID, s.Tenant, s.Labels())

	show := func(label string, at time.Time) {
		r := mw.Handle(s.ID, "read", "ticket:42", at)
		fmt.Printf("%-28s allowed=%-5v reason=%-18s labels=%v\n", label, r.Allowed, r.Reason, r.Labels)
	}

	show("agent reads acme ticket", now.Add(time.Minute))

	if err := store.UpdateRole(s.ID, "admin"); err != nil {
		log.Fatalf("update role: %v", err)
	}
	show("after promotion to admin", now.Add(2*time.Minute))

	tok := mw.MintToken(s.ID, now.Add(2*time.Minute))
	if tok != nil {
		fmt.Printf("minted token %s labels=%v accepted=%v\n", tok.ID, tok.Labels, mw.AcceptToken(tok.ID, now.Add(3*time.Minute)))
	}

	if err := store.UpdateRole(s.ID, ""); err != nil {
		log.Fatalf("update role: %v", err)
	}
	show("after role removed", now.Add(4*time.Minute))
	if tok != nil {
		fmt.Printf("old token %s accepted=%v\n", tok.ID, mw.AcceptToken(tok.ID, now.Add(5*time.Minute)))
	}

	if err := store.SetTenant(s.ID, "globex"); err != nil {
		log.Fatalf("set tenant: %v", err)
	}
	show("after tenant switch", now.Add(6*time.Minute))
}
