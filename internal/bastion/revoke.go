package bastion

import (
	"crypto/sha256"
	"fmt"
	"sync"
)

// RevokedSet holds identifiers for certificates that must no longer be
// accepted.
type RevokedSet struct {
	mu      sync.RWMutex
	version int
	entries map[string]string
}

// NewRevokedSet returns an empty revocation set at version 1.
func NewRevokedSet() *RevokedSet {
	return &RevokedSet{version: 1, entries: map[string]string{}}
}

// Version reports the current revision of the set.
func (s *RevokedSet) Version() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.version
}

// Contains reports whether key is present in the set.
func (s *RevokedSet) Contains(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.entries[key]
	return ok
}

// Reason returns the stored reason for key, if any.
func (s *RevokedSet) Reason(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.entries[key]
	return r, ok
}

// Add records key with an explanatory reason.
func (s *RevokedSet) Add(key, reason string) {
	if key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[key]; ok {
		return
	}
	s.entries[key] = reason
	s.version++
}

// SerialKey renders the lookup key for a certificate serial number.
func SerialKey(serial uint64) string {
	return fmt.Sprintf("serial:%d", serial)
}

// IssuedCert is the bastion's record of one certificate it has observed.
type IssuedCert struct {
	Serial      uint64
	User        string
	Fingerprint string
}

// CertificateIndex maps user names to the certificates issued for them so
// that revocation by account can reach every affected certificate.
type CertificateIndex struct {
	mu     sync.RWMutex
	byUser map[string][]IssuedCert
}

// NewCertificateIndex returns an empty index.
func NewCertificateIndex() *CertificateIndex {
	return &CertificateIndex{byUser: map[string][]IssuedCert{}}
}

// Add records a certificate for user. A certificate already recorded is not
// added twice.
func (i *CertificateIndex) Add(user string, serial uint64, fingerprint string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, c := range i.byUser[user] {
		if c.Serial == serial {
			return
		}
	}
	i.byUser[user] = append(i.byUser[user], IssuedCert{
		Serial:      serial,
		User:        user,
		Fingerprint: fingerprint,
	})
}

// ForUser returns a copy of the certificates recorded for user.
func (i *CertificateIndex) ForUser(user string) []IssuedCert {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return append([]IssuedCert(nil), i.byUser[user]...)
}

// RevokeUser revokes every certificate recorded for user and reports how many
// were affected.
func (i *CertificateIndex) RevokeUser(user string, set *RevokedSet, reason string) int {
	certs := i.ForUser(user)
	for _, c := range certs {
		set.Add(c.Fingerprint, reason)
	}
	return len(certs)
}

// Fingerprint returns a stable SHA256 digest of a marshalled certificate.
func Fingerprint(wire []byte) string {
	sum := sha256.Sum256(wire)
	return fmt.Sprintf("SHA256:%x", sum)
}
