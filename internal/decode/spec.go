package decode

import (
	"fmt"

	"yamlgrit/internal/spec"
	"yamlgrit/internal/tree"
	"yamlgrit/internal/value"
)

// DecodeSpec builds a WorkloadSpec from a decoded manifest tree. The tree must
// already have normalized keys.
func DecodeSpec(root *tree.Node) (*spec.WorkloadSpec, error) {
	if root == nil || root.Kind != tree.Map {
		return nil, fmt.Errorf("yamlgrit: ServiceManifest must be a mapping")
	}
	out := &spec.WorkloadSpec{}
	var err error
	if out.Name, err = stringField(root, "name"); err != nil {
		return nil, err
	}
	if out.Namespace, err = stringField(root, "namespace"); err != nil {
		return nil, err
	}
	out.ServiceAccountName, err = serviceAccount(root)
	if err != nil {
		return nil, err
	}
	if out.Replicas, err = intField(root, "replicas"); err != nil {
		return nil, err
	}
	if out.Labels, err = stringMapField(root, "labels"); err != nil {
		return nil, err
	}
	if out.Annotations, err = stringMapField(root, "annotations"); err != nil {
		return nil, err
	}
	if out.SecurityContext, err = securityContext(root, "security-context"); err != nil {
		return nil, err
	}
	if out.Containers, err = decodeContainers(root); err != nil {
		return nil, err
	}
	return out, nil
}

func decodeContainers(root *tree.Node) ([]spec.Container, error) {
	n, ok := root.Get("containers")
	if !ok || n == nil {
		return nil, nil
	}
	if n.Kind != tree.Seq {
		return nil, fmt.Errorf("yamlgrit: containers must be a sequence")
	}
	out := make([]spec.Container, 0, len(n.Items))
	for i, item := range n.Items {
		if item.Kind != tree.Map {
			return nil, fmt.Errorf("yamlgrit: containers[%d] must be a mapping", i)
		}
		c := spec.Container{}
		var err error
		if c.Name, err = stringField(item, "name"); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		if c.Image, err = stringField(item, "image"); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		if c.Command, err = stringListField(item, "command"); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		if c.Args, err = stringListField(item, "args"); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		if c.Env, err = stringMapField(item, "env"); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		if c.Ports, err = decodePorts(item); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		if c.Resources, err = decodeResources(item); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		if c.SecurityContext, err = securityContext(item, "security-context"); err != nil {
			return nil, fmt.Errorf("yamlgrit: containers[%d]: %w", i, err)
		}
		out = append(out, c)
	}
	return out, nil
}

