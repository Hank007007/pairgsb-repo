package audit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"dollarveil/internal/filter"
)

func TestWriteEscapesControlCharsInKeysAndValues(t *testing.T) {
	src := `{"s":"line\nnext","cr":"a\rb","nul":"a\u0000b","q":"a\"b","bs":"a\\b","k\ny":1}`
	v, err := filter.DecodeFilter([]byte(src))
	if err != nil {
		t.Fatalf("DecodeFilter: %v", err)
	}
	canonical := filter.Canonical(v)

	var buf bytes.Buffer
	writer := NewWriter(&buf)
	if err := writer.Write("acme", "users", canonical); err != nil {
		t.Fatalf("Write: %v", err)
	}
	line := buf.String()

	if strings.Count(line, "\n") != 1 || !strings.HasSuffix(line, "\n") {
		t.Fatalf("audit output must be exactly one physical line: %q", line)
	}
	for _, r := range line[:len(line)-1] {
		if r < 0x20 {
			t.Fatalf("raw control character U+%04x on audit line: %q", r, line)
		}
	}

	const prefix = "tenant=acme collection=users filter="
	if !strings.HasPrefix(line, prefix) {
		t.Fatalf("unexpected line prefix: %q", line)
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(line, prefix), "\n")
	for _, want := range []string{`\u000a`, `\u000d`, `\u0000`, `\"`, `\\`} {
		if !strings.Contains(payload, want) {
			t.Errorf("escaped payload missing %q: %s", want, payload)
		}
	}

	var decoded map[string]any
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		t.Fatalf("filter field is not lossless valid JSON: %v (%s)", err, payload)
	}
	if decoded["s"] != "line\nnext" {
		t.Errorf("s round trip = %q", decoded["s"])
	}
	if decoded["cr"] != "a\rb" {
		t.Errorf("cr round trip = %q", decoded["cr"])
	}
	if decoded["nul"] != "a\x00b" {
		t.Errorf("nul round trip = %q", decoded["nul"])
	}
	if decoded["q"] != `a"b` {
		t.Errorf("q round trip = %q", decoded["q"])
	}
	if decoded["bs"] != `a\b` {
		t.Errorf("bs round trip = %q", decoded["bs"])
	}
	if decoded["k\ny"] != float64(1) {
		t.Errorf("key with newline round trip = %#v", decoded["k\ny"])
	}
}

func TestWriteRejectsNothingAndAlwaysOneLinePerCall(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	sources := []string{
		`{"s":"line\nnext"}`,
		`{"a":"tab\there","b":"cr\rreturn"}`,
		`{"x\u0000y":"z"}`,
	}
	for _, src := range sources {
		v, err := filter.DecodeFilter([]byte(src))
		if err != nil {
			// The NUL-in-key document is rejected at parse time by design.
			if strings.Contains(src, `\u0000`) {
				continue
			}
			t.Fatalf("DecodeFilter(%q): %v", src, err)
		}
		if err := writer.Write("t", "c", filter.Canonical(v)); err != nil {
			t.Fatalf("Write(%q): %v", src, err)
		}
	}
	if got := strings.Count(buf.String(), "\n"); got != 2 {
		t.Fatalf("expected 2 audit lines (NUL-key doc rejected), got %d: %q", got, buf.String())
	}
}
