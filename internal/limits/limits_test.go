package limits

import (
	"errors"
	"testing"
)

func TestDepthWithinCeiling(t *testing.T) {
	b := NewBudgetWith(4, 0, 0)
	for i := 0; i < 4; i++ {
		if err := b.EnterDepth(); err != nil {
			t.Fatalf("level %d: %v", i+1, err)
		}
	}
	if b.Depth() != 4 {
		t.Fatalf("Depth = %d, want 4", b.Depth())
	}
}

func TestDepthCrossingCeiling(t *testing.T) {
	b := NewBudgetWith(2, 0, 0)
	if err := b.EnterDepth(); err != nil {
		t.Fatalf("level 1: %v", err)
	}
	if err := b.EnterDepth(); err != nil {
		t.Fatalf("level 2: %v", err)
	}
	if err := b.EnterDepth(); !errors.Is(err, ErrDepthExceeded) {
		t.Fatalf("level 3 err = %v, want ErrDepthExceeded", err)
	}
}

func TestDepthUnlimitedWhenUnset(t *testing.T) {
	b := NewBudgetWith(0, 0, 0)
	for i := 0; i < 100; i++ {
		if err := b.EnterDepth(); err != nil {
			t.Fatalf("level %d: %v", i+1, err)
		}
	}
}

func TestLeaveDepth(t *testing.T) {
	b := NewBudgetWith(0, 0, 0)
	_ = b.EnterDepth()
	_ = b.EnterDepth()
	b.LeaveDepth()
	if b.Depth() != 1 {
		t.Fatalf("Depth = %d, want 1", b.Depth())
	}
	b.LeaveDepth()
	b.LeaveDepth()
	if b.Depth() != 0 {
		t.Fatalf("Depth = %d, want 0", b.Depth())
	}
}

func TestConsumeNodeCeiling(t *testing.T) {
	b := NewBudgetWith(0, 3, 0)
	for i := 0; i < 3; i++ {
		if err := b.ConsumeNode(); err != nil {
			t.Fatalf("node %d: %v", i+1, err)
		}
	}
	if err := b.ConsumeNode(); !errors.Is(err, ErrNodesExceeded) {
		t.Fatalf("node 4 err = %v, want ErrNodesExceeded", err)
	}
}

func TestRemaining(t *testing.T) {
	b := NewBudgetWith(0, 5, 0)
	if got := b.Remaining(); got != 5 {
		t.Fatalf("Remaining = %d, want 5", got)
	}
	_ = b.ConsumeNode()
	_ = b.ConsumeNode()
	if got := b.Remaining(); got != 3 {
		t.Fatalf("Remaining = %d, want 3", got)
	}
	unlimited := NewBudget()
	if got := unlimited.Remaining(); got != -1 {
		t.Fatalf("unlimited Remaining = %d, want -1", got)
	}
}

func TestConsumeBodyCeiling(t *testing.T) {
	b := NewBudgetWith(0, 0, 10)
	if err := b.ConsumeBody(10); err != nil {
		t.Fatalf("ConsumeBody(10): %v", err)
	}
	if err := b.ConsumeBody(1); !errors.Is(err, ErrBodyBytesExceeded) {
		t.Fatalf("err = %v, want ErrBodyBytesExceeded", err)
	}
	if b.BodyBytes() != 11 {
		t.Fatalf("BodyBytes = %d, want 11", b.BodyBytes())
	}
}
