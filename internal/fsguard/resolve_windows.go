//go:build windows

package fsguard

import (
	"os"
	"strings"
	"syscall"
	"unsafe"
)

var procGetFinalPathNameByHandleW = syscall.NewLazyDLL("kernel32.dll").NewProc("GetFinalPathNameByHandleW")

// resolveAll returns the final path of an existing path with every reparse
// point followed. Unlike filepath.EvalSymlinks, this also resolves directory
// junctions (IO_REPARSE_TAG_MOUNT_POINT), which Go's EvalSymlinks leaves
// untouched on Windows.
func resolveAll(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	handle := syscall.Handle(f.Fd())
	n, _, callErr := procGetFinalPathNameByHandleW.Call(
		uintptr(handle), 0, 0, 0,
	)
	if n == 0 {
		return "", callErr
	}
	buf := make([]uint16, n)
	ret, _, err := procGetFinalPathNameByHandleW.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0,
	)
	if ret == 0 {
		return "", err
	}
	resolved := syscall.UTF16ToString(buf)
	resolved = strings.TrimPrefix(resolved, `\\?\UNC\`)
	resolved = strings.TrimPrefix(resolved, `\\?\`)
	return resolved, nil
}
