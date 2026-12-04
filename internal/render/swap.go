package render

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
)

var tmpSeq atomic.Uint64

// Swap replaces the file at path with data.
//
// The new bytes are written to a temporary file next to the destination and
// then renamed over it, so a reader of path sees one version or the other.
//
// The temporary file is created owner-only and put into the configured mode
// before anything else happens to it. It is therefore never exposed in a
// wider mode than the destination, and a process killed at any instant leaves
// either the previous file or the new one at the configured mode.
func Swap(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.OpenFile(tmpName(dir, filepath.Base(path)), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	// Force the configured mode before writing: umask cannot leave the file
	// more permissive than intended, and there is no world-readable window.
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("set mode on temp file: %w", err)
	}

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", err)
	}
	// Flush the data so a crash right after the rename cannot leave a
	// destination whose bytes were never persisted.
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("install %q: %w", path, err)
	}
	return nil
}

func tmpName(dir, base string) string {
	return filepath.Join(dir, fmt.Sprintf(".%s.tmp-%d-%d", base, os.Getpid(), tmpSeq.Add(1)))
}
