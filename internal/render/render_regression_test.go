package render

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"filterfork-mediacmd/internal/profile"
)

func TestOutputPathRejectsTraversalAndSiblingRoots(t *testing.T) {
	root := filepath.Join("var", "out")
	for _, sourceKey := range []string{
		"../out2/x.mp4",
		"../output/x.mp4",
		"../../etc/passwd",
		"uploads/../../x.mov",
	} {
		if _, err := OutputPath(root, sourceKey, "mp4"); err == nil {
			t.Errorf("OutputPath(%q) = nil, want ErrOutputOutsideRoot", sourceKey)
		}
	}
}

func TestOutputPathAcceptsContainedKeys(t *testing.T) {
	root := filepath.Join("var", "out")
	cases := map[string]string{
		"x.mov":            filepath.Join(root, "x.mp4"),
		"uploads/clip.mov": filepath.Join(root, "uploads", "clip.mp4"),
	}
	for sourceKey, want := range cases {
		got, err := OutputPath(root, sourceKey, "mp4")
		if err != nil {
			t.Errorf("OutputPath(%q) error = %v", sourceKey, err)
			continue
		}
		if got != want {
			t.Errorf("OutputPath(%q) = %q, want %q", sourceKey, got, want)
		}
	}
}

func TestDedupeKeyPreservesFieldBoundaries(t *testing.T) {
	first := profile.Request{
		SourceKey:  "uploads/a|b",
		Preset:     "standard",
		Format:     "c",
		Resolution: "1280x720",
	}
	second := profile.Request{
		SourceKey:  "uploads/a",
		Preset:     "standard",
		Format:     "b|c",
		Resolution: "1280x720",
	}
	if got, want := DedupeKey(first), DedupeKey(second); got == want {
		t.Fatalf("DedupeKey collided for distinct requests: %q", got)
	}
}

func TestDedupeKeyDistinguishesWatermarkText(t *testing.T) {
	first := profile.Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "standard",
		Format:     "mp4",
		Resolution: "1280x720",
		Watermark:  "Acme",
	}
	second := first
	second.Watermark = "Acme Corp"
	if DedupeKey(first) == DedupeKey(second) {
		t.Fatal("DedupeKey collided for different watermark text")
	}
}

func TestDedupeKeyIncludesLayoutVersion(t *testing.T) {
	req := profile.Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "standard",
		Format:     "mp4",
		Resolution: "1280x720",
	}
	wantSuffix := "0:" + strconv.Itoa(len(strconv.Itoa(WatermarkVersion))) + ":" + strconv.Itoa(WatermarkVersion)
	if got := DedupeKey(req); !strings.HasSuffix(got, wantSuffix) {
		t.Fatalf("DedupeKey() = %q, want suffix %q carrying the layout version", got, wantSuffix)
	}
}

func TestBuildThumbnailArgvDoesNotUseShell(t *testing.T) {
	req := normalRequest()
	argv := BuildThumbnailArgv(req, filepath.Join("out", "clip.jpg"))
	if len(argv) == 0 {
		t.Fatal("BuildThumbnailArgv() returned an empty argv")
	}
	if argv[0] == "sh" || argv[0] == "cmd" || argv[0] == "powershell" {
		t.Fatalf("BuildThumbnailArgv() routes through a shell: %v", argv)
	}
	for _, arg := range argv {
		if arg == "-c" {
			t.Fatalf("BuildThumbnailArgv() contains a shell -c flag: %v", argv)
		}
	}
	joined := strings.Join(argv, " ")
	for _, want := range []string{"-y", "-i", "uploads/clip.mov", "-vf", "-frames:v", "1"} {
		if !strings.Contains(joined, want) {
			t.Errorf("BuildThumbnailArgv() = %v, want it to contain %q", argv, want)
		}
	}
}

func TestBuildFilterSegmentCountIsStableForValidWatermark(t *testing.T) {
	for _, watermark := range []string{"", "plain text", "Acme Corp (2026)"} {
		req := normalRequest()
		req.Watermark = watermark
		filter := BuildFilter(req)
		segments := strings.Split(filter, ",")
		want := 1
		if watermark != "" {
			want = 2
		}
		if len(segments) != want {
			t.Errorf("BuildFilter() = %q, got %d segments, want %d", filter, len(segments), want)
		}
	}
}
