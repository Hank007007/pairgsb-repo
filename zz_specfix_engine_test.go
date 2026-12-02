package metriselect

import (
	"strings"
	"testing"

	"metriselect/internal/promql"
)

func TestSpecFix_EngineCacheIsolatesIdentity(t *testing.T) {
	e := New(enginePolicy())

	first, err := e.Build(promql.Request{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []promql.Matcher{{Key: "job", Op: "=", Value: "a"}},
	})
	if err != nil {
		t.Fatalf("first Build: %v", err)
	}
	if first.Query != `http_requests_total{job="a"}` {
		t.Fatalf("first Query = %q", first.Query)
	}

	notEqual, err := e.Build(promql.Request{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []promql.Matcher{{Key: "job", Op: "!=", Value: "a"}},
	})
	if err != nil {
		t.Fatalf("job!=a Build: %v", err)
	}
	if notEqual.Query != `http_requests_total{job!="a"}` {
		t.Fatalf("job!=a Query = %q, want job!=\"a\"", notEqual.Query)
	}
	if notEqual.Query == first.Query {
		t.Fatal("operator change returned the cached equality query")
	}

	zone, err := e.Build(promql.Request{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []promql.Matcher{{Key: "zone", Op: "=", Value: "a"}},
	})
	if err != nil {
		t.Fatalf("zone Build: %v", err)
	}
	if !strings.Contains(zone.Query, `zone="a"`) {
		t.Fatalf("zone Query = %q", zone.Query)
	}

	v2, err := e.Build(promql.Request{
		Metric:    "http_requests_total",
		PolicyVer: "v2",
		Matchers:  []promql.Matcher{{Key: "job", Op: "=", Value: "a"}},
	})
	if err != nil {
		t.Fatalf("policy v2 Build: %v", err)
	}
	if v2.Query != first.Query {
		t.Fatalf("policy version change altered rendered query unexpectedly: %q vs %q", v2.Query, first.Query)
	}

	if got := e.CacheLen(); got != 4 {
		t.Fatalf("CacheLen = %d, want 4 distinct entries", got)
	}

	again, err := e.Build(promql.Request{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []promql.Matcher{{Key: "job", Op: "=", Value: "a"}},
	})
	if err != nil {
		t.Fatalf("repeat Build: %v", err)
	}
	if again != first {
		t.Fatalf("cache hit returned different plan: %+v vs %+v", again, first)
	}
	if got := e.CacheLen(); got != 4 {
		t.Fatalf("CacheLen = %d after cache hit, want 4", got)
	}
}

func TestSpecFix_EnginePropagatesRejections(t *testing.T) {
	e := New(enginePolicy())

	rejected := []promql.Request{
		{Metric: "secret_metric", PolicyVer: "v1"},
		{Metric: "job", PolicyVer: "v1"},
		{Metric: "secret metric{", PolicyVer: "v1"},
		{
			Metric:    "http_requests_total",
			PolicyVer: "v1",
			Matchers:  []promql.Matcher{{Key: "__name__", Op: "=", Value: "job"}},
		},
		{
			Metric:    "http_requests_total",
			PolicyVer: "v1",
			Matchers:  []promql.Matcher{{Key: "zone", Op: "=~", Value: "us.*"}},
		},
		{
			Metric:    "http_requests_total",
			PolicyVer: "v1",
			Matchers:  []promql.Matcher{{Key: "job", Op: "=~", Value: "["}},
		},
	}
	for i, req := range rejected {
		plan, err := e.Build(req)
		if err == nil {
			t.Errorf("case %d: Build returned nil error for %+v (plan %+v)", i, req, plan)
			continue
		}
		if plan.Query != "" {
			t.Errorf("case %d: rejected request returned usable plan %+v", i, plan)
		}
	}
	if got := e.CacheLen(); got != 0 {
		t.Fatalf("CacheLen = %d after rejections, want 0", got)
	}

	valid := promql.Request{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []promql.Matcher{{Key: "job", Op: "=", Value: "api"}},
	}
	if _, err := e.Build(valid); err != nil {
		t.Fatalf("valid request after rejections failed: %v", err)
	}
	if got := e.CacheLen(); got != 1 {
		t.Fatalf("CacheLen = %d after one valid Build, want 1", got)
	}
}
