package peer

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrNoConnCred reports that the platform could not supply peer credentials
// for a unix socket connection.
var ErrNoConnCred = errors.New("peer: no peer credentials available")

// OSProcFS reads from the live procfs mounted at /proc.
type OSProcFS struct{}

// ReadFile returns the contents of name.
func (OSProcFS) ReadFile(name string) ([]byte, error) { return os.ReadFile(name) }

// ReadLink returns the target of the symbolic link name.
func (OSProcFS) ReadLink(name string) (string, error) { return os.Readlink(name) }

// DirProcFS reads procfs-shaped data from an alternate root. Names are
// interpreted relative to Root and are expected to start with "/proc/".
type DirProcFS struct {
	Root string
}

func (d DirProcFS) resolve(name string) string {
	return filepath.Join(d.Root, filepath.FromSlash(name))
}

// ReadFile returns the contents of name under Root.
func (d DirProcFS) ReadFile(name string) ([]byte, error) { return os.ReadFile(d.resolve(name)) }

// ReadLink returns the target of the symbolic link name under Root.
func (d DirProcFS) ReadLink(name string) (string, error) { return os.Readlink(d.resolve(name)) }
