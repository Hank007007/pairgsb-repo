package model

import "testing"

func TestCanonicalizeSortsByLabelName(t *testing.T) {
	in := Labels{
		{Name: "zone", Value: "eu-west"},
		{Name: "tenant", Value: "payments"},
	}
	got := Canonicalize(in)
	if len(got) != 2 {
		t.Fatalf("Canonicalize() returned %d labels, want 2", len(got))
	}
	if got[0].Name != "tenant" || got[1].Name != "zone" {
		t.Fatalf("Canonicalize() order = %q, %q; want tenant, zone", got[0].Name, got[1].Name)
	}
}
