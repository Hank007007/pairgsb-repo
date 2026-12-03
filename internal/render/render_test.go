package render

import (
	"path/filepath"
	"strings"
	"testing"

	"filterfork-mediacmd/internal/profile"
)

func normalRequest() profile.Request {
	return profile.Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "standard",
		Format:     "mp4",
		Resolution: "1280x720",
		Watermark:  "Acme Corp",
	}
}

func TestBuildFilterIncludesScaling(t *testing.T) {
	filter := BuildFilter(normalRequest())
	if !strings.Contains(filter, "scale=1280x720") {
		t.Fatalf("BuildFilter() = %q, want it to contain scale=1280x720", filter)
	}
	if !strings.Contains(filter, "drawtext=text='Acme Corp'") {
		t.Fatalf("BuildFilter() = %q, want it to contain the watermark", filter)
	}
}

func TestBuildArgvUsesFilterFlag(t *testing.T) {
	req := normalRequest()
	argv := BuildArgv(req, "out/clip.mp4")

	joined := strings.Join(argv, " ")
	for _, want := range []string{"-y", "-i uploads/clip.mov", "-vf", "out/clip.mp4"} {
		if !strings.Contains(joined, want) {
			t.Errorf("BuildArgv() = %q, want it to contain %q", joined, want)
		}
	}
}

func TestOutputPathStaysUnderRoot(t *testing.T) {
	root := filepath.Join("var", "out")
	got, err := OutputPath(root, "uploads/clip.mov", "mp4")
	if err != nil {
		t.Fatalf("OutputPath() error = %v", err)
	}
	want := filepath.Join(root, "uploads", "clip.mp4")
	if got != want {
		t.Fatalf("OutputPath() = %q, want %q", got, want)
	}
}

func TestDedupeKeyIsStableForSameRequest(t *testing.T) {
	req := normalRequest()
	if a, b := DedupeKey(req), DedupeKey(req); a != b {
		t.Fatalf("DedupeKey() is not stable: %q vs %q", a, b)
	}
}

func TestCacheRoundTrip(t *testing.T) {
	cache := NewCache()
	if _, ok := cache.Get("missing"); ok {
		t.Fatal("cache returned an entry for a missing key")
	}
	cache.Put("k", "out/clip.mp4")
	if got, ok := cache.Get("k"); !ok || got != "out/clip.mp4" {
		t.Fatalf("cache.Get() = %q, %v; want out/clip.mp4, true", got, ok)
	}
}
