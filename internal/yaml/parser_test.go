package yaml

import "testing"

func mustParse(t *testing.T, src string) *Node {
	t.Helper()
	doc, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return doc
}

func root(t *testing.T, doc *Node) *Node {
	t.Helper()
	if doc.Kind != Document || len(doc.Items) != 1 {
		t.Fatalf("expected one document root, got %s with %d items", doc.Kind, len(doc.Items))
	}
	return doc.Items[0]
}

func TestParseBlockMapping(t *testing.T) {
	doc := mustParse(t, `
name: checkout
namespace: prod
replicas: 3
labels:
  team: payments
  tier: backend
`)
	m := root(t, doc)
	if m.Kind != Mapping {
		t.Fatalf("root kind = %s, want mapping", m.Kind)
	}
	if len(m.Pairs) != 4 {
		t.Fatalf("pairs = %d, want 4", len(m.Pairs))
	}
	if v, _ := m.Get("name"); v.Value != "checkout" {
		t.Errorf("name = %q", v.Value)
	}
	labels, _ := m.Get("labels")
	if labels.Kind != Mapping || len(labels.Pairs) != 2 {
		t.Fatalf("labels = %+v", labels)
	}
	if v, _ := labels.Get("team"); v.Value != "payments" {
		t.Errorf("labels.team = %q", v.Value)
	}
}

func TestParseSequences(t *testing.T) {
	doc := mustParse(t, `
command:
  - /app/server
  - --verbose
ports:
  - 8080
  - 8443
`)
	m := root(t, doc)
	cmd, _ := m.Get("command")
	if cmd.Kind != Sequence || len(cmd.Items) != 2 {
		t.Fatalf("command = %+v", cmd)
	}
	if cmd.Items[1].Value != "--verbose" {
		t.Errorf("command[1] = %q", cmd.Items[1].Value)
	}
	ports, _ := m.Get("ports")
	if ports.Kind != Sequence || len(ports.Items) != 2 {
		t.Fatalf("ports = %+v", ports)
	}
	if ports.Items[0].Value != "8080" {
		t.Errorf("ports[0] = %q", ports.Items[0].Value)
	}
}

func TestParseNestedStructure(t *testing.T) {
	doc := mustParse(t, `
containers:
  - name: api
    image: registry/api:1.0
    env:
      LOG_LEVEL: info
      DEBUG: "false"
  - name: sidecar
    image: registry/sidecar:2.1
`)
	m := root(t, doc)
	cs, _ := m.Get("containers")
	if cs.Kind != Sequence || len(cs.Items) != 2 {
		t.Fatalf("containers = %+v", cs)
	}
	second := cs.Items[1]
	if second.Kind != Mapping {
		t.Fatalf("containers[1] kind = %s", second.Kind)
	}
	if v, _ := second.Get("name"); v.Value != "sidecar" {
		t.Errorf("containers[1].name = %q", v.Value)
	}
	env, _ := cs.Items[0].Get("env")
	if env.Kind != Mapping || len(env.Pairs) != 2 {
		t.Fatalf("env = %+v", env)
	}
}

func TestParseFlowAndQuotes(t *testing.T) {
	doc := mustParse(t, `
args: ["one", 'two three', "four"]
note: "quoted # not a comment"
plain: value # trailing comment
multi: "line\nbreak"
`)
	m := root(t, doc)
	args, _ := m.Get("args")
	if args.Kind != Sequence || len(args.Items) != 3 {
		t.Fatalf("args = %+v", args)
	}
	if args.Items[1].Value != "two three" {
		t.Errorf("args[1] = %q", args.Items[1].Value)
	}
	if v, _ := m.Get("note"); v.Value != "quoted # not a comment" {
		t.Errorf("note = %q", v.Value)
	}
	if v, _ := m.Get("plain"); v.Value != "value" {
		t.Errorf("plain = %q", v.Value)
	}
	if v, _ := m.Get("multi"); v.Value != "line\nbreak" {
		t.Errorf("multi = %q", v.Value)
	}
}

func TestParseAnchorsAndAliases(t *testing.T) {
	doc := mustParse(t, `
defaults: &defaults
  timeout: 30
  retries: 3
primary:
  <<: *defaults
  timeout: 60
`)
	m := root(t, doc)
	primary, _ := m.Get("primary")
	merged, ok := primary.Get("<<")
	if !ok {
		t.Fatal("primary has no merge key")
	}
	if merged.Kind != Alias {
		t.Fatalf("merge value kind = %s, want alias", merged.Kind)
	}
	target := merged.Resolve()
	if target == nil || target.Kind != Mapping {
		t.Fatalf("resolved anchor = %+v", target)
	}
	if v, _ := target.Get("timeout"); v.Value != "30" {
		t.Errorf("anchor timeout = %q", v.Value)
	}
}

func TestParseAliasToUnknownAnchor(t *testing.T) {
	if _, err := Parse("a: *missing\n"); err == nil {
		t.Fatal("expected an error for an undefined anchor")
	}
}

func TestParseCommentsAndDocumentMarkers(t *testing.T) {
	doc := mustParse(t, `---
# leading comment
name: checkout

  # indented comment
namespace: prod
...
`)
	m := root(t, doc)
	if len(m.Pairs) != 2 {
		t.Fatalf("pairs = %d, want 2", len(m.Pairs))
	}
}
