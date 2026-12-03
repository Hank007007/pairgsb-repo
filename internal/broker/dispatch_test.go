package broker

import (
	"testing"
	"time"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

func testPolicy(t *testing.T) *policy.Policy {
	t.Helper()
	p, err := policy.Parse([]byte(`{
		"default": "deny",
		"rules": [
			{"id": "storage", "action": "disk.read", "allow": true, "groups": [44]},
			{"id": "root-write", "action": "disk.write", "allow": true, "uid": 0}
		]
	}`))
	if err != nil {
		t.Fatalf("parse policy: %v", err)
	}
	return p
}

func testSession(t *testing.T, fx *peer.Fixture, pid int, uid, gid uint32) *Session {
	t.Helper()
	sess, err := NewSession(1, fx, int32(pid), uid, gid)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	return sess
}

func TestHandleAllowsMatchingRule(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(200, peer.StatusFor(1000, 1000, []uint32{1000, 44}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	d.Install(testPolicy(t))
	sess := testSession(t, fx, 200, 1000, 1000)

	resp := d.Handle(sess, Request{Action: "disk.read"})
	if !resp.Allowed || resp.RuleID != "storage" {
		t.Fatalf("resp = %+v, want allow by storage", resp)
	}
}

func TestHandleDeniesWithoutRule(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(201, peer.StatusFor(1000, 1000, []uint32{1000}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	d.Install(testPolicy(t))
	sess := testSession(t, fx, 201, 1000, 1000)

	resp := d.Handle(sess, Request{Action: "disk.write"})
	if resp.Allowed {
		t.Fatalf("resp = %+v, want default deny", resp)
	}
}

func TestHandleMissingPolicyDenies(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(202, peer.StatusFor(0, 0, []uint32{0}), "/sbin/init", "0::/init.scope")

	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	sess := testSession(t, fx, 202, 0, 0)

	resp := d.Handle(sess, Request{Action: "disk.write"})
	if resp.Allowed {
		t.Fatalf("resp = %+v, want deny with no policy", resp)
	}
}

func TestHandleRecordsAudit(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(203, peer.StatusFor(0, 0, []uint32{0}), "/sbin/init", "0::/init.scope")

	audit := NewAuditLog(nil, 10)
	d := NewDispatcher(audit, time.Minute)
	d.Install(testPolicy(t))
	sess := testSession(t, fx, 203, 0, 0)

	d.Handle(sess, Request{Action: "disk.write"})

	events := audit.Events()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if !events[0].Allowed || events[0].Action != "disk.write" {
		t.Fatalf("event = %+v", events[0])
	}
}

func TestCacheReusesDecisionForSameRequest(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(204, peer.StatusFor(0, 0, []uint32{0}), "/sbin/init", "0::/init.scope")

	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	d.Install(testPolicy(t))
	sess := testSession(t, fx, 204, 0, 0)

	d.Handle(sess, Request{Action: "disk.write"})
	d.Handle(sess, Request{Action: "disk.write"})

	hits, misses := d.Cache().Stats()
	if hits != 1 || misses != 1 {
		t.Fatalf("hits=%d misses=%d, want 1/1", hits, misses)
	}
}

func TestCacheExpires(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	c := NewCache(30 * time.Second)
	c.now = func() time.Time { return now }
	key := CacheKey{Uid: 1, Action: "x"}
	c.Store(key, policy.Decision{Allowed: true})
	if _, ok := c.Lookup(key); !ok {
		t.Fatal("fresh entry missing")
	}
	now = now.Add(time.Minute)
	if _, ok := c.Lookup(key); ok {
		t.Fatal("expired entry still present")
	}
}

func TestPolicyInstallBumpsVersion(t *testing.T) {
	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	d.Install(testPolicy(t))
	first := d.PolicyVersion()
	d.Install(testPolicy(t))
	if d.PolicyVersion() != first+1 {
		t.Fatalf("version = %d, want %d", d.PolicyVersion(), first+1)
	}
}

func TestReloaderPollInstallsChangedFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/policy.json"
	if err := writeFile(path, `{"default":"allow","rules":[]}`); err != nil {
		t.Fatal(err)
	}

	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	r := NewReloader(d, path, time.Minute)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if d.Policy().Default != policy.Allow {
		t.Fatal("first policy not installed")
	}

	if err := writeFile(path, `{"default":"deny","rules":[]}`); err != nil {
		t.Fatal(err)
	}
	if !r.Poll() {
		t.Fatal("Poll did not notice the change")
	}
	if d.Policy().Default != policy.Deny {
		t.Fatal("second policy not installed")
	}
}

func TestAuditRetainsBoundedHistory(t *testing.T) {
	a := NewAuditLog(nil, 2)
	for i := 0; i < 5; i++ {
		a.Record(Event{Action: "x"})
	}
	if got := len(a.Events()); got != 2 {
		t.Fatalf("retained = %d, want 2", got)
	}
}
