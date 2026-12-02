package report

import (
	"strings"
	"testing"

	"secretgrate/internal/detector"
)

func TestNormalizeSpanAfterMask(t *testing.T) {
	// A mask that keeps the first four bytes and shortens a ten-byte span.
	entries := []Redacted{{
		Start:  10,
		End:    20,
		Masked: "ABCD****",
	}}
	// The span shrank by two bytes, so a later offset shifts left by two.
	if got := normalizeSpan(entries, 30); got != 28 {
		t.Errorf("normalizeSpan(30) = %d, want 28", got)
	}
	if got := normalizeSpan(entries, 5); got != 5 {
		t.Errorf("normalizeSpan(5) = %d, want 5", got)
	}
}

func TestNormalizeLineColSameLine(t *testing.T) {
	text := "key = AKIAIOSFODNN7EXAMPLE\n"
	f := Finding{Line: 1, Column: 7}
	out, entries := Redact(text, []detector.Secret{{
		Start: 6,
		End:   26,
		Match: "AKIAIOSFODNN7EXAMPLE",
	}})
	line, col := NormalizeLineCol(f, entries, out)
	if line != 1 {
		t.Errorf("line = %d, want 1", line)
	}
	if col < 1 || col > len(out) {
		t.Errorf("column %d outside display of length %d", col, len(out))
	}
}

func TestRedactPreservesNonSecretText(t *testing.T) {
	text := "prefix aaaaaaaaaaAKIAIOSFODNN7EXAMPLE suffix"
	secrets := []detector.Secret{{
		Start: 7,
		End:   17,
		Match: strings.Repeat("a", 10),
	}}
	out, _ := Redact(text, secrets)
	if !strings.HasPrefix(out, "prefix ") {
		t.Errorf("prefix text changed: %q", out)
	}
	if !strings.HasSuffix(out, " suffix") {
		t.Errorf("suffix text changed: %q", out)
	}
	if strings.Contains(out, "aaaaaaaaaa") {
		t.Errorf("masked span leaked: %q", out)
	}
}
