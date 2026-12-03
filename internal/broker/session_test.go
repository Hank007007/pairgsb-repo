package broker

import (
	"os"
	"testing"
	"time"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

func writeFile(path, data string) error {
	return os.WriteFile(path, []byte(data), 0o644)
}

func TestSessionCapturesPeer(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(300, peer.StatusFor(1000, 1000, []uint32{1000, 44}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	sess, err := NewSession(9, fx, 300, 1000, 1000)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	subj := sess.Peer()
	if subj.Pid != 300 || subj.Uid != 1000 {
		t.Fatalf("subject = %+v", subj)
	}
	if sess.ID() != 9 || sess.Pid() != 300 {
		t.Fatalf("id/pid = %d/%d", sess.ID(), sess.Pid())
	}
}

func TestNewSessionFailsWithoutProcess(t *testing.T) {
	fx := peer.NewFixture()
	if _, err := NewSession(1, fx, 399, 1000, 1000); err == nil {
		t.Fatal("NewSession accepted a pid with no proc entry")
	}
}

func TestSessionPeerIsCopy(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(301, peer.StatusFor(1000, 1000, []uint32{1000, 44}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	sess, err := NewSession(1, fx, 301, 1000, 1000)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	subj := sess.Peer()
	subj.Groups[0] = 0
	if sess.Peer().Groups[0] != 1000 {
		t.Fatal("Peer exposed the session's group slice")
	}
}

func TestSessionCloseIsIdempotent(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(303, peer.StatusFor(1000, 1000, nil), "/usr/bin/rsync", "0::/rsync")

	sess, err := NewSession(1, fx, 303, 1000, 1000)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	sess.Close()
	sess.Close()
}

func TestDispatcherCacheIsSharedAcrossSessions(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(304, peer.StatusFor(0, 0, []uint32{0}), "/sbin/init", "0::/init.scope")
	fx.SetupProc(305, peer.StatusFor(0, 0, []uint32{0}), "/sbin/init", "0::/init.scope")

	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	d.Install(testPolicy(t))

	s1, err := NewSession(1, fx, 304, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	s2, err := NewSession(2, fx, 305, 0, 0)
	if err != nil {
		t.Fatal(err)
	}

	d.Handle(s1, Request{Action: "disk.write"})
	d.Handle(s2, Request{Action: "disk.write"})

	hits, _ := d.Cache().Stats()
	if hits != 1 {
		t.Fatalf("hits = %d, want 1", hits)
	}
}

func TestInstallTwiceKeepsLatestPolicy(t *testing.T) {
	fx := peer.NewFixture()
	fx.SetupProc(306, peer.StatusFor(1000, 1000, []uint32{1000}),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	d := NewDispatcher(NewAuditLog(nil, 10), time.Minute)
	d.Install(testPolicy(t))

	allowAll, err := policy.Parse([]byte(`{"default":"allow","rules":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	d.Install(allowAll)

	sess, err := NewSession(1, fx, 306, 1000, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if resp := d.Handle(sess, Request{Action: "package.install"}); !resp.Allowed {
		t.Fatalf("resp = %+v, want allow", resp)
	}
}
