package report

import (
	"encoding/json"
	"strings"
	"testing"

	"secretgrate/internal/detector"
)

func TestRedactMasksSingleSecret(t *testing.T) {
	text := "key = AKIAIOSFODNN7EXAMPLE\n"
	secrets := []detector.Secret{{
		DetectorID: "aws-access-key",
		RuleName:   "AWS Access Key ID",
		Start:      6,
		End:        6 + len("AKIAIOSFODNN7EXAMPLE"),
		Match:      "AKIAIOSFODNN7EXAMPLE",
	}}

	out, entries := Redact(text, secrets)

	if strings.Contains(out, "IOSFODNN7EXAMPLE") {
		t.Errorf("secret tail leaked: %q", out)
	}
	if !strings.HasPrefix(out, "key = AKIA") {
		t.Errorf("unexpected masking: %q", out)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	if !strings.Contains(entries[0].Masked, "****") {
		t.Errorf("masked = %q, want a mask", entries[0].Masked)
	}
}

func TestBuildSARIFShape(t *testing.T) {
	findings := []Finding{{
		File:       "config/settings.py",
		DetectorID: "aws-access-key",
		RuleName:   "AWS Access Key ID",
		Start:      19,
		End:        39,
		Line:       3,
		Column:     20,
		EndLine:    3,
		EndColumn:  40,
		Masked:     "AKIA****",
	}}

	data, err := BuildSARIF(findings, "secretgrate")
	if err != nil {
		t.Fatal(err)
	}

	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["version"] != "2.1.0" {
		t.Errorf("version = %v, want 2.1.0", doc["version"])
	}
	runs := doc["runs"].([]any)
	if len(runs) != 1 {
		t.Fatalf("got %d runs, want 1", len(runs))
	}
	run := runs[0].(map[string]any)
	results := run["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	res := results[0].(map[string]any)
	if res["ruleId"] != "aws-access-key" {
		t.Errorf("ruleId = %v", res["ruleId"])
	}
	loc := res["locations"].([]any)[0].(map[string]any)
	phys := loc["physicalLocation"].(map[string]any)
	region := phys["region"].(map[string]any)
	if region["startLine"].(float64) != 3 || region["startColumn"].(float64) != 20 {
		t.Errorf("region = %v, want line 3 col 20", region)
	}
}
