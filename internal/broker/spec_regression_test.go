package broker

import (
	"testing"
	"time"

	"sockcustody/internal/peer"
)

const specDemoPolicy = `{
  "default": "deny",
  "rules": [
    {"id": "host-root-write", "action": "disk.write", "allow": true, "priority": 100, "uid": 0},
    {"id": "storage-read", "action": "disk.read", "allow": true, "priority": 10, "groups": [44]},
    {"id": "unitctl", "action": "unit.restart", "allow": true, "priority": 10, "exe": "/usr/bin/systemctl"},
    {"id": "stop-tooling", "action": "unit.stop", "allow": true, "priority": 10, "cgroup": "/system.slice/tooling"},
    {"id": "device-tools", "action": "device.open", "allow": true, "priority": 10, "groups": [44]},
    {"id": "packaging", "action": "package.install", "allow": true, "priority": 10, "exe": "/usr/bin/*"},
    {"id": "packaging-halted", "action": "package.install", "allow": false, "priority": 10, "groups": [44]},
    {"id": "sync-broad", "action": "disk.sync", "allow": true, "priority": 1, "groups": [1500]},
    {"id": "sync-locked", "action": "disk.sync", "allow": false, "priority": 99, "uid": 1500},
    {"id": "reset-tools", "action": "device.reset", "allow": true, "priority": 10, "exe": "/usr/bin/*"},
    {"id": "usb-tools", "action": "usb.reset", "allow": true, "priority": 10, "exe": "/usr/bin/*"},
    {"id": "smartctl", "action": "disk.smart", "allow": true, "priority": 10, "exe": "/usr/bin/smartctl"}
  ]
}`

func specDispatcher(t *testing.T) *Dispatcher {
	t.Helper()
	d := NewDispatcher(NewAuditLog(nil, 0), time.Minute)
	d.Install(mustPolicy(t, specDemoPolicy))
	return d
}

func specSession(t *testing.T, fx *peer.Fixture, pid int, uid, gid uint32) *Session {
	t.Helper()
	sess, err := NewSession(1, fx, int32(pid), uid, gid)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	return sess
}

func TestSpecContainerRootDoesNotMatchHostRootRule(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(9101, peer.StatusFor(0, 0, []uint32{0}),
		"/usr/bin/tar", "0::/container.slice/tar")
	fx.SetFile("/proc/9101/uid_map", []byte("0 100431 1\n"))
	fx.SetFile("/proc/9101/gid_map", []byte("0 100431 1\n"))

	resp := specDispatcher(t).Handle(specSession(t, fx, 9101, 0, 0), Request{Action: "disk.write"})
	if resp.Allowed {
		t.Fatalf("container uid 0 mapped to host 100431 was allowed: %+v", resp)
	}
	if resp.PolicyVs != 1 || resp.RuleID != "" {
		t.Fatalf("resp = %+v, want default deny under v1", resp)
	}
}

