package policy

import (
	"testing"
	"time"
)

func TestParseTTLAcceptsDurationSyntaxAndBareSeconds(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want time.Duration
	}{
		{name: "hours", in: "4h", want: 4 * time.Hour},
		{name: "minutes", in: "90m", want: 90 * time.Minute},
		{name: "compound", in: "1h30m", want: 90 * time.Minute},
		{name: "seconds", in: "45s", want: 45 * time.Second},
		{name: "bare string seconds", in: "3600", want: time.Hour},
		{name: "bare int seconds", in: 3600, want: time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTTL(tt.in)
			if err != nil {
				t.Fatalf("ParseTTL(%v): %v", tt.in, err)
			}
			if got != tt.want {
				t.Fatalf("ParseTTL(%v) = %s, want %s", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseTTLRejectsMissingMalformedAndNonPositiveValues(t *testing.T) {
	tests := []struct {
		name string
		in   any
	}{
		{name: "missing", in: nil},
		{name: "empty", in: ""},
		{name: "invalid unit", in: "4hours"},
		{name: "zero duration", in: "0s"},
		{name: "negative duration", in: "-15m"},
		{name: "zero seconds", in: 0},
		{name: "negative seconds", in: -5},
		{name: "float", in: 1.5},
		{name: "bool", in: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseTTL(tt.in); err == nil {
				t.Fatalf("ParseTTL(%v) = nil error, want a validation error", tt.in)
			}
		})
	}
}

func TestLoadDirectoryRejectsInvalidMaxTTL(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "roles.yaml", `
roles:
  db-readonly:
    allowed_workloads: [db-readonly@ns]
    max_ttl: 4hours
`)
	store := NewStore()
	if err := store.LoadDirectory(dir); err == nil {
		t.Fatal("LoadDirectory = nil, want max_ttl validation error")
	}
}

func TestLoadDirectoryRejectsMissingMaxTTL(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "roles.yaml", `
roles:
  db-readonly:
    allowed_workloads: [db-readonly@ns]
`)
	store := NewStore()
	if err := store.LoadDirectory(dir); err == nil {
		t.Fatal("LoadDirectory = nil, want missing max_ttl error")
	}
}
