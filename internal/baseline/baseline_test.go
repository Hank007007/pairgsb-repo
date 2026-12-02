package baseline

import (
	"path/filepath"
	"testing"
)

func TestSuppressedMatchesRecordedFinding(t *testing.T) {
	b := &Baseline{Version: 1}
	b.Add([]Finding{{
		File:       "app/settings.py",
		DetectorID: "aws-access-key",
		RuleName:   "AWS Access Key ID",
		Value:      "AKIAIOSFODNN7EXAMPLE",
	}})

	if !b.Suppressed(Finding{
		File:       "app/settings.py",
		DetectorID: "aws-access-key",
		Value:      "AKIAIOSFODNN7EXAMPLE",
	}) {
		t.Error("recorded finding should be suppressed")
	}
	if b.Suppressed(Finding{
		File:       "app/other.py",
		DetectorID: "aws-access-key",
		Value:      "AKIAIOSFODNN7EXAMPLE",
	}) {
		t.Error("finding in a different file must not be suppressed")
	}
	if b.Suppressed(Finding{
		File:       "app/settings.py",
		DetectorID: "high-entropy",
		Value:      "AKIAIOSFODNN7EXAMPLE",
	}) {
		t.Error("finding from a different detector must not be suppressed")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "baseline.json")

	b := &Baseline{Version: 1}
	b.Add([]Finding{{
		File:       "a.py",
		DetectorID: "aws-access-key",
		RuleName:   "AWS Access Key ID",
		Value:      "AKIAIOSFODNN7EXAMPLE",
	}})
	if err := Save(path, b); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Len() != 1 {
		t.Fatalf("loaded %d entries, want 1", loaded.Len())
	}
	if !loaded.Suppressed(Finding{
		File:       "a.py",
		DetectorID: "aws-access-key",
		Value:      "AKIAIOSFODNN7EXAMPLE",
	}) {
		t.Error("round-tripped entry should suppress")
	}
}

func TestLoadMissingIsEmpty(t *testing.T) {
	b, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if b.Len() != 0 {
		t.Errorf("got %d entries, want 0", b.Len())
	}
}
