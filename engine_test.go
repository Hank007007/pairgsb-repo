package metriselect

import (
	"testing"

	"metriselect/internal/policy"
	"metriselect/internal/promql"
)

func enginePolicy() *policy.Policy {
	return &policy.Policy{
		Version: "v1",
		MetricAllowlist: map[string]bool{
			"http_requests_total": true,
		},
		LabelAllowlist: map[string]bool{
			"job":    true,
			"method": true,
			"zone":   true,
		},
		RegexAllowlist: map[string]bool{
			"job":    true,
			"method": true,
		},
		MatcherLimit:      8,
		RegexByteLimit:    64,
		SelectorByteLimit: 256,
	}
}

func TestEngineBuildsPlan(t *testing.T) {
	e := New(enginePolicy())
	plan, err := e.Build(promql.Request{
		Metric:    "http_requests_total",
		Matchers:  []promql.Matcher{{Key: "job", Op: "=", Value: "api"}},
		PolicyVer: "v1",
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	const want = `http_requests_total{job="api"}`
	if plan.Query != want {
		t.Fatalf("Query = %q, want %q", plan.Query, want)
	}
	if plan.PolicyVer != "v1" {
		t.Fatalf("PolicyVer = %q, want v1", plan.PolicyVer)
	}
}

func TestEngineReusesCachedPlan(t *testing.T) {
	e := New(enginePolicy())
	req := promql.Request{
		Metric:    "http_requests_total",
		Matchers:  []promql.Matcher{{Key: "job", Op: "=", Value: "api"}},
		PolicyVer: "v1",
	}
	first, err := e.Build(req)
	if err != nil {
		t.Fatalf("first Build: %v", err)
	}
	if e.CacheLen() != 1 {
		t.Fatalf("CacheLen = %d after first Build, want 1", e.CacheLen())
	}
	second, err := e.Build(req)
	if err != nil {
		t.Fatalf("second Build: %v", err)
	}
	if first != second {
		t.Fatalf("repeat Build returned a different plan: %+v vs %+v", first, second)
	}
	if e.CacheLen() != 1 {
		t.Fatalf("CacheLen = %d after repeat Build, want 1", e.CacheLen())
	}
}
