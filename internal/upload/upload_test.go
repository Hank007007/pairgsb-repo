package upload

import (
	"testing"
)

func TestSanitizeReplacesSeparators(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"a.txt", "a.txt"},
		{"docs/a.txt", "docs_a.txt"},
		{`docs\a.txt`, "docs_a.txt"},
	}
	for _, c := range cases {
		if got := Sanitize(c.in); got != c.want {
			t.Errorf("Sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeKeepsUnicode(t *testing.T) {
	const name = "报告-2024.txt"
	if got := Sanitize(name); got != name {
		t.Errorf("Sanitize(%q) = %q", name, got)
	}
}

func TestForUsesDefaults(t *testing.T) {
	l := Limits{}
	got := l.For("acme")
	want := Resolved{MaxParts: DefaultParts, MaxPartSize: DefaultPartSize, MaxTotal: DefaultTotal}
	if got != want {
		t.Errorf("For(acme) = %+v, want %+v", got, want)
	}
}

func TestForAppliesOverride(t *testing.T) {
	l := Limits{Tenants: map[string]Override{
		"acme": {Parts: 4, PartSize: 1024, Total: 4096},
	}}
	got := l.For("acme")
	want := Resolved{MaxParts: 4, MaxPartSize: 1024, MaxTotal: 4096}
	if got != want {
		t.Errorf("For(acme) = %+v, want %+v", got, want)
	}
}

func TestForInheritsMissingFields(t *testing.T) {
	l := Limits{Tenants: map[string]Override{
		"acme": {PartSize: 1024},
	}}
	got := l.For("acme")
	if got.MaxParts != DefaultParts || got.MaxTotal != DefaultTotal {
		t.Errorf("For(acme) = %+v, want defaults for parts and total", got)
	}
	if got.MaxPartSize != 1024 {
		t.Errorf("MaxPartSize = %d, want 1024", got.MaxPartSize)
	}
}
