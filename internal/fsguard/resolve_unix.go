//go:build !windows

package fsguard

import "path/filepath"

// resolveAll returns the absolute path of an existing path with every
// symbolic link followed.
func resolveAll(path string) (string, error) {
	return filepath.EvalSymlinks(path)
}
