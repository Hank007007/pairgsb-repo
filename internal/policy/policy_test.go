package policy

import (
	"strings"
	"testing"

	"yamlgrit/internal/spec"
)

func boolPtr(v bool) *bool { return &v }

func accepted(s *spec.WorkloadSpec) *spec.WorkloadSpec {
	c := spec.Container{
		Name:  "api",
		Image: "registry/api:1.0",
	}
	c.SecurityContext = &spec.SecurityContext{
		Privileged:               boolPtr(false),
		AllowPrivilegeEscalation: boolPtr(false),
		RunAsNonRoot:             boolPtr(true),
		ReadOnlyRootFilesystem:   boolPtr(true),
	}
	s.Containers = []spec.Container{c}
	return s
}

func TestCheckAcceptsCompliantWorkload(t *testing.T) {
	s := accepted(&spec.WorkloadSpec{
		Name:            "checkout",
		SecurityContext: &spec.SecurityContext{RunAsNonRoot: boolPtr(true)},
	})
	if err := Check(s); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestCheckRejectsPrivilegedPod(t *testing.T) {
	s := accepted(&spec.WorkloadSpec{
		SecurityContext: &spec.SecurityContext{Privileged: boolPtr(true)},
	})
	err := Check(s)
	if err == nil {
		t.Fatal("expected a violation")
	}
	if !strings.Contains(err.Error(), "securityContext.privileged") {
		t.Errorf("error = %v", err)
	}
}

func TestCheckRejectsLatestTag(t *testing.T) {
	s := accepted(&spec.WorkloadSpec{})
	s.Containers[0].Image = "registry/api:latest"
	err := Check(s)
	if err == nil || !strings.Contains(err.Error(), ":latest") {
		t.Fatalf("error = %v", err)
	}
}

func TestCheckRejectsMissingImage(t *testing.T) {
	s := accepted(&spec.WorkloadSpec{})
	s.Containers[0].Image = ""
	err := Check(s)
	if err == nil || !strings.Contains(err.Error(), "image is required") {
		t.Fatalf("error = %v", err)
	}
}

func TestCheckRejectsPrivilegeEscalation(t *testing.T) {
	s := accepted(&spec.WorkloadSpec{})
	s.Containers[0].SecurityContext.AllowPrivilegeEscalation = boolPtr(true)
	err := Check(s)
	if err == nil || !strings.Contains(err.Error(), "allowPrivilegeEscalation") {
		t.Fatalf("error = %v", err)
	}
}

func TestCheckReportsEveryViolation(t *testing.T) {
	s := accepted(&spec.WorkloadSpec{
		SecurityContext: &spec.SecurityContext{Privileged: boolPtr(true), RunAsNonRoot: boolPtr(false)},
	})
	s.Containers[0].Image = ""
	s.Containers[0].SecurityContext.Privileged = boolPtr(true)

	err := Check(s)
	if err == nil {
		t.Fatal("expected violations")
	}
	policyErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type = %T", err)
	}
	if len(policyErr.Violations) < 3 {
		t.Fatalf("violations = %d, want at least 3", len(policyErr.Violations))
	}
}
