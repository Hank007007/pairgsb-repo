// Package store keeps wrapped DEK metadata. It persists blobs and the KEK
// version recorded alongside each blob; it holds no key material itself.
package store

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a DEK id has no record.
var ErrNotFound = errors.New("store: dek record not found")

// Record is one persisted DEK.
type Record struct {
	ID        string
	Blob      []byte
	KekVer    int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Meta is an in-memory metadata store.
type Meta struct {
	mu      sync.RWMutex
	records map[string]*Record
	now     func() time.Time
}

// NewMeta returns an empty store.
func NewMeta() *Meta {
	return &Meta{
		records: make(map[string]*Record),
		now:     time.Now,
	}
}

// Create stores a new record. It returns an error if the id already exists.
func (m *Meta) Create(rec Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.records[rec.ID]; ok {
		return errors.New("store: dek record already exists: " + rec.ID)
	}
	now := m.now()
	rec.CreatedAt = now
	rec.UpdatedAt = now
	rec.Blob = append([]byte(nil), rec.Blob...)
	m.records[rec.ID] = &rec
	return nil
}

// Get returns a copy of the record for id.
func (m *Meta) Get(id string) (Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.records[id]
	if !ok {
		return Record{}, ErrNotFound
	}
	out := *rec
	out.Blob = append([]byte(nil), rec.Blob...)
	return out, nil
}

// Update replaces the wrapped blob and recorded KEK version of an existing
// record. The blob and version move together as required by the rotation spec.
func (m *Meta) Update(id string, blob []byte, kekVer int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.records[id]
	if !ok {
		return ErrNotFound
	}
	rec.Blob = append([]byte(nil), blob...)
	rec.KekVer = kekVer
	rec.UpdatedAt = m.now()
	return nil
}

// List returns every record in ascending id order.
func (m *Meta) List() []Record {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Record, 0, len(m.records))
	for _, rec := range m.records {
		cp := *rec
		cp.Blob = append([]byte(nil), rec.Blob...)
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SetClock replaces the time source. Tests use it to keep timestamps stable.
func (m *Meta) SetClock(now func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = now
}
