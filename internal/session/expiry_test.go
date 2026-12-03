package session

import (
	"testing"
	"time"
)

func TestExpiredFreshSession(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	s := &Session{ID: "s-1", CreatedAt: now, LastSeenAt: now}

	if Expired(s, now.Add(time.Minute)) {
		t.Fatal("fresh session reported expired")
	}
}

func TestExpiredJustInsideIdleWindow(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	s := &Session{ID: "s-1", CreatedAt: now, LastSeenAt: now}

	if Expired(s, now.Add(IdleTimeout-time.Minute)) {
		t.Fatal("session expired before the idle timeout elapsed")
	}
}

func TestRemainingCountsDownWithActivity(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	s := &Session{ID: "s-1", CreatedAt: now, LastSeenAt: now}

	if got := Remaining(s, now); got != IdleTimeout {
		t.Fatalf("Remaining at creation = %v, want %v", got, IdleTimeout)
	}
	if got := Remaining(s, now.Add(10*time.Minute)); got != IdleTimeout-10*time.Minute {
		t.Fatalf("Remaining after 10m = %v, want %v", got, IdleTimeout-10*time.Minute)
	}
}

func TestExpiredNilSession(t *testing.T) {
	if !Expired(nil, time.Now()) {
		t.Fatal("nil session reported as usable")
	}
}
