package cache

import "testing"

func specFixBaseKeyInput() KeyInput {
	return KeyInput{
		Metric:    "http_requests_total",
		PolicyVer: "v1",
		Matchers:  []KeyMatcher{{Key: "job", Op: "=", Value: "a"}},
	}
}

func TestSpecFix_KeySeparatesIdentity(t *testing.T) {
	c := New()
	base := c.Key(specFixBaseKeyInput())

	tests := []struct {
		name string
		mut  func(in *KeyInput)
	}{
		{"operator", func(in *KeyInput) { in.Matchers[0].Op = "!=" }},
		{"label key", func(in *KeyInput) { in.Matchers[0].Key = "zone" }},
		{"value", func(in *KeyInput) { in.Matchers[0].Value = "b" }},
		{"policy version", func(in *KeyInput) { in.PolicyVer = "v2" }},
		{"metric", func(in *KeyInput) { in.Metric = "node_cpu_seconds" }},
		{"matcher order", func(in *KeyInput) {
			in.Matchers = []KeyMatcher{
				{Key: "zone", Op: "=", Value: "eu"},
				{Key: "job", Op: "=", Value: "a"},
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := specFixBaseKeyInput()
			tc.mut(&in)
			if got := c.Key(in); got == base {
				t.Fatalf("key for %s collided with base key %q", tc.name, base)
			}
		})
	}
}

func TestSpecFix_KeyStableAndOrderSensitive(t *testing.T) {
	c := New()
	in := specFixBaseKeyInput()
	if c.Key(in) != c.Key(in) {
		t.Fatal("Key is not deterministic")
	}

	first := c.Key(KeyInput{
		Metric:    "m",
		PolicyVer: "v1",
		Matchers:  []KeyMatcher{{Key: "job", Op: "=", Value: "a"}, {Key: "zone", Op: "=", Value: "eu"}},
	})
	reversed := c.Key(KeyInput{
		Metric:    "m",
		PolicyVer: "v1",
		Matchers:  []KeyMatcher{{Key: "zone", Op: "=", Value: "eu"}, {Key: "job", Op: "=", Value: "a"}},
	})
	if first == reversed {
		t.Fatal("matcher order must participate in the key")
	}
}

func TestSpecFix_KeyNoDelimiterCollisions(t *testing.T) {
	c := New()
	a := c.Key(KeyInput{Metric: "m", Matchers: []KeyMatcher{{Key: "k", Op: "=", Value: "a\x1fb"}}})
	b := c.Key(KeyInput{Metric: "m", Matchers: []KeyMatcher{{Key: "k", Op: "=", Value: "a;"}}})
	d := c.Key(KeyInput{Metric: "m", Matchers: []KeyMatcher{{Key: "k", Op: "=", Value: "a"}}})
	if a == b || a == d || b == d {
		t.Fatalf("keys collided for distinct values: %q %q %q", a, b, d)
	}

	collisionAttempts := []KeyInput{
		{Metric: "1", PolicyVer: ":", Matchers: []KeyMatcher{{Key: "x", Op: "=", Value: ""}}},
		{Metric: "", PolicyVer: "1:", Matchers: []KeyMatcher{{Key: "x", Op: "=", Value: ""}}},
	}
	keys := map[string]bool{}
	for _, in := range collisionAttempts {
		k := c.Key(in)
		if keys[k] {
			t.Fatalf("collision for length-prefixed fields: %q", k)
		}
		keys[k] = true
	}
}
