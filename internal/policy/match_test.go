package policy

import (
	"testing"
)

func TestMatchGlobWildcardWithinSegment(t *testing.T) {
	cases := []struct {
		pattern string
		subject string
		want    bool
	}{
		{"/usr/bin/systemctl", "/usr/bin/systemctl", true},
		{"/usr/bin/systemctl", "/usr/bin/bash", false},
		{"/usr/bin/py*", "/usr/bin/python3", true},
		{"/usr/bin/py*", "/usr/bin/python3.11", true},
	}
	for _, c := range cases {
		if got := matchGlob(c.pattern, c.subject); got != c.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", c.pattern, c.subject, got, c.want)
		}
	}
}

func TestMatchExeLiteral(t *testing.T) {
	if !MatchExe("/usr/bin/systemctl", "/usr/bin/systemctl") {
		t.Error("literal exe did not match")
	}
	if MatchExe("/usr/bin/systemctl", "/usr/bin/bash") {
		t.Error("unrelated exe matched")
	}
	if !MatchExe("", "/anything") {
		t.Error("empty pattern should not constrain")
	}
	if MatchExe("/usr/bin/curl", "") {
		t.Error("empty exe should not match a pattern")
	}
}

func TestMatchCgroupExactAndNested(t *testing.T) {
	if !MatchCgroup("/sys/fs/cgroup/app", "/sys/fs/cgroup/app") {
		t.Error("exact cgroup did not match")
	}
	if !MatchCgroup("/sys/fs/cgroup/app", "/sys/fs/cgroup/app/sub") {
		t.Error("nested cgroup did not match")
	}
	if MatchCgroup("/sys/fs/cgroup/app", "/sys/fs/cgroup/other") {
		t.Error("unrelated cgroup matched")
	}
}

func TestMatchGroupsAny(t *testing.T) {
	if !MatchGroups([]uint32{44, 45}, []uint32{1000, 45}) {
		t.Error("one shared group should match")
	}
	if MatchGroups([]uint32{44}, []uint32{1000}) {
		t.Error("no shared group should not match")
	}
	if !MatchGroups(nil, []uint32{1}) {
		t.Error("empty requirement should match")
	}
}
