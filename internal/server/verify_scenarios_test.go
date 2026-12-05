package server

import (
	"testing"
	"time"

	"relabel/internal/policy"
	"relabel/internal/session"
	"relabel/internal/token"
)

const verifyDemoPolicy = `
permit(principal, action, resource) when { principal.roles.contains("role=admin") };
permit(principal, action, resource) when { principal.tenant == "acme" && action == "read" };
`

func verifyHasLabel(labels []string, want string) bool {
	for _, l := range labels {
		if l == want {
			return true
		}
	}
	return false
}

// TestVerifyReportedScenariosAcceptance walks the four reported defects
// through the public interfaces exactly as the incident recipe describes:
// Create/Revoke/UpdateRole/SetTenant on the store, Mint/Accept on tokens and
// Handle on the middleware.
func TestVerifyReportedScenariosAcceptance(t *testing.T) {
	pol, err := policy.Parse(verifyDemoPolicy)
	if err != nil {
		t.Fatalf("Parse policy: %v", err)
	}

	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	reg := token.NewRegistry()
	store := session.NewStore(reg)
	mw := New(store, session.NewReconciler(), reg, pol)

	// INC-2231: u-4711 starts as an IdP-asserted admin and keeps approving.
	u4711 := store.Create("u-4711", "acme", []string{"role=admin"}, now)
	approve := func(at time.Time) Result {
		return mw.Handle(u4711.ID, "approve", "refund:1001", at)
	}
	if r := approve(now.Add(5 * time.Minute)); !r.Allowed {
		t.Fatalf("baseline admin approval denied: %s (labels=%v)", r.Reason, r.Labels)
	}

	// A downstream token minted before the revocation carries admin.
	oldTok := mw.MintToken(u4711.ID, now.Add(6*time.Minute))
	if oldTok == nil {
		t.Fatal("MintToken returned nil")
	}
	if !verifyHasLabel(oldTok.Labels, "role=admin") {
		t.Fatalf("pre-revocation token snapshot %v missing role=admin", oldTok.Labels)
	}
	if !mw.AcceptToken(oldTok.ID, now.Add(7*time.Minute)) {
		t.Fatal("fresh token rejected before any change")
	}

	// Ops revokes role=admin in the console.
	if err := store.Revoke(u4711.ID, "role=admin"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	// The very next approval request must be denied on freshly reconciled
	// labels, and the revoked label must not be in the reported set.
	r := approve(now.Add(8 * time.Minute))
	if r.Allowed {
		t.Fatal("INC-2231: admin still approved after role revocation")
	}
	if r.Reason != "denied by policy" {
		t.Fatalf("revoked request reason = %q, want denied by policy", r.Reason)
	}
	if verifyHasLabel(r.Labels, "role=admin") {
		t.Fatalf("revoked role still present in effective labels: %v", r.Labels)
	}

	// The pre-revocation downstream token must die immediately, not at TTL.
	if mw.AcceptToken(oldTok.ID, now.Add(9*time.Minute)) {
		t.Fatal("INC-2231: pre-revocation token still accepted after revocation")
	}

	// Section 3 / INC-2318: switching acme -> globex replaces the tenant.
	if err := store.SetTenant(u4711.ID, "globex"); err != nil {
		t.Fatalf("SetTenant: %v", err)
	}
	rt := mw.Handle(u4711.ID, "read", "ticket:9", now.Add(10*time.Minute))
	if verifyHasLabel(rt.Labels, "tenant:acme") || !verifyHasLabel(rt.Labels, "tenant:globex") {
		t.Fatalf("tenant switch labels = %v, want tenant:globex only", rt.Labels)
	}
	if rt.Tenant != "globex" {
		t.Fatalf("result tenant = %q, want globex", rt.Tenant)
	}
	if rt.Allowed {
		t.Fatal("acme-scoped read policy matched a globex session")
	}

	// UpdateRole freeze: every successive role change must be visible to the
	// next request without restarting the process.
	u55 := store.Create("u-55", "globex", []string{"role=agent"}, now)
	roleApprove := func(at time.Time) bool {
		return mw.Handle(u55.ID, "approve", "refund:2002", at).Allowed
	}
	if err := store.UpdateRole(u55.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole admin: %v", err)
	}
	if !roleApprove(now.Add(11 * time.Minute)) {
		t.Fatal("UpdateRole(admin) not observed by the next request")
	}
	if err := store.UpdateRole(u55.ID, "agent"); err != nil {
		t.Fatalf("UpdateRole agent: %v", err)
	}
	if roleApprove(now.Add(12 * time.Minute)) {
		t.Fatal("UpdateRole(agent) still presented the previous admin role")
	}
	if err := store.UpdateRole(u55.ID, "admin"); err != nil {
		t.Fatalf("UpdateRole admin again: %v", err)
	}
	if !roleApprove(now.Add(13 * time.Minute)) {
		t.Fatal("re-promotion via UpdateRole(admin) not observed")
	}
}

// TestVerifyContinuousActivityExpiresAtAbsoluteDeadline reproduces the
// support agent who logged in at 09:00 and kept clicking until after 21:00.
// Activity refreshes the idle clock but never the twelve-hour absolute clock;
// the request exactly at the deadline is rejected and does not touch the
// session.
func TestVerifyContinuousActivityExpiresAtAbsoluteDeadline(t *testing.T) {
	pol, err := policy.Parse(`permit(principal, action, resource) when { true };`)
	if err != nil {
		t.Fatalf("Parse policy: %v", err)
	}

	start := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	reg := token.NewRegistry()
	store := session.NewStore(reg)
	mw := New(store, session.NewReconciler(), reg, pol)

	s := store.Create("u-support", "acme", []string{"role=agent"}, start)

	const step = 5 * time.Minute
	const stepsToAbsolute = int(12 * time.Hour / step) // 144 steps land exactly on 21:00

	var lastAdmitted time.Time
	for k := 1; k <= stepsToAbsolute+1; k++ {
		at := start.Add(time.Duration(k) * step)
		res := mw.Handle(s.ID, "read", "ticket:queue", at)
		switch {
		case k < stepsToAbsolute:
			if !res.Allowed {
				t.Fatalf("active request at %s (step %d) rejected: %s labels=%v",
					at.Format("15:04"), k, res.Reason, res.Labels)
			}
			lastAdmitted = at
		case k == stepsToAbsolute:
			if res.Allowed {
				t.Fatalf("request exactly at the 12h deadline %s was admitted", at.Format("15:04"))
			}
			if res.Reason != "session expired" {
				t.Fatalf("deadline request reason = %q, want session expired", res.Reason)
			}
		default:
			if res.Allowed {
				t.Fatalf("request at %s past the absolute deadline was admitted", at.Format("15:04"))
			}
		}
	}

	got, ok := store.Get(s.ID)
	if !ok {
		t.Fatal("session missing after the run")
	}
	wantLast := start.Add(time.Duration(stepsToAbsolute-1) * step)
	if !lastAdmitted.Equal(wantLast) {
		t.Fatalf("test harness: last admitted = %s, want %s", lastAdmitted.Format("15:04"), wantLast.Format("15:04"))
	}
	if !got.LastSeenAt.Equal(lastAdmitted) {
		t.Fatalf("LastSeenAt = %s, want last admitted activity %s (expired request must not touch)",
			got.LastSeenAt.Format("15:04"), lastAdmitted.Format("15:04"))
	}
	if !got.CreatedAt.Equal(start) {
		t.Fatalf("CreatedAt changed to %s", got.CreatedAt)
	}

	// The idle clock is independent: a session active recently but silent for
	// 31 minutes is expired even well inside the absolute window.
	idleSession := store.Create("u-idle", "acme", []string{"role=agent"}, start)
	if r := mw.Handle(idleSession.ID, "read", "ticket:queue", start.Add(31*time.Minute)); r.Allowed {
		t.Fatal("session idle for 31 minutes was admitted")
	}
}
