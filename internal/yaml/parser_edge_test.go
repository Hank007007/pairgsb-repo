package yaml

import "testing"

func parseMapping(t *testing.T, src string) *Node {
	t.Helper()
	m := root(t, mustParse(t, src))
	if m.Kind != Mapping {
		t.Fatalf("root kind = %s, want mapping", m.Kind)
	}
	return m
}

func TestParseAnchorOnSequenceItemMapping(t *testing.T) {
	m := parseMapping(t, `
containers:
  - &api
    name: api
    image: registry/api:1.0
  - name: sidecar
    image: registry/sidecar:1.0
`)
	containers, _ := m.Get("containers")
	if len(containers.Items) != 2 {
		t.Fatalf("containers = %d, want 2", len(containers.Items))
	}
	first := containers.Items[0]
	if first.Anchor != "api" {
		t.Errorf("containers[0].anchor = %q, want api", first.Anchor)
	}
	if v, _ := first.Get("name"); v.Value != "api" {
		t.Errorf("containers[0].name = %q", v.Value)
	}
}

func TestParseAnchorOnKey(t *testing.T) {
	doc := mustParse(t, `
&root
name: checkout
namespace: prod
alias: *root
`)
	m := root(t, doc)
	if m.Anchor != "root" {
		t.Fatalf("root anchor = %q, want root", m.Anchor)
	}
	alias, _ := m.Get("alias")
	if alias.Kind != Alias || alias.Resolve() != m {
		t.Fatalf("alias does not resolve to the anchored mapping")
	}
}

func TestParseBlockScalar(t *testing.T) {
	m := parseMapping(t, `
script: |
  line one
  line two
folded: >
  wrapped
  text
`)
	if v, _ := m.Get("script"); v.Value != "line one\nline two\n" {
		t.Errorf("script = %q", v.Value)
	}
	if v, _ := m.Get("folded"); v.Value != "wrapped text\n" {
		t.Errorf("folded = %q", v.Value)
	}
}

func TestParseFlowMapping(t *testing.T) {
	m := parseMapping(t, `
resources: {cpu: 250m, memory: 512Mi}
`)
	res, _ := m.Get("resources")
	if res.Kind != Mapping {
		t.Fatalf("resources kind = %s", res.Kind)
	}
	if v, _ := res.Get("memory"); v.Value != "512Mi" {
		t.Errorf("resources.memory = %q", v.Value)
	}
}

func TestParseAliasInsideFlowSequence(t *testing.T) {
	m := parseMapping(t, `
base: &base registry/api:1.0
images: [*base, "registry/other:2.0"]
`)
	images, _ := m.Get("images")
	if len(images.Items) != 2 {
		t.Fatalf("images = %d", len(images.Items))
	}
	if images.Items[0].Kind != Alias {
		t.Fatalf("images[0] kind = %s, want alias", images.Items[0].Kind)
	}
	if got := images.Items[0].Resolve().Value; got != "registry/api:1.0" {
		t.Errorf("images[0] = %q", got)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []string{
		"name: [unterminated\n",
		"name: \"unterminated\n",
		"a: 1\n  b: 2\n",
	}
	for _, src := range cases {
		if _, err := Parse(src); err == nil {
			t.Errorf("Parse(%q) accepted an invalid document", src)
		}
	}
}
