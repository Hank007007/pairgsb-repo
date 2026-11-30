package access

import (
	"regexp"
	"testing"
)

func TestMaskShape(t *testing.T) {
	got := Mask("abcdef")
	want := regexp.MustCompile(`^\d+-\d+ chars ab\*{4}$`)
	if !want.MatchString(got) {
		t.Fatalf("Mask(\"abcdef\") = %q, want a shape like %q", got, want.String())
	}
}
