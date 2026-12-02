package main

import (
	"errors"
	"strings"
	"testing"

	"yamlgrit/internal/policy"
)

func TestRunStrictRejectsUnknownFieldsWithPaths(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", `
name: strict-demo
hostNetwork: true
hostPID: true
containers:
  - name: api
    image: registry/api:1.0
    hostNetwork: true
`)
	_, err := run(base, options{strictFields: true})
	if err == nil {
		t.Fatal("expected strict run to reject unknown fields")
	}
	msg := err.Error()
	for _, want := range []string{"hostNetwork", "hostPID", "containers[0].hostNetwork"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not list path %q", msg, want)
		}
	}
}

func TestRunDuplicateCanonicalKeyRejected(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", `
name: dup-demo
containers:
  - name: api
    image: registry/api:first
    Image: registry/api:second
`)
	_, err := run(base, options{})
	if err == nil {
		t.Fatal("expected canonical duplicate keys to be rejected")
	}
	if !strings.Contains(err.Error(), "duplicate key") {
		t.Fatalf("error %q should report a duplicate key", err.Error())
	}
}

func TestRunOverlayProtectedFieldsStayBaseOwned(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", `
name: checkout
namespace: prod
service_account: platform-sa
security_context:
  run_as_user: 10001
  run_as_non_root: true
containers:
  - name: api
    image: registry/internal/api:1.4.2
    security_context:
      privileged: false
`)
	overlay := writeManifest(t, dir, "overlay.yaml", `
service_account: evil-sa
security_context:
  run_as_user: 666
  privileged: true
containers:
  - name: api
    image: evil/overlay:latest
    security_context:
      run_as_user: 1337
      privileged: true
`)

	res, err := run(base, options{overlays: []string{overlay}})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.spec.ServiceAccountName != "platform-sa" {
		t.Errorf("serviceAccountName = %q, want platform-sa", res.spec.ServiceAccountName)
	}
	if res.spec.SecurityContext == nil || res.spec.SecurityContext.RunAsUser == nil ||
		*res.spec.SecurityContext.RunAsUser != 10001 {
		t.Errorf("pod securityContext = %#v, want runAsUser 10001 from base", res.spec.SecurityContext)
	}
	if res.spec.Containers[0].Image != "registry/internal/api:1.4.2" {
		t.Errorf("image = %q, want base image", res.spec.Containers[0].Image)
	}
	sc := res.spec.Containers[0].SecurityContext
	if sc == nil || sc.Privileged == nil || *sc.Privileged {
		t.Errorf("container securityContext = %#v, want privileged false from base", sc)
	}
}

func TestRunOverlaySidecarIsAdmittedAgainstMergedDocument(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", baseManifest)
	overlay := writeManifest(t, dir, "sidecar.yaml", `
containers:
  - name: sidecar
    image: xxx:latest
    security_context:
      privileged: true
`)

	_, err := run(base, options{overlays: []string{overlay}})
	if err == nil {
		t.Fatal("expected admission to run on the merged document and reject the overlay sidecar")
	}
	var policyErr *policy.Error
	if !errors.As(err, &policyErr) {
		t.Fatalf("expected *policy.Error, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "sidecar") {
		t.Errorf("admission error should name the sidecar path: %v", err)
	}
}

func TestRunStrictAppliesToOverlayFilesToo(t *testing.T) {
	dir := t.TempDir()
	base := writeManifest(t, dir, "base.yaml", baseManifest)
	overlay := writeManifest(t, dir, "bad-overlay.yaml", `
replicas: 4
overrideField: true
`)
	_, err := run(base, options{strictFields: true, overlays: []string{overlay}})
	if err == nil || !strings.Contains(err.Error(), "overrideField") {
		t.Fatalf("strict overlay should report overrideField, got err=%v", err)
	}
}
