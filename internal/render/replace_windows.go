//go:build windows

package render

import "os"

// prepareReplacement makes an existing destination replaceable by rename on
// Windows. A credential file installed with an owner-read-only mode carries
// FILE_ATTRIBUTE_READONLY, and MoveFileEx with MOVEFILE_REPLACE_EXISTING
// refuses to replace a read-only destination with ERROR_ACCESS_DENIED.
// Clearing that coarse read-only attribute on the old entry is the only
// adjustment needed; the replacement inode already carries the configured
// mode from its temporary file.
func prepareReplacement(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	if info.Mode().Perm()&0o200 == 0 {
		if err := os.Chmod(path, info.Mode().Perm()|0o200); err != nil {
			return err
		}
	}
	return nil
}