func TestSpecLongGroupListGrantsLateGroup(t *testing.T) {
	groups := []uint32{2000, 2001, 2002, 2003, 2004, 2005, 2006, 2007,
		2008, 2009, 2010, 2011, 2012, 2013, 2014, 2015,
		2016, 2017, 2018, 44}
	fx := peer.NewFixture()
	fx.SetupProc(9102, peer.StatusFor(1500, 1500, groups),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	resp := specDispatcher(t).Handle(specSession(t, fx, 9102, 1500, 1500), Request{Action: "disk.read"})
	if !resp.Allowed || resp.RuleID != "storage-read" {
		t.Fatalf("resp = %+v, want allow by storage-read", resp)
	}
}

func TestSpecPerRequestRevalidationExecAndGroups(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(9103, peer.StatusFor(1500, 1500, []uint32{1500, 44}),
		"/usr/bin/systemctl", "0::/user.slice/shell.service")
	sess := specSession(t, fx, 9103, 1500, 1500)
	d := specDispatcher(t)

	first := d.Handle(sess, Request{Action: "unit.restart"})
	if !first.Allowed || first.RuleID != "unitctl" {
		t.Fatalf("before exec resp = %+v, want allow by unitctl", first)
	}

	fx.SetLink("/proc/9103/exe", "/usr/bin/bash")
	afterExec := d.Handle(sess, Request{Action: "unit.restart"})
	if afterExec.Allowed {
		t.Fatalf("after exec to bash resp = %+v, want deny", afterExec)
	}

	fx.SetFile("/proc/9103/status", []byte(peer.StatusFor(1500, 1500, []uint32{1500})))
	afterGroupDrop := d.Handle(sess, Request{Action: "device.open"})
	if afterGroupDrop.Allowed {
		t.Fatalf("after dropping group 44 resp = %+v, want deny", afterGroupDrop)
	}
}

func TestSpecCacheDoesNotCollideSameUIDDifferentSubject(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(9104, peer.StatusFor(1500, 1500, []uint32{1500}),
		"/usr/bin/smartctl", "0::/user.slice/smart.service")
	fx.SetupProc(9105, peer.StatusFor(1500, 1500, []uint32{1500}),
		"/bin/bash", "0::/user.slice/bash.service")
	d := specDispatcher(t)

	smart := d.Handle(specSession(t, fx, 9104, 1500, 1500), Request{Action: "disk.smart"})
	if !smart.Allowed || smart.RuleID != "smartctl" {
		t.Fatalf("smartctl peer resp = %+v", smart)
	}
	bash := d.Handle(specSession(t, fx, 9105, 1500, 1500), Request{Action: "disk.smart"})
	if bash.Allowed {
		t.Fatalf("bash peer reused smartctl decision: %+v", bash)
	}
	hits, misses := d.Cache().Stats()
	if hits != 0 || misses != 2 {
		t.Fatalf("cache stats hits=%d misses=%d, want 0/2 (full-subject keys)", hits, misses)
	}
}

func TestSpecReloadChangesDecisionForOpenSession(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(9106, peer.StatusFor(1500, 1500, []uint32{1500}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")
	sess := specSession(t, fx, 9106, 1500, 1500)
	d := specDispatcher(t)

	before := d.Handle(sess, Request{Action: "disk.read"})
	if before.Allowed || before.PolicyVs != 1 {
		t.Fatalf("before reload resp = %+v, want default deny v1", before)
	}

	next := mustPolicy(t, `{"default":"deny","rules":[
		{"id":"storage-read","action":"disk.read","allow":true,"uid":1500}]}`)
	d.Install(next)
	after := d.Handle(sess, Request{Action: "disk.read"})
	if !after.Allowed || after.RuleID != "storage-read" || after.PolicyVs != 2 {
		t.Fatalf("after reload resp = %+v, want allow storage-read v2", after)
	}

	hits, _ := d.Cache().Stats()
	if hits != 0 {
		t.Fatalf("reload must invalidate old-version entries; got %d cache hits", hits)
	}
}

func TestSpecPIDReuseReResolvesCurrentIdentity(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(9107, peer.StatusFor(0, 0, []uint32{0}),
		"/sbin/init", "0::/init.scope")
	sess := specSession(t, fx, 9107, 0, 0)
	d := specDispatcher(t)

	root := d.Handle(sess, Request{Action: "disk.write"})
	if !root.Allowed || root.RuleID != "host-root-write" {
		t.Fatalf("while pid held by host root resp = %+v, want allow host-root-write", root)
	}

	fx.SetupProc(9107, peer.StatusFor(1500, 1500, []uint32{1500}),
		"/usr/bin/tar", "0::/user.slice/tar.service")
	reused := d.Handle(sess, Request{Action: "disk.write"})
	if reused.Allowed {
		t.Fatalf("after pid reuse resp = %+v, want deny for the recycled uid", reused)
	}
}

func TestSpecFailedResolutionFailsClosedAndAudits(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(9108, peer.StatusFor(1000, 1000, []uint32{1000}),
		"/usr/bin/rsync", "0::/x")
	audit := NewAuditLog(nil, 10)
	d := NewDispatcher(audit, time.Minute)
	d.Install(mustPolicy(t, specDemoPolicy))
	sess := specSession(t, fx, 9108, 1000, 1000)

	// The process disappears: its status file is removed.
	delete(fx.Files, "/proc/9108/status")
	resp := d.Handle(sess, Request{Action: "disk.read"})
	if resp.Allowed {
		t.Fatalf("resolution failure returned allow: %+v", resp)
	}
	events := audit.Events()
	if len(events) != 1 || events[0].Allowed {
		t.Fatalf("audit events = %+v, want one denied failure event", events)
	}
}
