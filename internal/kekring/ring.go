// Package kekring holds the versioned key-encryption keys and answers which
// version is active and how a requested version maps to its key material.
package kekring

import (
	"errors"
	"fmt"
	"sort"
)

// ErrUnknownVersion is returned when a version is not present in the ring.
var ErrUnknownVersion = errors.New("kekring: unknown key version")

// State describes what a version may be used for.
type State int

const (
	// StateActive marks the one version new blobs are wrapped under.
	StateActive State = iota
	// StateRetired marks a version kept for decryption only.
	StateRetired
)

func (s State) String() string {
	switch s {
	case StateActive:
		return "active"
	case StateRetired:
		return "retired"
	default:
		return "unknown"
	}
}

// Version is a single KEK generation.
type Version struct {
	ID    int
	State State
	Key   []byte
}

// Ring is a set of KEK versions with at most one active version.
type Ring struct {
	versions map[int]*Version
	active   int
	order    []int
}

// New builds an empty ring.
func New() *Ring {
	return &Ring{versions: make(map[int]*Version)}
}

// Add inserts a version with the given state. Adding an id that already exists
// replaces it.
func (r *Ring) Add(id int, state State, key []byte) {
	if _, ok := r.versions[id]; !ok {
		r.order = append(r.order, id)
		sort.Ints(r.order)
	}
	r.versions[id] = &Version{ID: id, State: state, Key: append([]byte(nil), key...)}
	if state == StateActive {
		r.active = id
	}
}

// Resolve returns the key material for a version, or ErrUnknownVersion.
func (r *Ring) Resolve(id int) ([]byte, error) {
	v, ok := r.versions[id]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrUnknownVersion, id)
	}
	return append([]byte(nil), v.Key...), nil
}

// State reports the state of a version.
func (r *Ring) State(id int) (State, error) {
	v, ok := r.versions[id]
	if !ok {
		return StateRetired, fmt.Errorf("%w: %d", ErrUnknownVersion, id)
	}
	return v.State, nil
}

// Active returns the id of the active version. The second result is false when
// the ring has no active version.
func (r *Ring) Active() (int, bool) {
	if _, ok := r.versions[r.active]; !ok {
		return 0, false
	}
	return r.active, true
}

// Previous returns the id of the version that was active immediately before the
// current active version, based on version order. The second result is false
// when there is no earlier version.
func (r *Ring) Previous() (int, bool) {
	active, ok := r.Active()
	if !ok {
		return 0, false
	}
	prev := 0
	found := false
	for _, id := range r.order {
		if id >= active {
			break
		}
		prev = id
		found = true
	}
	if !found {
		return 0, false
	}
	return prev, true
}

// Versions returns the known version ids in ascending order.
func (r *Ring) Versions() []int {
	return append([]int(nil), r.order...)
}
