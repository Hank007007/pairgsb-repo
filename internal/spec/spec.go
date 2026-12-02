// Package spec defines the workload description handed to the scheduler.
package spec

// WorkloadSpec is the final, fully merged description of one workload.
type WorkloadSpec struct {
	Name               string            `json:"name"`
	Namespace          string            `json:"namespace"`
	ServiceAccountName string            `json:"serviceAccountName"`
	Replicas           int               `json:"replicas"`
	Labels             map[string]string `json:"labels,omitempty"`
	Annotations        map[string]string `json:"annotations,omitempty"`
	SecurityContext    *SecurityContext  `json:"securityContext,omitempty"`
	Containers         []Container       `json:"containers"`
}

// Container describes a single container of a workload.
type Container struct {
	Name            string            `json:"name"`
	Image           string            `json:"image"`
	Command         []string          `json:"command,omitempty"`
	Args            []string          `json:"args,omitempty"`
	Env             map[string]string `json:"env,omitempty"`
	Ports           []Port            `json:"ports,omitempty"`
	Resources       Resources         `json:"resources"`
	SecurityContext *SecurityContext  `json:"securityContext,omitempty"`
}

// Port is a container port declaration.
type Port struct {
	Name     string `json:"name,omitempty"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol,omitempty"`
}

// Resources captures the resource requests and limits of a container.
type Resources struct {
	CPURequest    string `json:"cpuRequest,omitempty"`
	CPULimit      string `json:"cpuLimit,omitempty"`
	MemoryRequest string `json:"memoryRequest,omitempty"`
	MemoryLimit   string `json:"memoryLimit,omitempty"`
}

// SecurityContext is the pod or container level security configuration.
type SecurityContext struct {
	RunAsUser                *int64 `json:"runAsUser,omitempty"`
	RunAsNonRoot             *bool  `json:"runAsNonRoot,omitempty"`
	ReadOnlyRootFilesystem   *bool  `json:"readOnlyRootFilesystem,omitempty"`
	Privileged               *bool  `json:"privileged,omitempty"`
	AllowPrivilegeEscalation *bool  `json:"allowPrivilegeEscalation,omitempty"`
}

// Clone returns a deep copy of the spec.
func (s *WorkloadSpec) Clone() *WorkloadSpec {
	if s == nil {
		return nil
	}
	out := *s
	out.Labels = cloneStringMap(s.Labels)
	out.Annotations = cloneStringMap(s.Annotations)
	out.SecurityContext = s.SecurityContext.clone()
	out.Containers = make([]Container, len(s.Containers))
	for i, c := range s.Containers {
		out.Containers[i] = c.Clone()
	}
	return &out
}

// Clone returns a deep copy of the container.
func (c Container) Clone() Container {
	out := c
	out.Command = append([]string(nil), c.Command...)
	out.Args = append([]string(nil), c.Args...)
	out.Env = cloneStringMap(c.Env)
	out.Ports = append([]Port(nil), c.Ports...)
	out.SecurityContext = c.SecurityContext.clone()
	return out
}

func (s *SecurityContext) clone() *SecurityContext {
	if s == nil {
		return nil
	}
	out := *s
	if s.RunAsUser != nil {
		v := *s.RunAsUser
		out.RunAsUser = &v
	}
	out.RunAsNonRoot = cloneBool(s.RunAsNonRoot)
	out.ReadOnlyRootFilesystem = cloneBool(s.ReadOnlyRootFilesystem)
	out.Privileged = cloneBool(s.Privileged)
	out.AllowPrivilegeEscalation = cloneBool(s.AllowPrivilegeEscalation)
	return &out
}

func cloneBool(b *bool) *bool {
	if b == nil {
		return nil
	}
	v := *b
	return &v
}

func cloneStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// ContainerByName returns the container with the given name.
func (s *WorkloadSpec) ContainerByName(name string) (Container, bool) {
	for _, c := range s.Containers {
		if c.Name == name {
			return c, true
		}
	}
	return Container{}, false
}
