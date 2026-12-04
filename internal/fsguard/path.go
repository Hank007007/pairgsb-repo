package fsguard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// IsWithinRoot reports whether path is located beneath root.
// The comparison is on whole path components, never on a raw string prefix,
// and the root itself counts as inside.
func IsWithinRoot(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	if path == root {
		return true
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	if rel == "." || rel == "" {
		return true
	}
	// An absolute or volume-relative relation cannot be inside root, and a
	// relation whose first component is ".." escapes it.
	if filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) &&
		!strings.HasPrefix(rel, "../")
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
	// Canonicalise the root itself: it may be a symlink.
	if real, err := filepath.EvalSymlinks(rootAbs); err == nil {
		rootAbs = real
	} else if !os.IsNotExist(err) {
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

	// The final component may itself be a dangling symlink: Lstat sees the
	// link while EvalSymlinks reports ENOENT, so resolve it explicitly.
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return "", fmt.Errorf("resolve path: %w", err)
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(path), target)
		}
		return resolvePath(filepath.Clean(target))
	} else if err != nil && !os.IsNotExist(err) {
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
