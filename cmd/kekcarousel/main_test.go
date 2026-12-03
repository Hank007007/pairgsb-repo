package main

import (
	"testing"
)

func TestSeedKeyDeterministicAndVersioned(t *testing.T) {
	a := seedKey("local/v1")
	b := seedKey("local/v1")
	c := seedKey("local/v2")

	if len(a) != seedLength {
		t.Fatalf("key length = %d, want %d", len(a), seedLength)
	}
	if string(a) != string(b) {
		t.Fatal("same seed produced different keys")
	}
	if string(a) == string(c) {
		t.Fatal("different versions produced the same key")
	}
}

func TestBuildRingStates(t *testing.T) {
	ring := buildRing(2, []int{1}, "local")

	active, ok := ring.Active()
	if !ok || active != 2 {
		t.Fatalf("active = %d (%v), want 2", active, ok)
	}
	st, err := ring.State(1)
	if err != nil {
		t.Fatalf("state 1: %v", err)
	}
	if st != 1 {
		t.Fatalf("state of v1 = %v, want retired", st)
	}
}

func TestParseVersions(t *testing.T) {
	got, err := parseVersions("1, 2 ,3")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("versions = %v", got)
	}

	empty, err := parseVersions("")
	if err != nil {
		t.Fatalf("parse empty: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty parsed to %v", empty)
	}
}

func TestParseActive(t *testing.T) {
	v, err := parseActive("4")
	if err != nil {
		t.Fatalf("parse active: %v", err)
	}
	if v != 4 {
		t.Fatalf("active = %d, want 4", v)
	}

	if _, err := parseActive("nope"); err == nil {
		t.Fatal("bad active value parsed without error")
	}
}
