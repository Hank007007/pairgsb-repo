package peer

import (
	"testing"
)

func TestSpecMapIDUsesFirstCoveringLine(t *testing.T) {
	lines := []idMapLine{
		{inside: 0, outside: 1000, count: 100},
		{inside: 100, outside: 2000, count: 10},
	}
	cases := map[uint32]uint32{
		0:   1000,
		50:  1050,
		99:  1099,
		100: 2000,
		105: 2005,
		109: 2009,
	}
	for in, want := range cases {
		got, err := mapID(lines, in)
		if err != nil {
			t.Errorf("mapID(%d) unexpected error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("mapID(%d) = %d, want %d", in, got, want)
		}
	}
	if _, err := mapID(lines, 1000); err == nil {
		t.Fatal("mapID for an unmapped id must fail, not fall back to host root")
	}
}

func TestSpecResolveTranslatesContainerIDs(t *testing.T) {
	fx := NewFixture()
	fx.SetupProc(9001, StatusFor(0, 0, []uint32{0}),
		"/usr/bin/tar", "0::/container.slice/tar")
	fx.SetFile("/proc/9001/uid_map", []byte("0 100431 1\n"))
	fx.SetFile("/proc/9001/gid_map", []byte("0 100431 1\n"))

	subj, err := Resolve(fx, 9001, 0, 0)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if subj.Uid != 100431 || subj.Gid != 100431 {
		t.Errorf("mapped ids = %d:%d, want 100431:100431", subj.Uid, subj.Gid)
	}
	if len(subj.Groups) != 1 || subj.Groups[0] != 100431 {
		t.Errorf("mapped groups = %v, want [100431]", subj.Groups)
	}
}

func TestSpecResolveRejectsIDWithoutMapping(t *testing.T) {
	fx := NewFixture()
	fx.SetupProc(9002, StatusFor(0, 0, []uint32{0}),
		"/usr/bin/tar", "0::/container.slice/tar")
	fx.SetFile("/proc/9002/uid_map", []byte("1000 2000 10\n"))
	fx.SetFile("/proc/9002/gid_map", []byte("1000 2000 10\n"))

	if _, err := Resolve(fx, 9002, 0, 0); err == nil {
		t.Fatal("Resolve accepted a reported id with no covering mapping")
	}
	if _, err := ResolveCurrent(fx, 9002); err == nil {
		t.Fatal("ResolveCurrent accepted a status id with no covering mapping")
	}
}

func TestSpecResolveKeepsAllGroupsAndMapsThem(t *testing.T) {
	groups := []uint32{2000, 2001, 2002, 2003, 2004, 2005, 2006, 2007,
		2008, 2009, 2010, 2011, 2012, 2013, 2014, 2015,
		2016, 2017, 2018, 44}
	fx := NewFixture()
	fx.SetupProc(9003, StatusFor(1500, 1500, groups),
		"/usr/bin/rsync", "0::/user.slice/rsync.service")

	subj, err := Resolve(fx, 9003, 1500, 1500)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(subj.Groups) != len(groups) {
		t.Fatalf("groups len = %d, want %d (list must not be truncated)", len(subj.Groups), len(groups))
	}
	found := false
	for _, group := range subj.Groups {
		if group == 44 {
			found = true
		}
	}
	if !found {
		t.Errorf("group 44 near the end of the list missing from %v", subj.Groups)
	}
}

func TestSpecResolveCurrentReflectsLiveProcessState(t *testing.T) {
	fx := NewFixture()
	fx.SetupProc(9004, StatusFor(0, 0, []uint32{0}),
		"/sbin/init", "0::/init.scope")

	current, err := ResolveCurrent(fx, 9004)
	if err != nil {
		t.Fatalf("ResolveCurrent before mutation: %v", err)
	}
	if current.Uid != 0 || current.Exe != "/sbin/init" {
		t.Fatalf("initial subject = %+v", current)
	}

	// pid 9004 is recycled by an unrelated workload that execs tar.
	fx.SetupProc(9004, StatusFor(1500, 1500, []uint32{1500}),
		"/usr/bin/tar", "0::/user.slice/tar.service")

	recycled, err := ResolveCurrent(fx, 9004)
	if err != nil {
		t.Fatalf("ResolveCurrent after recycle: %v", err)
	}
	if recycled.Uid != 1500 || recycled.Gid != 1500 || recycled.Exe != "/usr/bin/tar" ||
		recycled.Cgroup != "/user.slice/tar.service" {
		t.Fatalf("recycled subject = %+v, want uid/gid 1500 tar in user.slice", recycled)
	}

	// A later exec changes only the exe link.
	fx.SetLink("/proc/9004/exe", "/usr/bin/bash")
	afterExec, err := ResolveCurrent(fx, 9004)
	if err != nil {
		t.Fatalf("ResolveCurrent after exec: %v", err)
	}
	if afterExec.Exe != "/usr/bin/bash" {
		t.Errorf("Exe = %q, want /usr/bin/bash", afterExec.Exe)
	}
}
