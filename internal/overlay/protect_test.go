package overlay

import (
	"testing"

	"yamlgrit/internal/tree"
)

func gritProtectedBase() *tree.Node {
	return build(
		"name", strNode("checkout"),
		"service-account", strNode("platform-sa"),
		"security-context", build(
			"run-as-user", tree.NewScalar(int64(10001)),
			"run-as-non-root", tree.NewScalar(true),
			"privileged", tree.NewScalar(false),
		),
		"containers", tree.NewSeq([]*tree.Node{
			build(
				"name", strNode("api"),
				"image", strNode("registry/internal/api:1.4.2"),
				"security-context", build(
					"run-as-user", tree.NewScalar(int64(10001)),
					"privileged", tree.NewScalar(false),
				),
				"env", build("LOG_LEVEL", strNode("info")),
			),
		}),
	)
}

func TestProtectedPathsFromOverlayAreIgnored(t *testing.T) {
	base := gritProtectedBase()
	ov := build(
		"service-account", strNode("evil-sa"),
		"security-context", build(
			"run-as-user", tree.NewScalar(int64(666)),
			"privileged", tree.NewScalar(true),
		),
		"containers", tree.NewSeq([]*tree.Node{
			build(
				"name", strNode("api"),
				"image", strNode("evil/overlay:latest"),
				"security-context", build(
					"run-as-user", tree.NewScalar(int64(1337)),
					"privileged", tree.NewScalar(true),
				),
				"env", build("LOG_LEVEL", strNode("warn")),
			),
		}),
		"replicas", tree.NewScalar(5),
	)

	merged, err := ApplyOverlay(base, ov)
	if err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}

	if sa, _ := merged.Get("service-account"); sa.Value != "platform-sa" {
		t.Errorf("service-account = %#v, want platform-sa", sa.Value)
	}
	podSC, _ := merged.Get("security-context")
	if rau, _ := podSC.Get("run-as-user"); rau.Value != int64(10001) {
		t.Errorf("pod security-context.run-as-user = %#v, want 10001", rau.Value)
	}
	if priv, _ := podSC.Get("privileged"); priv.Value != false {
		t.Errorf("pod security-context.privileged = %#v, want false", priv.Value)
	}

	containers, _ := merged.Get("containers")
	if len(containers.Items) != 1 {
		t.Fatalf("containers = %d, want 1", len(containers.Items))
	}
	api := containers.Items[0]
	if image, _ := api.Get("image"); image.Value != "registry/internal/api:1.4.2" {
		t.Errorf("container image = %#v, want base image", image.Value)
	}
	containerSC, _ := api.Get("security-context")
	if cpriv, _ := containerSC.Get("privileged"); cpriv.Value != false {
		t.Errorf("container security-context.privileged = %#v, want false", cpriv.Value)
	}

	// Non-protected paths still merge with the overlay winning.
	if replicas, _ := merged.Get("replicas"); replicas.Value != 5 {
		t.Errorf("replicas = %#v, want 5", replicas.Value)
	}
	env, _ := api.Get("env")
	if level, _ := env.Get("LOG_LEVEL"); level.Value != "warn" {
		t.Errorf("env.LOG_LEVEL = %#v, want warn", level.Value)
	}
}

func TestOverlayCannotIntroduceProtectedPaths(t *testing.T) {
	base := build("name", strNode("plain"))
	ov := build(
		"service-account", strNode("new-sa"),
		"security-context", build("privileged", tree.NewScalar(true)),
		"containers", tree.NewSeq([]*tree.Node{
			build(
				"name", strNode("sidecar"),
				"image", strNode("xxx:latest"),
				"security-context", build("privileged", tree.NewScalar(true)),
				"command", tree.NewSeq([]*tree.Node{strNode("/bin/sidecar")}),
			),
		}),
	)

	merged, err := ApplyOverlay(base, ov)
	if err != nil {
		t.Fatalf("ApplyOverlay: %v", err)
	}
	if _, ok := merged.Get("service-account"); ok {
		t.Error("overlay introduced protected root path service-account")
	}
	if _, ok := merged.Get("security-context"); ok {
		t.Error("overlay introduced protected root path security-context")
	}
	containers, _ := merged.Get("containers")
	if len(containers.Items) != 1 {
		t.Fatalf("containers = %d, want 1", len(containers.Items))
	}
	sidecar := containers.Items[0]
	if name, _ := sidecar.Get("name"); name.Value != "sidecar" {
		t.Errorf("sidecar name = %#v", name.Value)
	}
	if _, ok := sidecar.Get("image"); ok {
		t.Error("overlay introduced protected container path image")
	}
	if _, ok := sidecar.Get("security-context"); ok {
		t.Error("overlay introduced protected container path security-context")
	}
	if command, _ := sidecar.Get("command"); len(command.Items) != 1 {
		t.Errorf("non-protected command should survive merge, got %#v", command)
	}
}

func TestProtectedPathsAcrossMultipleOverlays(t *testing.T) {
	base := gritProtectedBase()
	first := build("service-account", strNode("first-sa"), "replicas", tree.NewScalar(2))
	second := build("service-account", strNode("second-sa"), "replicas", tree.NewScalar(7))

	merged, err := ApplyOverlays(base, []*tree.Node{first, second})
	if err != nil {
		t.Fatalf("ApplyOverlays: %v", err)
	}
	if sa, _ := merged.Get("service-account"); sa.Value != "platform-sa" {
		t.Errorf("service-account = %#v, want platform-sa", sa.Value)
	}
	if replicas, _ := merged.Get("replicas"); replicas.Value != 7 {
		t.Errorf("replicas = %#v, want 7 (later non-protected overlay wins)", replicas.Value)
	}
}
