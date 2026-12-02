package decode

import (
	"reflect"
	"testing"

	"yamlgrit/internal/tree"
)

func mustLoad(t *testing.T, src string) map[string]any {
	t.Helper()
	loader := NewLoader(LoaderOptions{})
	root, err := loader.Load([]byte(src))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return toAnyMap(t, root)
}

func TestExpandScalars(t *testing.T) {
	got := mustLoad(t, `
name: checkout
replicas: 3
ratio: 0.5
enabled: true
quoted: "false"
empty:
`)
	want := map[string]any{
		"name":     "checkout",
		"replicas": 3,
		"ratio":    0.5,
		"enabled":  true,
		"quoted":   "false",
		"empty":    nil,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestExpandNested(t *testing.T) {
	got := mustLoad(t, `
name: checkout
labels:
  team: payments
containers:
  - name: api
    image: registry/api:1.0
    ports:
      - name: http
        port: 8080
`)
	containers, ok := got["containers"].([]any)
	if !ok || len(containers) != 1 {
		t.Fatalf("containers = %#v", got["containers"])
	}
	c := containers[0].(map[string]any)
	if c["image"] != "registry/api:1.0" {
		t.Errorf("image = %#v", c["image"])
	}
	ports := c["ports"].([]any)
	p := ports[0].(map[string]any)
	if p["port"] != 8080 {
		t.Errorf("port = %#v", p["port"])
	}
}

func TestExpandAliasCopiesMapping(t *testing.T) {
	got := mustLoad(t, `
defaults: &defaults
  timeout: 30
  retries: 3
primary:
  <<: *defaults
  timeout: 60
`)
	primary := got["primary"].(map[string]any)
	if primary["timeout"] != 60 {
		t.Errorf("primary.timeout = %#v, want 60", primary["timeout"])
	}
	if primary["retries"] != 3 {
		t.Errorf("primary.retries = %#v, want 3", primary["retries"])
	}
	if _, ok := primary["<<"]; ok {
		t.Error("merge key was not resolved")
	}
}

func TestExpandAliasCopiesSequence(t *testing.T) {
	got := mustLoad(t, `
ports: &ports
  - 8080
  - 8443
service:
  ports: *ports
`)
	service := got["service"].(map[string]any)
	ports := service["ports"].([]any)
	if len(ports) != 2 || ports[1] != 8443 {
		t.Fatalf("service.ports = %#v", ports)
	}
}

func TestExpandMergeSequenceOfMappings(t *testing.T) {
	got := mustLoad(t, `
first: &first
  a: 1
  b: 2
second: &second
  b: 3
  c: 4
merged:
  <<: [*first, *second]
  c: 9
`)
	merged := got["merged"].(map[string]any)
	if merged["a"] != 1 || merged["b"] != 2 || merged["c"] != 9 {
		t.Fatalf("merged = %#v", merged)
	}
}

func TestLoaderNormalizesKeys(t *testing.T) {
	loader := NewLoader(LoaderOptions{})
	root, err := loader.Load([]byte("image_digest: sha256:abc\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, ok := root.Get("image-digest"); !ok {
		t.Fatal("key was not normalized")
	}
}

func TestDecodeSpec(t *testing.T) {
	loader := NewLoader(LoaderOptions{})
	root, err := loader.Load([]byte(`
name: checkout
namespace: prod
service_account: checkout-sa
replicas: "3"
labels:
  team: payments
security_context:
  run_as_user: 10001
  run_as_non_root: true
containers:
  - name: api
    image: registry/api:1.0
    command: ["/app/server"]
    env:
      LOG_LEVEL: info
    ports:
      - name: http
        port: 8080
        protocol: TCP
    resources:
      cpu_request: 250m
      memory_limit: 512Mi
    security_context:
      privileged: false
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	s, err := DecodeSpec(root)
	if err != nil {
		t.Fatalf("DecodeSpec: %v", err)
	}
	if s.Name != "checkout" || s.Namespace != "prod" || s.ServiceAccountName != "checkout-sa" {
		t.Errorf("identity = %q/%q/%q", s.Namespace, s.Name, s.ServiceAccountName)
	}
	if s.Replicas != 3 {
		t.Errorf("replicas = %d", s.Replicas)
	}
	if s.Labels["team"] != "payments" {
		t.Errorf("labels = %#v", s.Labels)
	}
	if s.SecurityContext == nil || s.SecurityContext.RunAsUser == nil || *s.SecurityContext.RunAsUser != 10001 {
		t.Errorf("pod security context = %#v", s.SecurityContext)
	}
	if len(s.Containers) != 1 {
		t.Fatalf("containers = %d", len(s.Containers))
	}
	c := s.Containers[0]
	if c.Image != "registry/api:1.0" || len(c.Command) != 1 || c.Command[0] != "/app/server" {
		t.Errorf("container = %#v", c)
	}
	if c.Env["log-level"] != "info" {
		t.Errorf("env = %#v", c.Env)
	}
	if len(c.Ports) != 1 || c.Ports[0].Port != 8080 {
		t.Errorf("ports = %#v", c.Ports)
	}
	if c.Resources.CPURequest != "250m" || c.Resources.MemoryLimit != "512Mi" {
		t.Errorf("resources = %#v", c.Resources)
	}
	if c.SecurityContext == nil || c.SecurityContext.Privileged == nil || *c.SecurityContext.Privileged {
		t.Errorf("container security context = %#v", c.SecurityContext)
	}
}

func TestDecodeSpecRejectsWrongShape(t *testing.T) {
	loader := NewLoader(LoaderOptions{})
	root, err := loader.Load([]byte("name: checkout\ncontainers: not-a-list\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := DecodeSpec(root); err == nil {
		t.Fatal("expected an error for a non-sequence containers field")
	}
}

func TestCheckUnknownFieldsNonStrict(t *testing.T) {
	loader := NewLoader(LoaderOptions{})
	root, err := loader.Load([]byte("name: checkout\nhostNetwork: true\ncontainers:\n  - name: api\n    hostPID: true\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := CheckUnknownFields(root, ServiceManifestSchema, false); err != nil {
		t.Fatalf("non-strict check rejected: %v", err)
	}
}

func toAnyMap(t *testing.T, root *tree.Node) map[string]any {
	t.Helper()
	m, ok := tree.ToAny(root).(map[string]any)
	if !ok {
		t.Fatalf("root is not a mapping: %T", tree.ToAny(root))
	}
	return m
}
