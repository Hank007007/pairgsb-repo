// Command scenarios exercises the authorization pipeline against synthetic
// procfs data and prints the resulting decisions together with the rule that
// produced them. It is a demonstration and debugging aid; it is not used by
// the daemon.
package main

import (
	"fmt"
	"time"

	"sockcustody/internal/broker"
	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

const demoPolicy = `{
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

type scenario struct {
	name  string
	setup func() (*broker.Session, *broker.Dispatcher)
	req   broker.Request
}

func main() {
	scenarios := []scenario{
		{
			name: "container uid 0 requesting a host-root action",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(500, peer.StatusFor(0, 0, []uint32{0}),
					"/usr/bin/tar", "0::/container.slice/tar")
				fx.SetFile("/proc/500/uid_map", []byte("0 100431 1\n"))
				fx.SetFile("/proc/500/gid_map", []byte("0 100431 1\n"))
				return session(fx, 500, 0, 0), dispatcher()
			},
			req: broker.Request{Action: "disk.write"},
		},
		{
			name: "member group listed beyond the first sixteen entries",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				groups := []uint32{2000, 2001, 2002, 2003, 2004, 2005, 2006, 2007}
				groups = append(groups, 2008, 2009, 2010, 2011, 2012, 2013, 2014, 2015)
				groups = append(groups, 2016, 2017, 2018, 44)
				fx.SetupProc(501, peer.StatusFor(1500, 1500, groups),
					"/usr/bin/rsync", "0::/user.slice/rsync.service")
				return session(fx, 501, 1500, 1500), dispatcher()
			},
			req: broker.Request{Action: "disk.read"},
		},
		{
			name: "process execs after the connection is accepted",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(502, peer.StatusFor(1500, 1500, []uint32{1500}),
					"/usr/bin/systemctl", "0::/user.slice/shell.service")
				sess := session(fx, 502, 1500, 1500)
				fx.SetLink("/proc/502/exe", "/usr/bin/bash")
				return sess, dispatcher()
			},
			req: broker.Request{Action: "unit.restart"},
		},
		{
			name: "groups changed after the connection is accepted",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(503, peer.StatusFor(1500, 1500, []uint32{1500, 44}),
					"/usr/bin/rsync", "0::/user.slice/rsync.service")
				sess := session(fx, 503, 1500, 1500)
				fx.SetFile("/proc/503/status", []byte(peer.StatusFor(1500, 1500, []uint32{1500})))
				return sess, dispatcher()
			},
			req: broker.Request{Action: "device.open"},
		},
		{
			name: "deny rule listed after an allow rule",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(504, peer.StatusFor(1500, 1500, []uint32{1500, 44}),
					"/usr/bin/apt", "0::/user.slice/apt.service")
				return session(fx, 504, 1500, 1500), dispatcher()
			},
			req: broker.Request{Action: "package.install"},
		},
		{
			name: "high priority deny listed after a low priority allow",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(505, peer.StatusFor(1500, 1500, []uint32{1500}),
					"/usr/bin/rsync", "0::/user.slice/rsync.service")
				return session(fx, 505, 1500, 1500), dispatcher()
			},
			req: broker.Request{Action: "disk.sync"},
		},
		{
			name: "cgroup that only shares a name prefix with an allowed cgroup",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(506, peer.StatusFor(1500, 1500, []uint32{1500}),
					"/usr/bin/systemctl", "0::/system.slice/tooling-evil")
				return session(fx, 506, 1500, 1500), dispatcher()
			},
			req: broker.Request{Action: "unit.stop"},
		},
		{
			name: "executable path climbing out of the allowed directory",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(507, peer.StatusFor(1500, 1500, []uint32{1500}),
					"/usr/bin/../../tmp/lp", "0::/user.slice/x.service")
				return session(fx, 507, 1500, 1500), dispatcher()
			},
			req: broker.Request{Action: "device.reset"},
		},
		{
			name: "wildcard pattern reaching into a subdirectory",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(508, peer.StatusFor(1500, 1500, []uint32{1500}),
					"/usr/bin/subdir/evil", "0::/user.slice/x.service")
				return session(fx, 508, 1500, 1500), dispatcher()
			},
			req: broker.Request{Action: "usb.reset"},
		},
		{
			name: "two peers with the same uid and different programs",
			setup: func() (*broker.Session, *broker.Dispatcher) {
				fx := peer.NewFixture()
				fx.SetupProc(509, peer.StatusFor(1500, 1500, []uint32{1500}),
					"/usr/bin/smartctl", "0::/user.slice/smart.service")
				fx.SetupProc(510, peer.StatusFor(1500, 1500, []uint32{1500}),
					"/bin/bash", "0::/user.slice/bash.service")
				d := dispatcher()
				d.Handle(session(fx, 509, 1500, 1500), broker.Request{Action: "disk.smart"})
				return session(fx, 510, 1500, 1500), d
			},
			req: broker.Request{Action: "disk.smart"},
		},
	}

	for _, sc := range scenarios {
		sess, disp := sc.setup()
		resp := disp.Handle(sess, sc.req)
		fmt.Printf("%-56s -> %-5s %-38s v%d\n", sc.name, verdict(resp.Allowed), resp.Reason, resp.PolicyVs)
	}

	reloadScenario()
	pidReuseScenario()
}

func reloadScenario() {
	fx := peer.NewFixture()
	fx.SetupProc(600, peer.StatusFor(1500, 1500, []uint32{1500}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")
	sess := session(fx, 600, 1500, 1500)

	d := dispatcher()
	first := d.Handle(sess, broker.Request{Action: "disk.read"})

	next, err := policy.Parse([]byte(`{"default":"deny","rules":[
		{"id":"storage-read","action":"disk.read","allow":true,"uid":1500}]}`))
	if err != nil {
		panic(err)
	}
	d.Install(next)
	second := d.Handle(sess, broker.Request{Action: "disk.read"})

	fmt.Printf("%-56s -> %-5s %-38s v%d\n", "request before policy reload",
		verdict(first.Allowed), first.Reason, first.PolicyVs)
	fmt.Printf("%-56s -> %-5s %-38s v%d\n", "same session after policy reload",
		verdict(second.Allowed), second.Reason, second.PolicyVs)
	_ = time.Second
}

func pidReuseScenario() {
	fx := peer.NewFixture()
	fx.SetupProc(700, peer.StatusFor(0, 0, []uint32{0}),
		"/sbin/init", "0::/init.scope")
	sess := session(fx, 700, 0, 0)

	d := dispatcher()
	first := d.Handle(sess, broker.Request{Action: "disk.write"})

	// The pid is recycled: it now names an unrelated workload account.
	fx.SetupProc(700, peer.StatusFor(1500, 1500, []uint32{1500}),
		"/usr/bin/tar", "0::/user.slice/tar.service")
	second := dispatcher().Handle(sess, broker.Request{Action: "disk.write"})

	fmt.Printf("%-56s -> %-5s %-38s v%d\n", "pid 700 while held by host root",
		verdict(first.Allowed), first.Reason, first.PolicyVs)
	fmt.Printf("%-56s -> %-5s %-38s v%d\n", "same connection after pid 700 was recycled",
		verdict(second.Allowed), second.Reason, second.PolicyVs)
}

func dispatcher() *broker.Dispatcher {
	p, err := policy.Parse([]byte(demoPolicy))
	if err != nil {
		panic(err)
	}
	d := broker.NewDispatcher(broker.NewAuditLog(nil, 0), time.Minute)
	d.Install(p)
	return d
}

func session(fx *peer.Fixture, pid int, uid, gid uint32) *broker.Session {
	sess, err := broker.NewSession(1, fx, int32(pid), uid, gid)
	if err != nil {
		panic(err)
	}
	return sess
}

func verdict(allowed bool) string {
	if allowed {
		return "allow"
	}
	return "deny"
}
