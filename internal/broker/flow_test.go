package broker

import (
	"strings"
	"testing"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

func TestSessionsAreScopedToConnections(t *testing.T) {
	f := newFakeProc()
	f.add(800, peer.StatusFor(1000, 1000, []uint32{1000}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	d := NewDispatcher(NewAuditLog(nil, 10), 0)
	d.Install(mustPolicy(t, `{"default":"deny","rules":[
		{"id":"sync","action":"disk.sync","allow":true,"groups":[1500]}]}`))

	first, err := NewSession(1, f, 800, 1000, 1000)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	if resp := d.Handle(first, Request{Action: "disk.sync"}); resp.Allowed {
		t.Fatalf("resp = %+v, want deny", resp)
	}

	f.add(800, peer.StatusFor(1500, 1000, []uint32{1500}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	second, err := NewSession(2, f, 800, 1500, 1000)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	if resp := d.Handle(second, Request{Action: "disk.sync"}); !resp.Allowed {
		t.Fatalf("resp = %+v, want allow for the newly observed peer", resp)
	}
}

func TestHandleRejectsEmptyAction(t *testing.T) {
	f := newFakeProc()
	f.add(801, peer.StatusFor(1000, 1000, nil), "/usr/bin/rsync", "0::/x")

	d := NewDispatcher(NewAuditLog(nil, 10), 0)
	d.Install(mustPolicy(t, `{"default":"allow","rules":[]}`))
	sess, err := NewSession(1, f, 801, 1000, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if resp := d.Handle(sess, Request{}); resp.Allowed {
		t.Fatal("empty action was allowed")
	}
}

func TestHandleNilSession(t *testing.T) {
	d := NewDispatcher(NewAuditLog(nil, 10), 0)
	if resp := d.Handle(nil, Request{Action: "disk.read"}); resp.Allowed {
		t.Fatal("nil session was allowed")
	}
}

func TestResponseString(t *testing.T) {
	if got := (Response{Allowed: true, Reason: "ok"}).String(); !strings.Contains(got, "allow") {
		t.Errorf("String = %q", got)
	}
	if got := (Response{Allowed: false, Reason: "no"}).String(); !strings.Contains(got, "deny") {
		t.Errorf("String = %q", got)
	}
}

func TestAuthorizeConnResolvesAndEvaluates(t *testing.T) {
	f := newFakeProc()
	f.add(802, peer.StatusFor(0, 0, []uint32{0}), "/sbin/init", "0::/init.scope")

	d := NewDispatcher(NewAuditLog(nil, 10), 0)
	d.Install(mustPolicy(t, `{"default":"deny","rules":[
		{"id":"root","action":"disk.write","allow":true,"uid":0}]}`))

	resp, err := d.AuthorizeConn(f, 802, 0, 0, "disk.write")
	if err != nil {
		t.Fatalf("AuthorizeConn: %v", err)
	}
	if !resp.Allowed || resp.RuleID != "root" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestJSONSinkEncodesEvents(t *testing.T) {
	var buf strings.Builder
	sink := NewJSONSink(&buf)
	audit := NewAuditLog(sink, 4)

	f := newFakeProc()
	f.add(803, peer.StatusFor(0, 0, []uint32{0}), "/sbin/init", "0::/init.scope")
	d := NewDispatcher(audit, 0)
	d.Install(mustPolicy(t, `{"default":"deny","rules":[
		{"id":"root","action":"disk.write","allow":true,"uid":0}]}`))
	sess, err := NewSession(1, f, 803, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	d.Handle(sess, Request{Action: "disk.write"})

	if !strings.Contains(buf.String(), `"action":"disk.write"`) {
		t.Fatalf("audit output = %s", buf.String())
	}
}

func mustPolicy(t *testing.T, doc string) *policy.Policy {
	t.Helper()
	p, err := policy.Parse([]byte(doc))
	if err != nil {
		t.Fatalf("policy: %v", err)
	}
	return p
}
