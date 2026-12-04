package bus

import (
	"sync"
)

// Dedup is a fixed-size sliding window of recently seen event keys.
//
// When the window is full the oldest key is evicted.
type Dedup struct {
	mu       sync.Mutex
	capacity int
	order    []string
	members  map[string]struct{}
}

// NewDedup returns a window holding at most capacity keys. A capacity of
// zero or less selects a default of 1024 entries.
func NewDedup(capacity int) *Dedup {
	if capacity <= 0 {
		capacity = 1024
	}
	return &Dedup{
		capacity: capacity,
		members:  make(map[string]struct{}, capacity),
	}
}

// Cap reports the window capacity.
func (d *Dedup) Cap() int { return d.capacity }

// Len reports how many keys the window currently holds.
func (d *Dedup) Len() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.order)
}

// EnvelopeRef is the subset of an envelope the dedup window consumes.
type EnvelopeRef struct {
	ID     string
	Kind   string
	Raw    []byte
	Digest string
}

// Seen records the envelope in the window and reports whether it was already
// present. A true return means the caller should drop the envelope.
//
// The window key is the envelope's canonical digest (docs/intake-limits.md
// §2.5), never the upstream business id: the same id may carry distinct
// events with different bodies, while equal digests identify the same event.
func (d *Dedup) Seen(env *EnvelopeRef) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	key := env.Digest
	if _, ok := d.members[key]; ok {
		return true
	}
	d.members[key] = struct{}{}
	d.order = append(d.order, key)
	if len(d.order) > d.capacity {
		oldest := d.order[0]
		d.order = d.order[1:]
		delete(d.members, oldest)
	}
	return false
}