func decodePorts(container *tree.Node) ([]spec.Port, error) {
	n, ok := container.Get("ports")
	if !ok || n == nil {
		return nil, nil
	}
	if n.Kind != tree.Seq {
		return nil, fmt.Errorf("ports must be a sequence")
	}
	out := make([]spec.Port, 0, len(n.Items))
	for i, item := range n.Items {
		if item.Kind != tree.Map {
			return nil, fmt.Errorf("ports[%d] must be a mapping", i)
		}
		var p spec.Port
		var err error
		if p.Name, err = stringField(item, "name"); err != nil {
			return nil, err
		}
		if p.Port, err = intField(item, "port"); err != nil {
			return nil, err
		}
		if p.Protocol, err = stringField(item, "protocol"); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func decodeResources(container *tree.Node) (spec.Resources, error) {
	var r spec.Resources
	n, ok := container.Get("resources")
	if !ok || n == nil {
		return r, nil
	}
	if n.Kind != tree.Map {
		return r, fmt.Errorf("resources must be a mapping")
	}
	var err error
	if r.CPURequest, err = stringField(n, "cpu-request"); err != nil {
		return r, err
	}
	if r.CPULimit, err = stringField(n, "cpu-limit"); err != nil {
		return r, err
	}
	if r.MemoryRequest, err = stringField(n, "memory-request"); err != nil {
		return r, err
	}
	if r.MemoryLimit, err = stringField(n, "memory-limit"); err != nil {
		return r, err
	}
	return r, nil
}

func securityContext(parent *tree.Node, key string) (*spec.SecurityContext, error) {
	n, ok := parent.Get(key)
	if !ok || n == nil {
		return nil, nil
	}
	if n.Kind != tree.Map {
		return nil, fmt.Errorf("%s must be a mapping", key)
	}
	sc := &spec.SecurityContext{}
	var err error
	if sc.RunAsUser, err = int64PtrField(n, "run-as-user"); err != nil {
		return nil, err
	}
	if sc.RunAsNonRoot, err = boolPtrField(n, "run-as-non-root"); err != nil {
		return nil, err
	}
	if sc.ReadOnlyRootFilesystem, err = boolPtrField(n, "read-only-root-filesystem"); err != nil {
		return nil, err
	}
	if sc.Privileged, err = boolPtrField(n, "privileged"); err != nil {
		return nil, err
	}
	if sc.AllowPrivilegeEscalation, err = boolPtrField(n, "allow-privilege-escalation"); err != nil {
		return nil, err
	}
	return sc, nil
}

func serviceAccount(root *tree.Node) (string, error) {
	if n, ok := root.Get("service-account"); ok && n != nil {
		s, ok := value.String(n.Value)
		if !ok {
			return "", fmt.Errorf("yamlgrit: service-account must be a scalar")
		}
		return s, nil
	}
	return stringField(root, "serviceaccountname")
}

func stringField(n *tree.Node, key string) (string, error) {
	v, ok := n.Get(key)
	if !ok || v == nil || v.Kind != tree.Scalar || v.Value == nil {
		return "", nil
	}
	s, ok := value.String(v.Value)
	if !ok {
		return "", fmt.Errorf("yamlgrit: %s must be a scalar", key)
	}
	return s, nil
}

func intField(n *tree.Node, key string) (int, error) {
	v, ok := n.Get(key)
	if !ok || v == nil || v.Kind != tree.Scalar || v.Value == nil {
		return 0, nil
	}
	i, ok := value.Int(v.Value)
	if !ok {
		return 0, fmt.Errorf("yamlgrit: %s must be an integer", key)
	}
	return i, nil
}

func int64PtrField(n *tree.Node, key string) (*int64, error) {
	v, ok := n.Get(key)
	if !ok || v == nil || v.Kind != tree.Scalar || v.Value == nil {
		return nil, nil
	}
	i, ok := value.Int(v.Value)
	if !ok {
		return nil, fmt.Errorf("yamlgrit: %s must be an integer", key)
	}
	x := int64(i)
	return &x, nil
}

func boolPtrField(n *tree.Node, key string) (*bool, error) {
	v, ok := n.Get(key)
	if !ok || v == nil || v.Kind != tree.Scalar || v.Value == nil {
		return nil, nil
	}
	b, ok := value.Bool(v.Value)
	if !ok {
		return nil, fmt.Errorf("yamlgrit: %s must be a boolean", key)
	}
	return &b, nil
}

func stringMapField(n *tree.Node, key string) (map[string]string, error) {
	v, ok := n.Get(key)
	if !ok || v == nil {
		return nil, nil
	}
	if v.Kind != tree.Map {
		return nil, fmt.Errorf("yamlgrit: %s must be a mapping", key)
	}
	out := make(map[string]string, len(v.Pairs))
	for _, p := range v.Pairs {
		s, ok := value.String(tree.ToAny(p.Value))
		if !ok {
			return nil, fmt.Errorf("yamlgrit: %s.%s must be a scalar", key, p.Key)
		}
		out[p.Key] = s
	}
	return out, nil
}

func stringListField(n *tree.Node, key string) ([]string, error) {
	v, ok := n.Get(key)
	if !ok || v == nil {
		return nil, nil
	}
	if v.Kind != tree.Seq {
		return nil, fmt.Errorf("yamlgrit: %s must be a sequence", key)
	}
	out := make([]string, 0, len(v.Items))
	for i, item := range v.Items {
		s, ok := value.String(tree.ToAny(item))
		if !ok {
			return nil, fmt.Errorf("yamlgrit: %s[%d] must be a scalar", key, i)
		}
		out = append(out, s)
	}
	return out, nil
}
