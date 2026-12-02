package tuple

import "sync"

// Store keeps relation tuples in memory and exposes them by object and
// relation. It is safe for concurrent use.
type Store struct {
	mu      sync.RWMutex
	index   map[string][]Tuple
	version int64
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{index: make(map[string][]Tuple)}
}

func bucketKey(o Object, relation string) string {
	return o.Type + "\x00" + o.ID + "\x00" + relation
}

// Insert adds t. Re-inserting an identical tuple has no effect and reports
// false.
func (s *Store) Insert(t Tuple) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := bucketKey(t.Object, t.Relation)
	for _, existing := range s.index[k] {
		if existing == t {
			return false
		}
	}
	s.index[k] = append(s.index[k], t)
	s.version++
	return true
}

// Delete removes t if present and reports whether a tuple was removed.
func (s *Store) Delete(t Tuple) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := bucketKey(t.Object, t.Relation)
	list := s.index[k]
	for i, existing := range list {
		if existing == t {
			s.index[k] = append(list[:i], list[i+1:]...)
			if len(s.index[k]) == 0 {
				delete(s.index, k)
			}
			s.version++
			return true
		}
	}
	return false
}

// ByObjectRelation returns the tuples written for o#relation.
func (s *Store) ByObjectRelation(o Object, relation string) []Tuple {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.index[bucketKey(o, relation)]
	out := make([]Tuple, len(list))
	copy(out, list)
	return out
}

// Version identifies the current state of the stored tuple set.
func (s *Store) Version() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.version
}
