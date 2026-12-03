package peer

import "testing"

func TestResolveSingleAccount(t *testing.T) {
	fx := NewFixture()
	fx.SetupProc(4242, StatusFor(1000, 1000, []uint32{1000, 44}),
		"/usr/bin/curl", "0::/sys/fs/cgroup/user.slice/curl.service")

	subj, err := Resolve(fx, 4242, 1000, 1000)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if subj.Pid != 4242 {
		t.Errorf("Pid = %d, want 4242", subj.Pid)
	}
	if subj.Uid != 1000 || subj.Gid != 1000 {
		t.Errorf("ids = %d:%d, want 1000:1000", subj.Uid, subj.Gid)
	}
	if len(subj.Groups) != 2 || subj.Groups[0] != 1000 || subj.Groups[1] != 44 {
		t.Errorf("Groups = %v, want [1000 44]", subj.Groups)
	}
	if subj.Exe != "/usr/bin/curl" {
		t.Errorf("Exe = %q, want /usr/bin/curl", subj.Exe)
	}
	if subj.Cgroup != "/sys/fs/cgroup/user.slice/curl.service" {
		t.Errorf("Cgroup = %q", subj.Cgroup)
	}
}

func TestResolveStripsDeletedSuffix(t *testing.T) {
	fx := NewFixture()
	fx.SetupProc(7, StatusFor(0, 0, []uint32{0}), "/usr/sbin/sshd (deleted)", "0::/system.slice/sshd.service")

	subj, err := Resolve(fx, 7, 0, 0)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if subj.Exe != "/usr/sbin/sshd" {
		t.Errorf("Exe = %q, want /usr/sbin/sshd", subj.Exe)
	}
}

func TestResolveMissingStatus(t *testing.T) {
	fx := NewFixture()
	if _, err := Resolve(fx, 99, 1000, 1000); err == nil {
		t.Fatal("Resolve succeeded with no status file")
	}
}

func TestResolveRejectsInvalidPid(t *testing.T) {
	fx := NewFixture()
	if _, err := Resolve(fx, 0, 1000, 1000); err == nil {
		t.Fatal("Resolve accepted pid 0")
	}
}

func TestParseGroups(t *testing.T) {
	body := "Name:\tx\nUid:\t5\t5\t5\t5\nGid:\t6\t6\t6\t6\nGroups:\t6 10 20\n"
	got := parseGroups([]byte(body))
	want := []uint32{6, 10, 20}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("group %d = %d, want %d", i, got[i], want[i])
		}
	}
}
