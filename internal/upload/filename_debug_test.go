//go:build debug

package upload

import "testing"

func TestIsSafeNameRejectsSeparators(t *testing.T) {
	if IsSafeName("a/b") {
		t.Error("IsSafeName accepted a path separator")
	}
	if !IsSafeName("a.txt") {
		t.Error("IsSafeName rejected a plain name")
	}
	if IsSafeName("...") {
		t.Error("IsSafeName accepted a dot-only name")
	}
}
