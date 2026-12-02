package overlay

import (
	"testing"

	"yamlgrit/internal/tree"
)

func strNode(s string) *tree.Node { return tree.NewScalar(s) }

func build(pairs ...any) *tree.Node {
	n := tree.NewMap()
	for i := 0; i < len(pairs); i += 2 {
		n.Set(pairs[i].(string), pairs[i+1].(*tree.Node), false)
	}
	return n
}

func TestApplyOverlayScalarWins(t *testing.T) {
	base := build("name", strNode("checkout"), "replicas", tree.NewScalar(2))
	ov := build("replicas", tree.NewScalar(5))

	merged, err := ApplyOverlay(base, ov)
	if err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}
	v, _ := merged.Get("replicas")
	if v.Value != 5 {
		t.Errorf("replicas = %#v, want 5", v.Value)
	}
	if name, _ := merged.Get("name"); name.Value != "checkout" {
		t.Errorf("name = %#v", name.Value)
	}
}

func TestApplyOverlayKeepsBaseKeys(t *testing.T) {
	base := build("name", strNode("checkout"), "namespace", strNode("prod"))
	ov := build("namespace", strNode("staging"))

	merged, err := ApplyOverlay(base, ov)
	if err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}
	if v, _ := merged.Get("name"); v.Value != "checkout" {
		t.Errorf("name = %#v", v.Value)
	}
	if v, _ := merged.Get("namespace"); v.Value != "staging" {
		t.Errorf("namespace = %#v", v.Value)
	}
}

func TestApplyOverlayMergesLabels(t *testing.T) {
	base := build("labels", build("team", strNode("payments")))
	ov := build("labels", build("team", strNode("checkout"), "env", strNode("prod")))

	merged, err := ApplyOverlay(base, ov)
	if err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}
	labels, _ := merged.Get("labels")
	if v, _ := labels.Get("team"); v.Value != "checkout" {
		t.Errorf("labels.team = %#v", v.Value)
	}
	if v, _ := labels.Get("env"); v.Value != "prod" {
		t.Errorf("labels.env = %#v", v.Value)
	}
}

func TestApplyOverlayMergesContainersByName(t *testing.T) {
	baseContainer := build(
		"name", strNode("api"),
		"image", strNode("registry/api:1.0"),
		"env", build("LOG_LEVEL", strNode("info"), "REGION", strNode("eu")),
	)
	base := build("containers", tree.NewSeq([]*tree.Node{baseContainer}))

	ovContainer := build(
		"name", strNode("api"),
		"env", build("LOG_LEVEL", strNode("warn")),
	)
	ov := build("containers", tree.NewSeq([]*tree.Node{ovContainer}))

	merged, err := ApplyOverlay(base, ov)
	if err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}
	containers, _ := merged.Get("containers")
	if len(containers.Items) != 1 {
		t.Fatalf("containers = %d, want 1", len(containers.Items))
	}
	env, _ := containers.Items[0].Get("env")
	if v, _ := env.Get("LOG_LEVEL"); v.Value != "warn" {
		t.Errorf("env.LOG_LEVEL = %#v", v.Value)
	}
	if v, _ := env.Get("REGION"); v.Value != "eu" {
		t.Errorf("env.REGION = %#v", v.Value)
	}
}

func TestApplyOverlayAppendsNewContainers(t *testing.T) {
	base := build("containers", tree.NewSeq([]*tree.Node{build("name", strNode("api"))}))
	ov := build("containers", tree.NewSeq([]*tree.Node{build("name", strNode("proxy"))}))

	merged, err := ApplyOverlay(base, ov)
	if err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}
	containers, _ := merged.Get("containers")
	if len(containers.Items) != 2 {
		t.Fatalf("containers = %d, want 2", len(containers.Items))
	}
	if name, _ := containers.Items[1].Get("name"); name.Value != "proxy" {
		t.Errorf("containers[1].name = %#v", name.Value)
	}
}

func TestApplyOverlaysInOrder(t *testing.T) {
	base := build("replicas", tree.NewScalar(1))
	first := build("replicas", tree.NewScalar(2), "namespace", strNode("staging"))
	second := build("replicas", tree.NewScalar(4))

	merged, err := ApplyOverlays(base, []*tree.Node{first, second})
	if err != nil {
		t.Fatalf("ApplyOverlays: %v", err)
	}
	if v, _ := merged.Get("replicas"); v.Value != 4 {
		t.Errorf("replicas = %#v, want 4", v.Value)
	}
	if v, _ := merged.Get("namespace"); v.Value != "staging" {
		t.Errorf("namespace = %#v", v.Value)
	}
}

func TestApplyOverlayDoesNotMutateBase(t *testing.T) {
	base := build("replicas", tree.NewScalar(1))
	ov := build("replicas", tree.NewScalar(9))

	if _, err := ApplyOverlay(base, ov); err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}
	if v, _ := base.Get("replicas"); v.Value != 1 {
		t.Errorf("base was mutated: replicas = %#v", v.Value)
	}
}
