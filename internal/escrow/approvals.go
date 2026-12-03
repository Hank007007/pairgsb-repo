package escrow

import (
	"sync"

	"breakseal/internal/approval"
)

// ApprovalStore keeps the approvals submitted for each escrow version. It is
// deliberately separate from Store: approvals and sealed records are stored
// independently so that neither can be mistaken for the other.
type ApprovalStore struct {
	mu   sync.Mutex
	byID map[approvalKey][]approval.Approval
}

type approvalKey struct {
	id      string
	version int
}

// NewApprovalStore returns an empty approval store.
func NewApprovalStore() *ApprovalStore {
	return &ApprovalStore{byID: make(map[approvalKey][]approval.Approval)}
}

// Add records one approval for the version it names.
func (s *ApprovalStore) Add(a approval.Approval) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := approvalKey{a.CredentialID, a.Version}
	s.byID[k] = append(s.byID[k], a)
}

// List returns a copy of the approvals recorded for a version.
func (s *ApprovalStore) List(id string, version int) []approval.Approval {
	s.mu.Lock()
	defer s.mu.Unlock()
	src := s.byID[approvalKey{id, version}]
	out := make([]approval.Approval, len(src))
	copy(out, src)
	return out
}
