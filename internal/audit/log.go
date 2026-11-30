package audit

import (
	"sync"
	"time"
)

// Entry is one audit line, as described in docs/audit.md §5.2.
type Entry struct {
	Tenant string
	Env    string
	ID     string
	Reason string
	ReqID  string
	Time   time.Time
	Detail string
}

// Log is an append-only in-memory audit sink.
type Log struct {
	mu      sync.Mutex
	entries []Entry
}

// New returns an empty audit log.
func New() *Log {
	return &Log{}
}

// Record appends one entry to the log. detail carries free-form context
// supplied by the caller and is stored alongside the entry.
func (l *Log) Record(tenant, env, id, reason, reqID string, now time.Time, detail string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, Entry{
		Tenant: tenant,
		Env:    env,
		ID:     id,
		Reason: reason,
		ReqID:  reqID,
		Time:   now,
		Detail: detail,
	})
}

// Entries returns a copy of the recorded entries.
func (l *Log) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Entry, len(l.entries))
	copy(out, l.entries)
	return out
}
