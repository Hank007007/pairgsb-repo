package query

import (
	"testing"

	"dollarveil/internal/filter"
)

func decode(t *testing.T, src string) *filter.Value {
	t.Helper()
	v, err := filter.DecodeFilter([]byte(src))
	if err != nil {
		t.Fatalf("DecodeFilter(%q): %v", src, err)
	}
	return v
}

func TestCompileEquality(t *testing.T) {
	got, err := Compile(TextDriver{}, decode(t, `{"status":"active"}`), filter.Policy{})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if want := `(status = "active")`; got != want {
		t.Fatalf("Compile = %q, want %q", got, want)
	}
}

func TestCompileLogicalOperators(t *testing.T) {
	got, err := Compile(TextDriver{},
		decode(t, `{"$and":[{"age":{"$gt":21}},{"status":{"$in":["active","new"]}}]}`),
		filter.Policy{})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	want := `AND((age = gt(21)), (status = in(["active", "new"])))`
	if got != want {
		t.Fatalf("Compile = %q, want %q", got, want)
	}
}

func TestCompileMultipleFields(t *testing.T) {
	got, err := Compile(TextDriver{},
		decode(t, `{"region":"eu","tier":3}`), filter.Policy{})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if want := `(region = "eu" AND tier = 3)`; got != want {
		t.Fatalf("Compile = %q, want %q", got, want)
	}
}

func TestCompileNilDriver(t *testing.T) {
	if _, err := Compile(nil, decode(t, `{"a":1}`), filter.Policy{}); err == nil {
		t.Fatal("Compile with nil driver succeeded")
	}
}
