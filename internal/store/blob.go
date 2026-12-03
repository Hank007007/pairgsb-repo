// Package store persists uploaded blobs and their metadata records.
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

// Blobs writes blob content below a root directory, one subdirectory per
// tenant.
type Blobs struct {
	Root string
}

// Put writes the bytes read from src for tenant and returns the storage key,
// the number of bytes written, and the SHA-256 digest of the content.
func (b *Blobs) Put(tenant, name string, src io.Reader) (string, int64, string, error) {
	dir := filepath.Join(b.Root, tenant)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, "", err
	}
	key := tenant + "/" + name
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		return "", 0, "", err
	}
	n, err := io.Copy(f, src)
	closeErr := f.Close()
	if err != nil {
		return "", 0, "", err
	}
	if closeErr != nil {
		return "", 0, "", closeErr
	}
	sum, err := digestFile(path)
	if err != nil {
		return "", 0, "", err
	}
	return key, n, sum, nil
}

// Open returns a reader for the blob stored under key for tenant.
func (b *Blobs) Open(tenant, key string) (*os.File, error) {
	name := filepath.Base(key)
	return os.Open(filepath.Join(b.Root, tenant, name))
}

func digestFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
