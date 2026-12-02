package policy

import "testing"

func fixture() *Policy {
	return &Policy{
		Version: "v1",
		MetricAllowlist: map[string]bool{
			"http_requests_total": true,
			"node_cpu_seconds":    true,
		},
		LabelAllowlist: map[string]bool{
			"job":      true,
			"instance": true,
			"zone":     true,
		},
		RegexAllowlist: map[string]bool{
			"job": true,
		},
		MatcherLimit:      4,
		RegexByteLimit:    64,
		SelectorByteLimit: 256,
	}
}

func TestAllowedMetric(t *testing.T) {
	p := fixture()
	if !p.AllowedMetric("http_requests_total") {
		t.Fatal("configured metric should be allowed")
	}
	if p.AllowedMetric("secret_metric") {
		t.Fatal("unknown metric should not be allowed")
	}
	if p.AllowedMetric("") {
		t.Fatal("empty metric should not be allowed")
	}
}

func TestAllowedLabel(t *testing.T) {
	p := fixture()
	if !p.AllowedLabel("job") {
		t.Fatal("configured label should be allowed")
	}
	if p.AllowedLabel("unknown_label") {
		t.Fatal("unknown label should not be allowed")
	}
}

func TestCheckLabel(t *testing.T) {
	p := fixture()
	if err := p.CheckLabel("instance"); err != nil {
		t.Fatalf("CheckLabel on an allowed label: %v", err)
	}
	if err := p.CheckLabel("unknown_label"); err == nil {
		t.Fatal("CheckLabel should reject an unknown label")
	}
}

func TestCheckMatcherCount(t *testing.T) {
	p := fixture()
	if err := p.CheckMatcherCount(0); err != nil {
		t.Fatalf("CheckMatcherCount(0): %v", err)
	}
	if err := p.CheckMatcherCount(p.MatcherLimit); err != nil {
		t.Fatalf("CheckMatcherCount(%d): %v", p.MatcherLimit, err)
	}
	if err := p.CheckMatcherCount(p.MatcherLimit + 1); err == nil {
		t.Fatal("CheckMatcherCount should reject counts above the limit")
	}
}

func TestCheckOperator(t *testing.T) {
	p := fixture()
	for _, op := range []string{"=", "!="} {
		if err := p.CheckOperator("zone", op); err != nil {
			t.Fatalf("CheckOperator(zone, %q): %v", op, err)
		}
	}
	for _, op := range []string{"=~", "!~"} {
		if err := p.CheckOperator("job", op); err != nil {
			t.Fatalf("CheckOperator(job, %q): %v", op, err)
		}
		if err := p.CheckOperator("zone", op); err == nil {
			t.Fatalf("CheckOperator(zone, %q) should be rejected", op)
		}
	}
	if err := p.CheckOperator("job", "~~"); err == nil {
		t.Fatal("CheckOperator should reject an unknown operator")
	}
}

func TestMaxSelectorBytesWithinBudget(t *testing.T) {
	p := fixture()
	bytes, ok := p.MaxSelectorBytes("http_requests_total", []SizeLabel{
		{Key: "job", Op: "=", Value: "api"},
	})
	if !ok {
		t.Fatal("a small selector should fit the default budget")
	}
	if bytes <= 0 {
		t.Fatalf("measured size = %d, want a positive number", bytes)
	}
}
