//go:build !windows

package render

// prepareReplacement is a no-op on POSIX systems: rename(2) replaces an
// existing destination whenever the containing directory is writable,
// independent of the destination file's own mode. The replacement inode
// created by Swap already holds the configured mode.
func prepareReplacement(string) error { return nil }
