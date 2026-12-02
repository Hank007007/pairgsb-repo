package detector

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Allowlist suppresses known-safe values that would otherwise be reported.
//
// Entries are stored as SHA-256 digests of the normalized secret value so the
// configuration never has to carry the plaintext. A value is considered
// allowlisted when its digest appears in either the global list or the list
// scoped to the detector that produced it.
type Allowlist struct {
	digests map[string]struct{}
	byRule  map[string]map[string]struct{}
}

// NewAllowlist builds an allowlist from raw digest entries. Entries may be
// prefixed with "detector-id:" to scope them to one detector.
func NewAllowlist(entries []string) *Allowlist {
	a := &Allowlist{
		digests: make(map[string]struct{}),
		byRule:  make(map[string]map[string]struct{}),
	}
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if id, digest, ok := strings.Cut(entry, ":"); ok && digest != "" {
			m := a.byRule[id]
			if m == nil {
				m = make(map[string]struct{})
				a.byRule[id] = m
			}
			m[strings.ToLower(digest)] = struct{}{}
			continue
		}
		a.digests[strings.ToLower(entry)] = struct{}{}
	}
	return a
}

// Digest returns the lower-case hex SHA-256 of value. Callers that build
// allowlist files are expected to hash the normalized secret text, matching
// what Allowed computes at scan time.
func Digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// Allowed reports whether a candidate value, produced by detectorID, is
// covered by the allowlist.
func (a *Allowlist) Allowed(detectorID, value string) bool {
	if a == nil {
		return false
	}
	digest := Digest(strings.TrimSpace(value))
	if _, ok := a.digests[digest]; ok {
		return true
	}
	if m, ok := a.byRule[detectorID]; ok {
		if _, hit := m[digest]; hit {
			return true
		}
	}
	return false
}

// Filter drops every secret covered by the allowlist.
func (a *Allowlist) Filter(secrets []Secret) []Secret {
	if a == nil || (len(a.digests) == 0 && len(a.byRule) == 0) {
		return secrets
	}
	out := make([]Secret, 0, len(secrets))
	for _, s := range secrets {
		if a.Allowed(s.DetectorID, s.Match) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// Len reports how many entries the allowlist holds.
func (a *Allowlist) Len() int {
	if a == nil {
		return 0
	}
	n := len(a.digests)
	for _, m := range a.byRule {
		n += len(m)
	}
	return n
}
