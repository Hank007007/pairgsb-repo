package pipeline

import (
	"encoding/json"
	"fmt"
)

// manifestJSON is the on-disk shape of a manifest.
type manifestJSON struct {
	Tenant  string `json:"tenant"`
	Path    string `json:"path"`
	Version int    `json:"version"`
	Entries []struct {
		Name    string   `json:"name"`
		Blob    string   `json:"blob"`
		Readers []string `json:"readers"`
	} `json:"entries"`
}

// ParseManifest reads a manifest from its JSON document.
//
// The manifest declares the tenant, path and version its entries belong to,
// plus one entry per variable to inject.
func ParseManifest(data []byte) (Manifest, error) {
	var doc manifestJSON
	if err := json.Unmarshal(data, &doc); err != nil {
		return Manifest{}, fmt.Errorf("pipeline: parse manifest: %w", err)
	}
	if doc.Version < 1 {
		return Manifest{}, fmt.Errorf("pipeline: parse manifest: version must be positive")
	}
	m := Manifest{
		Tenant:  doc.Tenant,
		Path:    doc.Path,
		Version: doc.Version,
		Entries: make([]Entry, 0, len(doc.Entries)),
	}
	for _, e := range doc.Entries {
		m.Entries = append(m.Entries, Entry{Name: e.Name, Blob: e.Blob, Readers: e.Readers})
	}
	return m, nil
}
