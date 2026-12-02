package cache

import "testing"

func TestStoreAndLookup(t *testing.T) {
	c := New()
	in := KeyInput{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []KeyMatcher{{Key: "job", Op: "=", Value: "api"}},
	}
	key := c.Key(in)
	if key == "" {
		t.Fatal("Key returned an empty string")
	}
	if _, ok := c.Lookup(key); ok {
		t.Fatal("Lookup on an empty cache should miss")
	}
	plan := Plan{
		Metric:       "http_requests_total",
		Query:        `http_requests_total{job="api"}`,
		MatcherCount: 1,
		PolicyVer:    "v1",
	}
	c.Store(key, plan)
	got, ok := c.Lookup(key)
	if !ok {
		t.Fatal("Lookup after Store should hit")
	}
	if got.Query != plan.Query {
		t.Fatalf("Query = %q, want %q", got.Query, plan.Query)
	}
	if c.Len() != 1 {
		t.Fatalf("Len = %d, want 1", c.Len())
	}
}

func TestDistinctMetricsHaveDistinctKeys(t *testing.T) {
	c := New()
	a := c.Key(KeyInput{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []KeyMatcher{{Key: "job", Op: "=", Value: "api"}},
	})
	b := c.Key(KeyInput{
		Metric:    "node_cpu_seconds",
		PolicyVer: "v1",
		Matchers:  []KeyMatcher{{Key: "job", Op: "=", Value: "api"}},
	})
	if a == b {
		t.Fatal("different metrics produced the same key")
	}
}

func TestDistinctValuesHaveDistinctKeys(t *testing.T) {
	c := New()
	a := c.Key(KeyInput{
		Metric:   "http_requests_total",
		Matchers: []KeyMatcher{{Key: "job", Op: "=", Value: "api"}},
	})
	b := c.Key(KeyInput{
		Metric:   "http_requests_total",
		Matchers: []KeyMatcher{{Key: "job", Op: "=", Value: "web"}},
	})
	if a == b {
		t.Fatal("different values produced the same key")
	}
}

func TestStableKey(t *testing.T) {
	c := New()
	in := KeyInput{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers: []KeyMatcher{
			{Key: "job", Op: "=", Value: "api"},
			{Key: "zone", Op: "!=", Value: "eu"},
		},
	}
	if c.Key(in) != c.Key(in) {
		t.Fatal("Key is not deterministic for the same input")
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := New()
	done := make(chan struct{})
	for i := 0; i < 8; i++ {
		go func(n int) {
			defer func() { done <- struct{}{} }()
			key := c.Key(KeyInput{
				Metric:   "http_requests_total",
				Matchers: []KeyMatcher{{Key: "job", Op: "=", Value: "api"}},
			})
			c.Store(key, Plan{Query: `http_requests_total{job="api"}`})
			c.Lookup(key)
		}(i)
	}
	for i := 0; i < 8; i++ {
		<-done
	}
	if c.Len() != 1 {
		t.Fatalf("Len = %d, want 1", c.Len())
	}
}
