package envelope

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuildAADIsStable(t *testing.T) {
	got := BuildAAD("acme", "db/pw", 1)
	again := BuildAAD("acme", "db/pw", 1)
	if !bytes.Equal(got, again) {
		t.Fatalf("BuildAAD is not deterministic: %q then %q", got, again)
	}
	for _, want := range []string{"acme", "db/pw", "1"} {
		if !strings.Contains(string(got), want) {
			t.Fatalf("BuildAAD(%q) does not carry %q: %q", "acme, db/pw, 1", want, got)
		}
	}
}

func TestSplitFields(t *testing.T) {
	got := splitFields("acme apps/web 3 s3cr3t")
	want := []string{"acme", "apps/web", "3", "s3cr3t"}
	if len(got) != len(want) {
		t.Fatalf("splitFields returned %d fields, want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitFields[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
