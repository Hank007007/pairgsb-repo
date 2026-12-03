package broker

import (
	"encoding/json"
	"sync"
	"time"

	"sockcustody/internal/peer"
)

// Event is one recorded authorization outcome.
type Event struct {
	At      time.Time    `json:"at"`
	Session uint64       `json:"session"`
	Action  string       `json:"action"`
	Subject peer.Subject `json:"subject"`
	Allowed bool         `json:"allowed"`
	RuleID  string       `json:"rule,omitempty"`
	Version uint64       `json:"policy_version"`
	Reason  string       `json:"reason,omitempty"`
}

// EventSink receives every recorded event.
type EventSink interface {
	WriteEvent(Event) error
}

// AuditLog records authorization events and fans them out to a sink.
type AuditLog struct {
	mu     sync.Mutex
	sink   EventSink
	events []Event
	limit  int
}

// NewAuditLog returns an audit log that keeps the most recent limit events in
// memory and forwards them to sink when it is non-nil.
func NewAuditLog(sink EventSink, limit int) *AuditLog {
	return &AuditLog{sink: sink, limit: limit}
}

// Record appends ev.
func (a *AuditLog) Record(ev Event) {
	if a == nil {
		return
	}
	if ev.At.IsZero() {
		ev.At = time.Now()
	}
	a.mu.Lock()
	a.events = append(a.events, ev)
	if a.limit > 0 && len(a.events) > a.limit {
		a.events = append([]Event(nil), a.events[len(a.events)-a.limit:]...)
	}
	sink := a.sink
	a.mu.Unlock()
	if sink != nil {
		_ = sink.WriteEvent(ev)
	}
}

// Events returns a copy of the retained events.
func (a *AuditLog) Events() []Event {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]Event(nil), a.events...)
}

// JSONSink writes events to an io.Writer as one JSON object per line.
type JSONSink struct {
	mu sync.Mutex
	w  interface{ Write([]byte) (int, error) }
}

// NewJSONSink wraps w.
func NewJSONSink(w interface{ Write([]byte) (int, error) }) *JSONSink {
	return &JSONSink{w: w}
}

// WriteEvent encodes ev as a single line.
func (s *JSONSink) WriteEvent(ev Event) error {
	data, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err = s.w.Write(data)
	return err
}
