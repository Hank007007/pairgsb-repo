// Package clock provides the time source used by mintmount. The agent takes a
// Clock so tests can drive renewal and expiry without sleeping.
package clock

import "time"

// Clock is the subset of the standard library's time handling the agent uses.
type Clock interface {
	Now() time.Time
	NewTicker(d time.Duration) Ticker
}

// Ticker is a clock-driven ticker. Stop releases its resources.
type Ticker interface {
	C() <-chan time.Time
	Stop()
}

// System is the production Clock.
type System struct{}

// Now reports the current wall-clock time.
func (System) Now() time.Time { return time.Now() }

// NewTicker returns a ticker backed by time.Ticker.
func (System) NewTicker(d time.Duration) Ticker {
	return systemTicker{t: time.NewTicker(d)}
}

type systemTicker struct{ t *time.Ticker }

func (s systemTicker) C() <-chan time.Time { return s.t.C }
func (s systemTicker) Stop()               { s.t.Stop() }
