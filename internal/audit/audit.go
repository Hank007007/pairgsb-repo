// Package audit records access decisions made by the bastion.
package audit

import (
	"fmt"
	"io"
	"sync"
	"time"
)

// Event is one audit record.
type Event struct {
	Time    time.Time
	Kind    string
	User    string
	Role    string
	Host    string
	Source  string
	Serial  uint64
	Allowed bool
	Reason  string
	Extra   string
}

// Logger appends audit events to an io.Writer.
type Logger struct {
	mu  sync.Mutex
	out io.Writer
}

// New returns a logger writing to out. A nil writer discards events.
func New(out io.Writer) *Logger {
	return &Logger{out: out}
}

// Record appends one event.
func (l *Logger) Record(ev Event) {
	if l == nil || l.out == nil {
		return
	}
	if ev.Time.IsZero() {
		ev.Time = time.Now()
	}
	decision := "deny"
	if ev.Allowed {
		decision = "allow"
	}
	line := fmt.Sprintf(
		"%s kind=%s decision=%s user=%q role=%q host=%q source=%q serial=%d reason=%q",
		ev.Time.UTC().Format(time.RFC3339), ev.Kind, decision, ev.User, ev.Role, ev.Host, ev.Source, ev.Serial, ev.Reason,
	)
	if ev.Extra != "" {
		line += " detail=" + fmt.Sprintf("%q", ev.Extra)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintln(l.out, line)
}
