package registry_test

import (
	"errors"
	"testing"
	"time"

	"passfence/internal/registry"
)

func TestAdvanceCounterIncreases(t *testing.T) {
	reg := registry.NewMemory()
	if err := reg.Register(&registry.Credential{ID: "c1", SignCount: 5}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := reg.AdvanceCounter("c1", 9); err != nil {
		t.Fatalf("AdvanceCounter: %v", err)
	}
	got, err := reg.GetByID("c1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.SignCount != 9 {
		t.Fatalf("SignCount = %d, want 9", got.SignCount)
	}
}

func TestAdvanceCounterRejectsRegression(t *testing.T) {
	reg := registry.NewMemory()
	if err := reg.Register(&registry.Credential{ID: "c1", SignCount: 5}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := reg.AdvanceCounter("c1", 4); !errors.Is(err, registry.ErrSignCount) {
		t.Fatalf("AdvanceCounter(4) error = %v, want ErrSignCount", err)
	}
}

func TestAdvanceCounterAllowsZero(t *testing.T) {
	reg := registry.NewMemory()
	if err := reg.Register(&registry.Credential{ID: "c1", SignCount: 5}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := reg.AdvanceCounter("c1", 0); err != nil {
		t.Fatalf("AdvanceCounter(0): %v", err)
	}
}

func TestTouchUpdatesLastUsed(t *testing.T) {
	reg := registry.NewMemory()
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	reg.SetClock(func() time.Time { return fixed })
	if err := reg.Register(&registry.Credential{ID: "c1"}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := reg.Touch("c1"); err != nil {
		t.Fatalf("Touch: %v", err)
	}
	got, err := reg.GetByID("c1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if !got.LastUsed.Equal(fixed) {
		t.Fatalf("LastUsed = %v, want %v", got.LastUsed, fixed)
	}
}
