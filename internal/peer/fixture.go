package peer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Fixture is an in-memory procfs used by tests and the offline tooling. File
// names are absolute "/proc/<pid>/..." paths.
type Fixture struct {
	Files map[string][]byte
	Links map[string]string
}

// NewFixture returns an empty Fixture.
func NewFixture() *Fixture {
	return &Fixture{Files: map[string][]byte{}, Links: map[string]string{}}
}

// ReadFile implements ProcFS.
func (f *Fixture) ReadFile(name string) ([]byte, error) {
	if data, ok := f.Files[name]; ok {
		return data, nil
	}
	return nil, fmt.Errorf("fixture: no file %s", name)
}

// ReadLink implements ProcFS.
func (f *Fixture) ReadLink(name string) (string, error) {
	if target, ok := f.Links[name]; ok {
		return target, nil
	}
	return "", fmt.Errorf("fixture: no link %s", name)
}

// SetFile installs a regular proc file.
func (f *Fixture) SetFile(name string, data []byte) { f.Files[name] = data }

// SetLink installs a symlink target.
func (f *Fixture) SetLink(name, target string) { f.Links[name] = target }

// SetupProc installs the common files for one pid. The process is placed in
// the initial user namespace, so its ids map to themselves.
func (f *Fixture) SetupProc(pid int, status, exe, cgroup string) {
	base := "/proc/" + fmt.Sprint(pid)
	f.Files[base+"/status"] = []byte(status)
	f.Files[base+"/uid_map"] = []byte("0 0 4294967295\n")
	f.Files[base+"/gid_map"] = []byte("0 0 4294967295\n")
	if exe != "" {
		f.Links[base+"/exe"] = exe
	}
	if cgroup != "" {
		f.Files[base+"/cgroup"] = []byte(cgroup + "\n")
	}
}

// StatusFor renders a status file body with the given groups.
func StatusFor(uid, gid uint32, groups []uint32) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Name:\tclient\n")
	fmt.Fprintf(&b, "Uid:\t%d\t%d\t%d\t%d\n", uid, uid, uid, uid)
	fmt.Fprintf(&b, "Gid:\t%d\t%d\t%d\t%d\n", gid, gid, gid, gid)
	parts := make([]string, len(groups))
	for i, g := range groups {
		parts[i] = fmt.Sprint(g)
	}
	fmt.Fprintf(&b, "Groups:\t%s\n", strings.Join(parts, " "))
	return b.String()
}

// WriteFixtureDir writes the fixture to a temporary directory so it can be
// inspected by tools that read real files.
func (f *Fixture) WriteFixtureDir(root string) error {
	for name, data := range f.Files {
		target := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
