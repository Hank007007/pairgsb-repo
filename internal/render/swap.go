package render

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
)

var tmpSeq atomic.Uint64

// Swap replaces the file at path with data, keeping the configured mode in
// force from the first instant the replacement name becomes visible.
//
// The new bytes are written to a temporary file in the destination's own
// directory, so the rename never crosses filesystems and a reader of path
// sees either the previous version or the complete new one. The temporary
// file is created with the target mode and its mode is pinned explicitly, so
// neither the intermediate file nor the renamed destination is ever exposed
// at a looser mode. The data is flushed before the rename makes the
// replacement visible.
func Swap(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create directory %q: %w", dir, err)
	}

	tmpPath := tmpName(dir, filepath.Base(path))
	tmp, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	// OpenFile's perm is masked by the process umask; pin the exact
	// configured mode before the file can be observed by another reader.
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("set mode on temp file %q: %w", tmpPath, err)
	}

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("flush temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := prepareReplacement(path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("prepare replacement %q: %w", path, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("install %q: %w", path, err)
	}
	return nil
}

// RemoveStaleTemps deletes temporary replacement files left behind by an
// earlier Swap that did not finish (including one killed mid-replacement).
// It only matches the naming scheme Swap uses for the given destination.
func RemoveStaleTemps(path string) error {
	pattern := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("find temp files for %q: %w", path, err)
	}
	var firstErr error
	for _, match := range matches {
		if err := os.Remove(match); err != nil && !os.IsNotExist(err) && firstErr == nil {
			firstErr = fmt.Errorf("remove stale temp %q: %w", match, err)
		}
	}
	return firstErr
}

func tmpName(dir, base string) string {
	return filepath.Join(dir, fmt.Sprintf(".%s.tmp-%d-%d", base, os.Getpid(), tmpSeq.Add(1)))
}
