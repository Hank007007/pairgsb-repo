package proxy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"proxident/internal/identity"
	"proxident/internal/policy"
)

func newEngine(t *testing.T, rules ...policy.Rule) *Engine {
	t.Helper()
	store, err := policy.NewStore(rules)
	if err != nil {
		t.Fatal(err)
	}
	return NewEngine(store)
}

func TestDecideExactPathAllow(t *testing.T) {
	engine := newEngine(t, policy.Rule{ID: "health", Method: "GET", Path: "/healthz", Effect: "allow"})
	decision, err := engine.Decide(identity.Identity{Workload: "spiffe://cluster.local/ns/demo/sa/web"}, "GET", "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Result != Allow {
		t.Fatalf("Result = %q, want allow (reason: %s)", decision.Result, decision.Reason)
	}
	if decision.RuleID != "health" {
		t.Fatalf("RuleID = %q, want health", decision.RuleID)
	}
}

func TestDecideWithoutMatchingRuleDenies(t *testing.T) {
	engine := newEngine(t, policy.Rule{ID: "health", Method: "GET", Path: "/healthz", Effect: "allow"})
	decision, err := engine.Decide(identity.Identity{Workload: "spiffe://cluster.local/ns/demo/sa/web"}, "GET", "/missing")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Result != Deny {
		t.Fatalf("Result = %q, want deny", decision.Result)
	}
}

func TestInvalidateVersionDropsStaleEntries(t *testing.T) {
	engine := newEngine(t, policy.Rule{ID: "health", Method: "GET", Path: "/healthz", Effect: "allow"})
	if _, err := engine.Decide(identity.Identity{Workload: "spiffe://cluster.local/ns/demo/sa/web"}, "GET", "/healthz"); err != nil {
		t.Fatal(err)
	}

	engine.mu.Lock()
	before := len(engine.cache)
	engine.mu.Unlock()
	if before == 0 {
		t.Fatal("expected the decision to be cached")
	}

	engine.InvalidateVersion(engine.store.Version() + 1)

	engine.mu.Lock()
	after := len(engine.cache)
	engine.mu.Unlock()
	if after != 0 {
		t.Fatalf("cache still holds %d entries after invalidation", after)
	}
}

func TestForwarderWritesIdentityHeader(t *testing.T) {
	var seen http.Header
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Clone()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer backend.Close()

	u, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	fwd := NewForwarder(u)

	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	fwd.ServeHTTP(rec, req, identity.Identity{Workload: "spiffe://cluster.local/ns/demo/sa/web"})

	if seen == nil {
		t.Fatal("backend did not receive the request")
	}
	if got := seen.Get(HeaderIdentity); got != "spiffe://cluster.local/ns/demo/sa/web" {
		t.Fatalf("%s = %q", HeaderIdentity, got)
	}
}
