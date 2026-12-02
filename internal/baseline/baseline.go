package baseline

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"strings"
)

// Entry records one previously-reported finding. The hash binds the entry to
// the secret's value so that new material introduced into an already-known
// file is still reported.
type Entry struct {
	File       string `json:"file"`
	DetectorID string `json:"detector"`
	Hash       string `json:"hash"`
	RuleName   string `json:"rule,omitempty"`
}

// Baseline is a set of accepted findings.
type Baseline struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
}

// Finding is the minimal view of a result needed to add or match a baseline
// entry.
type Finding struct {
	File       string
	DetectorID string
	RuleName   string
	Value      string
}

// Hash returns the lower-case hex SHA-256 of the normalized secret value.
func Hash(value string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(sum[:])
}

// Load reads a baseline file. A missing path yields an empty baseline.
func Load(path string) (*Baseline, error) {
	b := &Baseline{Version: 1}
	if path == "" {
		return b, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return b, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return b, nil
	}
	if err := json.Unmarshal(data, b); err != nil {
		return nil, err
	}
	if b.Version == 0 {
		b.Version = 1
	}
	return b, nil
}

// Save writes the baseline in a stable order.
func Save(path string, b *Baseline) error {
	sort.Slice(b.Entries, func(i, j int) bool {
		if b.Entries[i].File != b.Entries[j].File {
			return b.Entries[i].File < b.Entries[j].File
		}
		if b.Entries[i].DetectorID != b.Entries[j].DetectorID {
			return b.Entries[i].DetectorID < b.Entries[j].DetectorID
		}
		return b.Entries[i].Hash < b.Entries[j].Hash
	})
	if b.Version == 0 {
		b.Version = 1
	}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// Add records findings that are not already present.
func (b *Baseline) Add(findings []Finding) {
	seen := make(map[string]bool, len(b.Entries))
	for _, e := range b.Entries {
		seen[e.File+"\x00"+e.DetectorID+"\x00"+e.Hash] = true
	}
	for _, f := range findings {
		key := f.File + "\x00" + f.DetectorID + "\x00" + Hash(f.Value)
		if seen[key] {
			continue
		}
		seen[key] = true
		b.Entries = append(b.Entries, Entry{
			File:       f.File,
			DetectorID: f.DetectorID,
			Hash:       Hash(f.Value),
			RuleName:   f.RuleName,
		})
	}
}

// Suppressed reports whether a finding is covered by the baseline.
func (b *Baseline) Suppressed(f Finding) bool {
	if b == nil {
		return false
	}
	for _, e := range b.Entries {
		if e.File != f.File || e.DetectorID != f.DetectorID {
			continue
		}
		if strings.EqualFold(e.Hash, Hash(f.Value)) {
			return true
		}
	}
	return false
}

// Len reports the number of entries.
func (b *Baseline) Len() int {
	if b == nil {
		return 0
	}
	return len(b.Entries)
}
