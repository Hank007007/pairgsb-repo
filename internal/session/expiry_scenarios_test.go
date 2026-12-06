package session

import (
	"testing"
	"time"
)

// The absolute clock runs from CreatedAt and is not extended by activity:
// a continuously used session still dies twelve hours after login.
func TestAbsoluteTimeoutExpiresActiveSession(t *testing.T) {
	created := scenarioBaseTime()
	s := &Session{ID: "s-abs", CreatedAt: created, LastSeenAt: created}

	now := created.Add(AbsoluteTimeout - time.Minute)
	s.LastSeenAt = now
	if Expired(s, now) {
		t.Fatal("session expired just before the absolute deadline despite activity")
	}

	atDeadline := created.Add(AbsoluteTimeout)
	if !Expired(s, atDeadline) {
		t.Fatal("active session survived past the 12-hour absolute deadline")
	}
}

// The idle clock runs from LastSeenAt and expires a quiet session long before
// the absolute deadline.
func TestIdleTimeoutExpiresQuietSession(t *testing.T) {
	created := scenarioBaseTime()
	s := &Session{ID: "s-idle", CreatedAt: created, LastSeenAt: created}

	now := created.Add(IdleTimeout - time.Minute)
	if Expired(s, now) {
		t.Fatal("quiet session expired before the idle deadline")
	}

	atDeadline := created.Add(IdleTimeout)
	if !Expired(s, atDeadline) {
		t.Fatal("quiet session survived past the 30-minute idle deadline")
	}
}

// Activity refreshes only the idle clock: requests before both deadlines are
// admitted and keep the session alive past where an idle-only session dies.
func TestActivityResetsIdleButNotAbsolute(t *testing.T) {
	created := scenarioBaseTime()
	s := &Session{ID: "s-active", CreatedAt: created, LastSeenAt: created}

	firstActivity := created.Add(20 * time.Minute)
	s.LastSeenAt = firstActivity
	if Expired(s, firstActivity) {
		t.Fatal("session reported expired on an admitted request")
	}

	// More than 30 minutes after creation, but within 30 minutes of the last
	// request: idle deadline moved, absolute deadline did not.
	stillActive := firstActivity.Add(20 * time.Minute)
	if Expired(s, stillActive) {
		t.Fatal("recent activity did not refresh the idle deadline")
	}

	// Twelve hours after creation the absolute deadline still applies even
	// though LastSeenAt has advanced repeatedly.
	later := created.Add(AbsoluteTimeout - time.Minute)
	s.LastSeenAt = later
	if Expired(s, later) {
		t.Fatal("session expired just before absolute deadline with fresh activity")
	}
	if !Expired(s, created.Add(AbsoluteTimeout+time.Minute)) {
		t.Fatal("activity extended the session beyond the absolute deadline")
	}
}

// Remaining is bounded by whichever deadline comes first.
func TestRemainingBoundedByEarlierDeadline(t *testing.T) {
	created := scenarioBaseTime()
	s := &Session{ID: "s-rem", CreatedAt: created, LastSeenAt: created}

	if got := Remaining(s, created); got != IdleTimeout {
		t.Fatalf("Remaining at creation = %v, want %v", got, IdleTimeout)
	}

	// Near the end of life the absolute deadline, not the idle one, binds.
	nearEnd := created.Add(AbsoluteTimeout - 5*time.Minute)
	s.LastSeenAt = nearEnd
	if got := Remaining(s, nearEnd); got != 5*time.Minute {
		t.Fatalf("Remaining near absolute deadline = %v, want 5m0s", got)
	}

	if got := Remaining(s, created.Add(AbsoluteTimeout+time.Minute)); got != 0 {
		t.Fatalf("Remaining after expiry = %v, want 0", got)
	}
}
