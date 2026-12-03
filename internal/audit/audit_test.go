package audit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"dollarveil/internal/filter"
)

func render(t *testing.T, src string) *filter.Value {
	t.Helper()
	v, err := filter.DecodeFilter([]byte(src))
	if err != nil {
		t.Fatalf("DecodeFilter(%q): %v", src, err)
	}
	return filter.Canonical(v)
}

func TestWriteEmitsLine(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	if err := w.Write("acme", "users", render(t, `{"status":"active"}`)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	line := buf.String()
	if !strings.HasPrefix(line, "tenant=acme collection=users filter=") {
		t.Fatalf("unexpected line: %q", line)
	}
	if strings.Count(line, "\n") != 1 || !strings.HasSuffix(line, "\n") {
		t.Fatalf("expected exactly one trailing newline: %q", line)
	}
}

func TestWriteEmitsCanonicalFilter(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	if err := w.Write("acme", "users", render(t, `{"b":2,"a":1}`)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got, want := strings.TrimSuffix(buf.String(), "\n"),
		`tenant=acme collection=users filter={"a":1,"b":2}`; got != want {
		t.Fatalf("line = %s, want %s", got, want)
	}
}

func TestWriteFilterIsValidJSON(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	if err := w.Write("acme", "users", render(t, `{"ids":{"$in":[3,1]},"tag":"x"}`)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	const prefix = "tenant=acme collection=users filter="
	line := strings.TrimSuffix(buf.String(), "\n")
	payload := strings.TrimPrefix(line, prefix)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		t.Fatalf("filter field is not valid JSON (%v): %s", err, payload)
	}
	if decoded["tag"] != "x" {
		t.Fatalf("round-trip lost tag: %#v", decoded)
	}
}

func TestNewWriterNilSink(t *testing.T) {
	if err := NewWriter(nil).Write("t", "c", nil); err == nil {
		t.Fatal("Write with nil sink succeeded")
	}
}
