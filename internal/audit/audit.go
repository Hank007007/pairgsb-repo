// Package audit writes one line per authorization decision.
package audit

import (
	"encoding/json"
	"io"
	"sync"
	"time"
)

// Entry is the public shape of one audit line.
type Entry struct {
	Time            time.Time
	Principal       string
	Action          string
	Resource        string
	Allowed         bool
	MatchedPolicyID string
	Cached          bool
	Source          string
	ContextKeys     []string
}

type wireEntry struct {
	Time            string   `json:"time"`
	Principal       string   `json:"principal"`
	Action          string   `json:"action"`
	Resource        string   `json:"resource"`
	Allowed         bool     `json:"allowed"`
	MatchedPolicyID string   `json:"matched_policy_id"`
	Cached          bool     `json:"cached"`
	Source          string   `json:"source"`
	ContextKeys     []string `json:"context_keys,omitempty"`
}

// Writer emits audit entries as JSON lines.
type Writer struct {
	mu  sync.Mutex
	out io.Writer
}

// NewWriter returns a Writer that appends to out.
func NewWriter(out io.Writer) *Writer {
	return &Writer{out: out}
}

// Write emits e. Errors are swallowed: auditing never changes a decision.
func (w *Writer) Write(e Entry) {
	if w == nil || w.out == nil {
		return
	}
	ts := e.Time
	if ts.IsZero() {
		ts = time.Now()
	}
	line, err := json.Marshal(wireEntry{
		Time:            ts.UTC().Format(time.RFC3339),
		Principal:       e.Principal,
		Action:          e.Action,
		Resource:        e.Resource,
		Allowed:         e.Allowed,
		MatchedPolicyID: e.MatchedPolicyID,
		Cached:          e.Cached,
		Source:          e.Source,
		ContextKeys:     e.ContextKeys,
	})
	if err != nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	_, _ = w.out.Write(append(line, '\n'))
}
