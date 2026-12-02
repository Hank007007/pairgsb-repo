package normalize

import (
	"testing"

	"yamlgrit/internal/tree"
)

func TestKeyCanonicalForm(t *testing.T) {
	cases := map[string]string{
		"image":           "image",
		"Image":           "image",
		"  name  ":        "name",
		"image_digest":    "image-digest",
		"image-digest":    "image-digest",
		"image__digest":   "image-digest",
		"service_account": "service-account",
		"SERVICE-ACCOUNT": "service-account",
		"runAsNonRoot":    "runasnonroot",
		"cpu_request":     "cpu-request",
		"-leading":        "-leading",
	}
	for in, want := range cases {
		if got := Key(in); got != want {
			t.Errorf("Key(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestScalarCanonicalForm(t *testing.T) {
	cases := map[string]string{
		"  Debug  ":    "debug",
		"'prod'":       "prod",
		`"Prod"`:       "prod",
		"two   spaces": "two spaces",
	}
	for in, want := range cases {
		if got := Scalar(in); got != want {
			t.Errorf("Scalar(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeKeysRewritesNestedKeys(t *testing.T) {
	root := tree.NewMap()
	root.Set("image_digest", tree.NewScalar("sha256:abc"), false)
	labels := tree.NewMap()
	labels.Set("Team_Name", tree.NewScalar("payments"), false)
	root.Set("labels", labels, false)

	got, err := NormalizeKeys(root)
	if err != nil {
		t.Fatalf("NormalizeKeys: %v", err)
	}
	if _, ok := got.Get("image-digest"); !ok {
		t.Error("top-level key was not normalized")
	}
	normalizedLabels, _ := got.Get("labels")
	if _, ok := normalizedLabels.Get("team-name"); !ok {
		t.Error("nested key was not normalized")
	}
}

func TestNormalizeKeysRejectsRepeatedKey(t *testing.T) {
	root := tree.NewMap()
	root.Set("name", tree.NewScalar("a"), false)
	root.Set("name", tree.NewScalar("b"), false)
	if _, err := NormalizeKeys(root); err == nil {
		t.Fatal("expected an error for a repeated key")
	}
}

func TestNormalizeKeysPreservesOrder(t *testing.T) {
	root := tree.NewMap()
	root.Set("namespace", tree.NewScalar("prod"), false)
	root.Set("name", tree.NewScalar("checkout"), false)
	root.Set("replicas", tree.NewScalar(1), false)

	got, err := NormalizeKeys(root)
	if err != nil {
		t.Fatalf("NormalizeKeys: %v", err)
	}
	want := []string{"namespace", "name", "replicas"}
	for i, k := range got.Keys() {
		if k != want[i] {
			t.Fatalf("key order = %v, want %v", got.Keys(), want)
		}
	}
}
