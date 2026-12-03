package kekring

import (
	"errors"
	"testing"
)

func TestActiveReportsConfiguredVersion(t *testing.T) {
	r := New()
	r.Add(1, StateRetired, []byte("one"))
	r.Add(2, StateActive, []byte("two"))

	got, ok := r.Active()
	if !ok {
		t.Fatal("expected an active version")
	}
	if got != 2 {
		t.Fatalf("active = %d, want 2", got)
	}
}

func TestResolveReturnsKeyMaterial(t *testing.T) {
	r := New()
	r.Add(7, StateActive, []byte("seven"))

	key, err := r.Resolve(7)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if string(key) != "seven" {
		t.Fatalf("key = %q, want %q", key, "seven")
	}
}

func TestResolveUnknownVersion(t *testing.T) {
	r := New()
	_, err := r.Resolve(42)
	if !errors.Is(err, ErrUnknownVersion) {
		t.Fatalf("err = %v, want ErrUnknownVersion", err)
	}
}

func TestResolveReturnsCopy(t *testing.T) {
	r := New()
	r.Add(1, StateActive, []byte("abc"))

	key, _ := r.Resolve(1)
	key[0] = 'z'

	again, _ := r.Resolve(1)
	if string(again) != "abc" {
		t.Fatalf("ring key mutated through resolve copy: %q", again)
	}
}

func TestStateReportsRetired(t *testing.T) {
	r := New()
	r.Add(1, StateRetired, []byte("one"))

	st, err := r.State(1)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if st != StateRetired {
		t.Fatalf("state = %v, want retired", st)
	}
}

func TestVersionsAscending(t *testing.T) {
	r := New()
	r.Add(3, StateActive, []byte("three"))
	r.Add(1, StateRetired, []byte("one"))
	r.Add(2, StateRetired, []byte("two"))

	got := r.Versions()
	want := []int{1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("versions = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("versions = %v, want %v", got, want)
		}
	}
}

func TestPreviousIsEarlierVersion(t *testing.T) {
	r := New()
	r.Add(1, StateRetired, []byte("one"))
	r.Add(2, StateActive, []byte("two"))

	prev, ok := r.Previous()
	if !ok {
		t.Fatal("expected a previous version")
	}
	if prev != 1 {
		t.Fatalf("previous = %d, want 1", prev)
	}
}

func TestEmptyRingHasNoActive(t *testing.T) {
	r := New()
	if _, ok := r.Active(); ok {
		t.Fatal("empty ring reported an active version")
	}
}
