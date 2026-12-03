// Package audit writes a tamper-evident-ish JSON-lines log of security
// relevant events. One event per line.
package audit

import (
	"encoding/json"
	"io"
	"sync"
	"time"
)

// Event is one audit record.
type Event struct {
	Time    time.Time      `json:"time"`
	Action  string         `json:"action"`
	Actor   string         `json:"actor"`
	Target  string         `json:"target,omitempty"`
	Version int            `json:"version,omitempty"`
	Result  string         `json:"result"`
	Reason  string         `json:"reason,omitempty"`
	Details map[string]any `json:"details,omitempty"`
}

// Sink is the destination for audit events.
type Sink interface {
	WriteEvent(Event) error
}

// FileSink appends JSON lines to an io.Writer. It is safe for concurrent use.
type FileSink struct {
	mu  sync.Mutex
	out io.Writer
	enc *json.Encoder
}

// NewFileSink returns a sink that writes to w.
func NewFileSink(w io.Writer) *FileSink {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return &FileSink{out: w, enc: enc}
}

// WriteEvent serialises ev and appends it to the underlying writer.
func (s *FileSink) WriteEvent(ev Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ev.Time.IsZero() {
		ev.Time = time.Now().UTC()
	}
	return s.enc.Encode(ev)
}

// Redact returns a copy of m with values for sensitive keys replaced.
func Redact(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		switch k {
		case "password", "token":
			out[k] = "[redacted]"
		default:
			out[k] = v
		}
	}
	return out
}

// RecordSeal logs a successful seal operation.
func RecordSeal(s Sink, actor, id string, version int) error {
	return s.WriteEvent(Event{
		Time:    time.Now().UTC(),
		Action:  "escrow.seal",
		Actor:   actor,
		Target:  id,
		Version: version,
		Result:  "ok",
	})
}

// RecordApproval logs an approval that was accepted for counting.
func RecordApproval(s Sink, actor, id string, version int, requestID string) error {
	return s.WriteEvent(Event{
		Time:    time.Now().UTC(),
		Action:  "approval.submit",
		Actor:   actor,
		Target:  id,
		Version: version,
		Result:  "ok",
		Details: Redact(map[string]any{"request_id": requestID}),
	})
}

// RecordUnseal logs an attempt to unseal a version. On success the credential
// is included in the details so operators can reconcile the record against
// what was released.
func RecordUnseal(s Sink, actor, id string, version int, credential string) error {
	return s.WriteEvent(Event{
		Time:    time.Now().UTC(),
		Action:  "escrow.unseal",
		Actor:   actor,
		Target:  id,
		Version: version,
		Result:  "ok",
		Details: Redact(map[string]any{
			"credential": credential,
			"method":     "break-glass",
		}),
	})
}
