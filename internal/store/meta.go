package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Record is the metadata written for a stored blob.
type Record struct {
	Tenant      string    `json:"tenant"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Size        int64     `json:"size"`
	Digest      string    `json:"digest"`
	ContentType string    `json:"content_type"`
	ModTime     time.Time `json:"mod_time"`
}

// ErrRecordNotFound is returned when no metadata record exists.
var ErrRecordNotFound = errors.New("store: record not found")

// Meta stores metadata records below a root directory, one subdirectory per
// tenant.
type Meta struct {
	Root string
}

// Write stores rec. The content type is recorded as supplied by the caller.
func (m *Meta) Write(rec Record) error {
	dir := filepath.Join(m.Root, rec.Tenant)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	file := recordPath(dir, rec.Key)
	return os.WriteFile(file, data, 0o644)
}

// Load reads the record for tenant and key.
func (m *Meta) Load(tenant, key string) (Record, error) {
	dir := filepath.Join(m.Root, tenant)
	data, err := os.ReadFile(recordPath(dir, key))
	if err != nil {
		if os.IsNotExist(err) {
			return Record{}, ErrRecordNotFound
		}
		return Record{}, err
	}
	var rec Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func recordPath(dir, key string) string {
	base := strings.ReplaceAll(key, "/", "_")
	return filepath.Join(dir, base+".json")
}
