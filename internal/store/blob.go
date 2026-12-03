// Package store persists uploaded blobs and their metadata records.
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Blobs writes blob content below a root directory, one subdirectory per
// tenant.
type Blobs struct {
	Root string
}

// Put writes the bytes read from src for tenant and returns the storage key,
// the number of bytes written, and the SHA-256 digest of the content. Each
// blob receives a distinct key: when the suggested name is already taken a
// generated suffix is appended. A blob whose write fails is removed, so no
// partial content is left behind.
func (b *Blobs) Put(tenant, name string, src io.Reader) (string, int64, string, error) {
	dir := filepath.Join(b.Root, tenant)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, "", err
	}
	for attempt := 0; ; attempt++ {
		candidate := name
		if attempt > 0 {
			candidate = fmt.Sprintf("%s~%d", name, attempt)
		}
		path := filepath.Join(dir, candidate)
		if !withinDir(dir, path) {
			return "", 0, "", fmt.Errorf("store: key %q escapes tenant directory", candidate)
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", 0, "", err
		}
		h := sha256.New()
		n, copyErr := io.Copy(io.MultiWriter(f, h), src)
		closeErr := f.Close()
		if copyErr != nil || closeErr != nil {
			os.Remove(path)
			if copyErr != nil {
				return "", 0, "", copyErr
			}
			return "", 0, "", closeErr
		}
		return tenant + "/" + candidate, n, hex.EncodeToString(h.Sum(nil)), nil
	}
}

// Open returns a reader for the blob stored under key for tenant.
func (b *Blobs) Open(tenant, key string) (*os.File, error) {
	name := filepath.Base(key)
	return os.Open(filepath.Join(b.Root, tenant, name))
}

// withinDir reports whether path stays inside dir once assembled.
func withinDir(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel != ".." && !filepath.IsAbs(rel) &&
		!strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
