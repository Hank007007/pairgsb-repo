package session

import (
	"testing"
	"time"
)

// The absolute deadline is measured from CreatedAt. A session that stays
// busy past the twelve-hour mark must expire even though its idle window
// never runs out (docs/reconcile.md section 4.3).
func TestExpiredAbsoluteDeadlineFromCreation(t *testing.T) {
	created := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	lastSeen := created.Add(11 * time.Hour) // active until 20:00
	s := &Session{ID: "s-1", CreatedAt: created, LastSeenAt: lastSeen}

	at := created.Add(AbsoluteTimeout + time.Minute) // 21:01, one minute past absolute
	if !Expired(s, at) {
		t.Fatal("session stayed usable past the absolute deadline despite recent activity")
	}
}

// A session just inside the absolute deadline but idle for longer than 30
// minutes is expired by the idle clock alone.
func TestExpiredIdleDeadlineFromLastActivity(t *testing.T) {
	created := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	lastSeen := created.Add(10 * time.Minute)
	s := &Session{ID: "s-1", CreatedAt: created, LastSeenAt: lastSeen}

	at := lastSeen.Add(IdleTimeout + time.Minute)
	if !Expired(s, at) {
		t.Fatal("idle session was not expired by the idle deadline")
	}
}

// Continuous activity inside twelve hours keeps the session alive: neither
// clock has run out.
func TestExpiredActiveSessionInsideAbsoluteWindow(t *testing.T) {
	created := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	lastSeen := created.Add(11*time.Hour + 29*time.Minute)
	s := &Session{ID: "s-1", CreatedAt: created, LastSeenAt: lastSeen}

	at := lastSeen.Add(time.Minute) // 20:30, inside 12h and inside idle window
	if Expired(s, at) {
		t.Fatal("active session inside both windows reported expired")
	}
}

// A request landing exactly on a deadline is expired: the deadlines are
// inclusive upper bounds.
func TestExpiredAtExactDeadline(t *testing.T) {
	created := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	s := &Session{ID: "s-1", CreatedAt: created, LastSeenAt: created}

	if !Expired(s, created.Add(AbsoluteTimeout)) {
		t.Fatal("session on the absolute deadline was not reported expired")
	}
	if !Expired(s, created.Add(IdleTimeout)) {
		t.Fatal("session on the idle deadline was not reported expired")
	}
}
