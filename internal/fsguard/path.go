package fsguard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// IsWithinRoot reports whether path is root itself or located beneath root.
// Comparison is on whole path components, so a sibling that merely shares a
// textual prefix ("/run/mm" vs "/run/mm-evil") is not considered inside.
// The paths are made absolute and cleaned before comparison; symbolic links
// are not resolved here (see CheckPath for the symlink-aware check).
func IsWithinRoot(root, path string) bool {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rootAbs = filepath.Clean(rootAbs)
	pathAbs = filepath.Clean(pathAbs)

	rel, err := filepath.Rel(rootAbs, pathAbs)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	if rel == ".." {
		return false
	}
	return !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// CheckPath validates that path may be used as an output beneath root.
//
// Both root and path are resolved as they exist at the moment of the call,
// following symbolic links (a final component that does not exist yet is
// tolerated). The accepted path is compared on whole components against the
// resolved root. The returned path is the resolved absolute path to use for
// the operation. The check must be repeated immediately before every write or
// removal, because the directory tree can change while the sidecar runs.
func CheckPath(root, path string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve root: %w", err)
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	rootResolved := rootAbs
	if resolvedRoot, err := resolveAll(rootAbs); err == nil {
		rootResolved = filepath.Clean(resolvedRoot)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("resolve root: %w", err)
	}

	resolved, err := resolvePath(pathAbs)
	if err != nil {
		return "", err
	}
	if !IsWithinRoot(rootResolved, resolved) {
		return "", fmt.Errorf("path %q escapes root %q", pathAbs, rootAbs)
	}
	return resolved, nil
}

// resolvePath follows symbolic links along path, tolerating a final component
// that does not exist yet (a file about to be created).
func resolvePath(path string) (string, error) {
	if resolved, err := resolveAll(path); err == nil {
		return resolved, nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	parent := filepath.Dir(path)
	resolvedParent, err := resolveAll(parent)
	if err != nil {
		if os.IsNotExist(err) {
			return filepath.Join(parent, filepath.Base(path)), nil
		}
		return "", fmt.Errorf("resolve path: %w", err)
	}
	return filepath.Join(resolvedParent, filepath.Base(path)), nil
}
