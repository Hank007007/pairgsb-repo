package decode

import (
	"errors"
	"strings"
	"testing"

	"yamlgrit/internal/yaml"
)

// gritFourFieldFanout is the adversarial shape from docs/decode-rules.md 4.2:
// one anchored four-field mapping referenced by many sequence aliases.
func gritFourFieldFanout(aliases int) string {
	var b strings.Builder
	b.WriteString("name: fanout\n")
	b.WriteString("p: &p\n")
	b.WriteString("  f1: one\n  f2: two\n  f3: three\n  f4: four\n")
	b.WriteString("items:\n")
	for i := 0; i < aliases; i++ {
		b.WriteString("  - *p\n")
	}
	return b.String()
}

// gritScalarFanout counts n alias copies of one anchored scalar; the document
// produces n+3 nodes (root mapping, anchored scalar, sequence).
func gritScalarFanout(aliases int) string {
	var b strings.Builder
	b.WriteString("p: &p hello\n")
	b.WriteString("items:\n")
	for i := 0; i < aliases; i++ {
		b.WriteString("  - *p\n")
	}
	return b.String()
}

func TestExpansionBudgetIsDocumentWide(t *testing.T) {
	loader := NewLoader(LoaderOptions{})

	if _, err := loader.Load([]byte(gritFourFieldFanout(1900))); err != nil {
		t.Fatalf("1900 alias copies (~9500 nodes) should stay under budget: %v", err)
	}

	_, err := loader.Load([]byte(gritFourFieldFanout(4000)))
	if err == nil {
		t.Fatal("4000 alias copies (~20000 nodes) must be rejected by the budget")
	}
	if !strings.Contains(err.Error(), "budget") || !strings.Contains(err.Error(), "10000") {
		t.Fatalf("budget error must name the budget and limit, got: %v", err)
	}
}

func TestExpansionBudgetBoundary(t *testing.T) {
	loader := NewLoader(LoaderOptions{})

	if _, err := loader.Load([]byte(gritScalarFanout(MaxExpandedNodes - 3))); err != nil {
		t.Fatalf("exactly %d produced nodes must be accepted: %v", MaxExpandedNodes, err)
	}

	_, err := loader.Load([]byte(gritScalarFanout(MaxExpandedNodes - 2)))
	if err == nil || !strings.Contains(err.Error(), "budget") {
		t.Fatalf("%d produced nodes must exceed the budget, got err=%v", MaxExpandedNodes+1, err)
	}
}

func TestExpandRejectsAnchorCycles(t *testing.T) {
	cases := map[string]string{
		"self mapping": "foo: &foo\n  bar: *foo\n",
		"merge cycle":  "a: &a\n  <<: *a\n",
		"nested cycle": "a: &a\n  b: &b\n    y: *a\n  x: *b\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			doc, err := yaml.Parse(src)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if _, err := ExpandAliases(doc); err == nil {
				t.Fatal("expected the anchor cycle to be rejected")
			} else if !strings.Contains(err.Error(), "cycle") {
				t.Fatalf("error %q should name the cycle", err)
			}
		})
	}
}

func TestExpandSharedAnchorIsNotACycle(t *testing.T) {
	root, err := NewLoader(LoaderOptions{}).Load([]byte(`
p: &p
  a: 1
first: *p
second: *p
`))
	if err != nil {
		t.Fatalf("shared anchor without a cycle must expand: %v", err)
	}
	first, ok := root.Get("first")
	if !ok {
		t.Fatal("first alias missing")
	}
	second, ok := root.Get("second")
	if !ok {
		t.Fatal("second alias missing")
	}
	if first == second {
		t.Fatal("each alias must materialise a fresh copy")
	}
}

func TestLoaderStrictReportsEveryUnknownPath(t *testing.T) {
	src := `
name: strict-demo
hostNetwork: true
hostPID: true
containers:
  - name: api
    image: registry/api:1.0
    hostNetwork: true
`
	_, err := NewLoader(LoaderOptions{StrictFields: true}).Load([]byte(src))
	if err == nil {
		t.Fatal("strict loader must reject unknown fields")
	}
	var unknown *UnknownFieldError
	if !errors.As(err, &unknown) {
		t.Fatalf("error type = %T, want *UnknownFieldError: %v", err, err)
	}
	seen := map[string]bool{}
	for _, field := range unknown.Fields {
		seen[field] = true
	}
	for _, want := range []string{"hostNetwork", "hostPID", "containers[0].hostNetwork"} {
		if !seen[want] {
			t.Errorf("unknown paths %v missing %q", unknown.Fields, want)
		}
	}
}

func TestLoaderStrictAcceptsCanonicalSpellings(t *testing.T) {
	src := `
name: checkout
service_account: platform-sa
security_context:
  run_as_user: 10001
  run_as_non_root: true
containers:
  - name: api
    image: registry/api:1.0
    security_context:
      privileged: false
`
	if _, err := NewLoader(LoaderOptions{StrictFields: true}).Load([]byte(src)); err != nil {
		t.Fatalf("canonical snake_case keys must pass strict mode: %v", err)
	}
}
