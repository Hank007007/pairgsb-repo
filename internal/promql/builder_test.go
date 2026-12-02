package promql

import (
	"testing"

	"metriselect/internal/policy"
)

func testPolicy() *policy.Policy {
	return &policy.Policy{
		Version: "v1",
		MetricAllowlist: map[string]bool{
			"http_requests_total": true,
		},
		LabelAllowlist: map[string]bool{
			"job":    true,
			"method": true,
			"zone":   true,
			"le":     true,
		},
		RegexAllowlist: map[string]bool{
			"job":    true,
			"method": true,
		},
		MatcherLimit:      8,
		RegexByteLimit:    128,
		SelectorByteLimit: 512,
	}
}

func TestBuildRendersSingleMatcher(t *testing.T) {
	b := NewBuilder(testPolicy())
	plan, err := b.Build(Request{
		Metric:    "http_requests_total",
		Matchers:  []Matcher{{Key: "job", Op: "=", Value: "api"}},
		PolicyVer: "v1",
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	const want = `http_requests_total{job="api"}`
	if plan.Query != want {
		t.Fatalf("Query = %q, want %q", plan.Query, want)
	}
	if plan.Metric != "http_requests_total" {
		t.Fatalf("Metric = %q", plan.Metric)
	}
	if plan.MatcherCount != 1 {
		t.Fatalf("MatcherCount = %d, want 1", plan.MatcherCount)
	}
	if plan.PolicyVer != "v1" {
		t.Fatalf("PolicyVer = %q, want v1", plan.PolicyVer)
	}
	if plan.Truncated {
		t.Fatal("Truncated = true for a selector within budget")
	}
}

func TestBuildPreservesMatcherOrder(t *testing.T) {
	b := NewBuilder(testPolicy())
	plan, err := b.Build(Request{
		Metric: "http_requests_total",
		Matchers: []Matcher{
			{Key: "job", Op: "=", Value: "api"},
			{Key: "method", Op: "!=", Value: "GET"},
			{Key: "zone", Op: "=", Value: "eu-west"},
		},
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	const want = `http_requests_total{job="api",method!="GET",zone="eu-west"}`
	if plan.Query != want {
		t.Fatalf("Query = %q, want %q", plan.Query, want)
	}
	if plan.MatcherCount != 3 {
		t.Fatalf("MatcherCount = %d, want 3", plan.MatcherCount)
	}
}

func TestBuildWithoutMatchers(t *testing.T) {
	b := NewBuilder(testPolicy())
	plan, err := b.Build(Request{Metric: "http_requests_total"})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if plan.Query != "http_requests_total" {
		t.Fatalf("Query = %q, want bare metric name", plan.Query)
	}
	if plan.MatcherCount != 0 {
		t.Fatalf("MatcherCount = %d, want 0", plan.MatcherCount)
	}
}

func TestBuildEmptyValue(t *testing.T) {
	b := NewBuilder(testPolicy())
	plan, err := b.Build(Request{
		Metric:   "http_requests_total",
		Matchers: []Matcher{{Key: "job", Op: "=", Value: ""}},
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	const want = `http_requests_total{job=""}`
	if plan.Query != want {
		t.Fatalf("Query = %q, want %q", plan.Query, want)
	}
}

func TestEscapeLabelValueQuoting(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`plain`, `plain`},
		{`a"b`, `a\"b`},
		{`"`, `\"`},
		{``, ``},
	}
	for _, tc := range cases {
		if got := escapeLabelValue(tc.in); got != tc.want {
			t.Errorf("escapeLabelValue(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
