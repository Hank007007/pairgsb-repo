package scan

import (
	"strings"
	"testing"

	"secretgrate/internal/detector"
)

func TestEngineScansFileWithAWSKey(t *testing.T) {
	dir := t.TempDir()
	const key = "AKIAIOSFODNN7EXAMPLE"
	writeFile(t, dir, "settings.py", []byte("aws_access_key_id = "+key+"\n"))

	engine := NewEngine(EngineOptions{
		Walk:    DefaultOptions(dir),
		Entropy: detector.DefaultEntropyConfig(),
		Allow:   detector.NewAllowlist(nil),
		Rules:   detector.DefaultRules(),
	})
	results, err := engine.ScanTree()
	if err != nil {
		t.Fatal(err)
	}

	var aws []string
	for _, r := range results {
		for _, f := range r.Findings {
			if f.DetectorID == "aws-access-key" {
				aws = append(aws, f.File)
			}
		}
	}
	if len(aws) != 1 {
		t.Fatalf("got %d aws findings, want 1 (%v)", len(aws), aws)
	}
	if aws[0] != "settings.py" {
		t.Errorf("file = %q, want settings.py", aws[0])
	}
}

func TestEngineRedactsDisplay(t *testing.T) {
	dir := t.TempDir()
	const key = "AKIAIOSFODNN7EXAMPLE"
	writeFile(t, dir, "a.py", []byte("aws_access_key_id = "+key+"\n"))

	engine := NewEngine(EngineOptions{
		Walk:    DefaultOptions(dir),
		Entropy: detector.DefaultEntropyConfig(),
		Allow:   detector.NewAllowlist(nil),
		Rules:   detector.DefaultRules(),
	})
	results, err := engine.ScanTree()
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d files, want 1", len(results))
	}
	if strings.Contains(results[0].Display, "IOSFODNN7EXAMPLE") {
		t.Errorf("display leaked the secret: %q", results[0].Display)
	}
	if !strings.Contains(results[0].Display, "AKIA****") {
		t.Errorf("display missing mask: %q", results[0].Display)
	}
}
