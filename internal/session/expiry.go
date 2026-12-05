package session

import "time"

// The session lifetime policy. See docs/reconcile.md section 4.
const (
	// IdleTimeout is how long a session may go without an admitted request.
	IdleTimeout = 30 * time.Minute
	// AbsoluteTimeout is how long a session may exist at all.
	AbsoluteTimeout = 12 * time.Hour
)

// Expired reports whether s may still be used for a request arriving at now.
//
// A session has two independent deadlines: one measured from the most recent
// activity and one measured from when the session was established. Either one
// elapsing is enough; activity never extends the absolute deadline. See
// docs/reconcile.md section 4.
func Expired(s *Session, now time.Time) bool {
	if s == nil {
		return true
	}
	idleDeadline := s.LastSeenAt.Add(IdleTimeout)
	absoluteDeadline := s.CreatedAt.Add(AbsoluteTimeout)
	return !now.Before(idleDeadline) || !now.Before(absoluteDeadline)
}

// Remaining returns how much longer s is usable from now. It never returns a
// negative duration.
func Remaining(s *Session, now time.Time) time.Duration {
	if s == nil {
		return 0
	}
	idleRemaining := s.LastSeenAt.Add(IdleTimeout).Sub(now)
	absoluteRemaining := s.CreatedAt.Add(AbsoluteTimeout).Sub(now)
	d := idleRemaining
	if absoluteRemaining < d {
		d = absoluteRemaining
	}
	if d < 0 {
		return 0
	}
	return d
}
