package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeManifest(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

const baseManifest = `
name: checkout
namespace: prod
service_account: checkout-sa
replicas: 2
labels:
  team: payments
containers:
  - name: api
    image: registry/api:1.0
    env:
      LOG_LEVEL: info
      REGION: eu
    resources:
      cpu_request: 250m
      memory_limit: 512Mi
`

const prodOverlay = `
replicas: 5
labels:
  env: prod
containers:
  - name: api
    env:
      LOG_LEVEL: warn
    resources:
      cpu_limit: "2"
`

func TestRunBaseOnly(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", baseManifest)

	res, err := run(base, options{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.spec.Name != "checkout" || res.spec.ServiceAccountName != "checkout-sa" {
		t.Errorf("spec identity = %+v", res.spec)
	}
	if res.spec.Replicas != 2 {
		t.Errorf("replicas = %d, want 2", res.spec.Replicas)
	}
	if len(res.spec.Containers) != 1 {
		t.Fatalf("containers = %d, want 1", len(res.spec.Containers))
	}
	if got := res.spec.Containers[0].Env["region"]; got != "eu" {
		t.Errorf("env.region = %q, want eu", got)
	}
	if got := res.spec.Containers[0].Resources.CPURequest; got != "250m" {
		t.Errorf("cpu request = %q, want 250m", got)
	}
}

func TestRunWithOverlay(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", baseManifest)
	ov := writeManifest(t, dir, "prod.yaml", prodOverlay)

	res, err := run(base, options{overlays: []string{ov}})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.spec.Replicas != 5 {
		t.Errorf("replicas = %d, want 5", res.spec.Replicas)
	}
	if res.spec.Labels["team"] != "payments" || res.spec.Labels["env"] != "prod" {
		t.Errorf("labels = %#v", res.spec.Labels)
	}
	container := res.spec.Containers[0]
	if got := container.Env["log-level"]; got != "warn" {
		t.Errorf("env.log-level = %q, want warn", got)
	}
	if got := container.Env["region"]; got != "eu" {
		t.Errorf("env.region = %q, want eu", got)
	}
	if got := container.Resources.CPULimit; got != "2" {
		t.Errorf("cpu limit = %q, want 2", got)
	}
	if got := container.Resources.MemoryLimit; got != "512Mi" {
		t.Errorf("memory limit = %q, want 512Mi", got)
	}
}

func TestRunAppliesOverlaysInOrder(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", baseManifest)
	first := writeManifest(t, dir, "first.yaml", "replicas: 4\n")
	second := writeManifest(t, dir, "second.yaml", "replicas: 7\n")

	res, err := run(base, options{overlays: []string{first, second}})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.spec.Replicas != 7 {
		t.Errorf("replicas = %d, want 7", res.spec.Replicas)
	}
}

func TestRunRejectsInadmissibleBase(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", `
name: checkout
containers:
  - name: api
    image: registry/api:latest
`)
	if _, err := run(base, options{}); err == nil {
		t.Fatal("expected admission to reject the manifest")
	}
}

func TestRunRejectsMissingBase(t *testing.T) {
	if _, err := run(filepath.Join(t.TempDir(), "absent.yaml"), options{}); err == nil {
		t.Fatal("expected an error for a missing manifest")
	}
}

func TestRunRejectsMalformedOverlay(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", baseManifest)
	ov := writeManifest(t, dir, "broken.yaml", "containers: not-a-list\n")

	if _, err := run(base, options{overlays: []string{ov}}); err == nil {
		t.Fatal("expected an error for a malformed overlay")
	}
}
