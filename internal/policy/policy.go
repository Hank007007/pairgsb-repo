// Package policy implements the release platform admission checks.
package policy

import (
	"fmt"
	"strings"

	"yamlgrit/internal/normalize"
	"yamlgrit/internal/spec"
)

// Violation is one rejected condition of a workload.
type Violation struct {
	// Field is the spec path that triggered the violation.
	Field string
	// Message describes why the field is unacceptable.
	Message string
}

func (v Violation) String() string { return v.Field + ": " + v.Message }

// Error lists every violation found during a check.
type Error struct {
	Violations []Violation
}

func (e *Error) Error() string {
	parts := make([]string, len(e.Violations))
	for i, v := range e.Violations {
		parts[i] = v.String()
	}
	return "yamlgrit: admission rejected: " + strings.Join(parts, "; ")
}

// Check runs every admission rule against s.
func Check(s *spec.WorkloadSpec) error {
	var violations []Violation
	violations = append(violations, checkPodSecurity(s)...)
	violations = append(violations, checkContainers(s)...)
	if len(violations) > 0 {
		return &Error{Violations: violations}
	}
	return nil
}

func checkPodSecurity(s *spec.WorkloadSpec) []Violation {
	var out []Violation
	if s.SecurityContext != nil {
		if s.SecurityContext.Privileged != nil && *s.SecurityContext.Privileged {
			out = append(out, Violation{"securityContext.privileged", "privileged pods are not allowed"})
		}
		if s.SecurityContext.RunAsNonRoot != nil && !*s.SecurityContext.RunAsNonRoot {
			out = append(out, Violation{"securityContext.runAsNonRoot", "containers must run as non-root"})
		}
	}
	return out
}

func checkContainers(s *spec.WorkloadSpec) []Violation {
	var out []Violation
	for i, c := range s.Containers {
		field := func(name string) string {
			return fmt.Sprintf("containers[%d](%s).%s", i, c.Name, name)
		}
		if strings.TrimSpace(c.Image) == "" {
			out = append(out, Violation{field("image"), "image is required"})
		}
		if normalized := normalize.Scalar(c.Image); strings.Contains(normalized, ":latest") {
			out = append(out, Violation{field("image"), "mutable tag :latest is not allowed"})
		}
		if c.SecurityContext != nil {
			if c.SecurityContext.Privileged != nil && *c.SecurityContext.Privileged {
				out = append(out, Violation{field("securityContext.privileged"), "privileged containers are not allowed"})
			}
			if c.SecurityContext.AllowPrivilegeEscalation != nil && *c.SecurityContext.AllowPrivilegeEscalation {
				out = append(out, Violation{field("securityContext.allowPrivilegeEscalation"), "privilege escalation is not allowed"})
			}
			if c.SecurityContext.RunAsNonRoot != nil && !*c.SecurityContext.RunAsNonRoot {
				out = append(out, Violation{field("securityContext.runAsNonRoot"), "containers must run as non-root"})
			}
			if c.SecurityContext.ReadOnlyRootFilesystem != nil && !*c.SecurityContext.ReadOnlyRootFilesystem {
				out = append(out, Violation{field("securityContext.readOnlyRootFilesystem"), "root filesystem must be read-only"})
			}
		}
	}
	return out
}
