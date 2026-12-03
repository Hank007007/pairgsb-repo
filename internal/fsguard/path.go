package fsguard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// IsWithinRoot reports whether path is located beneath root.
func IsWithinRoot(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	return strings.HasPrefix(path, root)
}

// CheckPath validates that path may be used as an output beneath root.
//
// Symbolic links are resolved first so a link inside the tree cannot be used
// to escape it. The returned path is the cleaned absolute path to use for the
// operation.
func CheckPath(root, path string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve root: %w", err)
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	resolved, err := resolvePath(pathAbs)
	if err != nil {
		return "", err
	}
	if !IsWithinRoot(rootAbs, resolved) {
		return "", fmt.Errorf("path %q escapes root %q", pathAbs, rootAbs)
	}
	return resolved, nil
}

// resolvePath follows symbolic links along path, tolerating a final component
// that does not exist yet (a file about to be created).
func resolvePath(path string) (string, error) {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved, nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	parent := filepath.Dir(path)
	resolvedParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		if os.IsNotExist(err) {
			return filepath.Join(parent, filepath.Base(path)), nil
		}
		return "", fmt.Errorf("resolve path: %w", err)
	}
	return filepath.Join(resolvedParent, filepath.Base(path)), nil
}
