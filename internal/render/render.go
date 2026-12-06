package render

import (
	"bytes"
	"fmt"
	"os"
	"text/template"

	"mintmount/internal/fsguard"
)

// Target is one output file: which template produces it, where it lives, and
// with what mode.
type Target struct {
	Name     string
	Path     string
	Template string
	Mode     os.FileMode
	// UID and GID are recorded with the target but ownership is not changed;
	// the process already runs as the application's user.
	UID int
	GID int
}

// Render expands tpl against exactly one lease response and returns the file
// contents. A key the template references but the response does not contain
// is a hard error: no "<no value>" placeholder is ever rendered.
func Render(tpl string, values map[string]string) ([]byte, error) {
	t, err := template.New("output").Option("missingkey=error").Parse(tpl)
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, values); err != nil {
		return nil, fmt.Errorf("render template: %w", err)
	}
	return buf.Bytes(), nil
}

// Installer renders targets and puts them on disk. Root bounds every path it
// writes to.
type Installer struct {
	Root string
}

// Install renders and installs one target.
func (i *Installer) Install(t Target, values map[string]string) error {
	data, err := Render(t.Template, values)
	if err != nil {
		return err
	}
	return i.write(t, data)
}

func (i *Installer) write(t Target, data []byte) error {
	// Confinement is checked at use time, with symlinks resolved as they
	// exist right now; the resolved path is what is actually written.
	resolved, err := fsguard.CheckPath(i.Root, t.Path)
	if err != nil {
		return fmt.Errorf("target %q: %w", t.Name, err)
	}

	// Renewals producing identical bytes need not replace the path, so
	// readers and inotify watchers are only disturbed when content changes.
	// If the bytes match but the mode drifted, repair the mode in place.
	if existing, readErr := os.ReadFile(resolved); readErr == nil && bytes.Equal(existing, data) {
		if info, statErr := os.Stat(resolved); statErr == nil && info.Mode().Perm() == t.Mode.Perm() {
			return nil
		}
		if err := os.Chmod(resolved, t.Mode); err != nil {
			return fmt.Errorf("set mode on %q: %w", resolved, err)
		}
		return nil
	}
	return Swap(resolved, data, t.Mode)
}

// Remove deletes target, if present.
func (i *Installer) Remove(t Target) error {
	resolved, err := fsguard.CheckPath(i.Root, t.Path)
	if err != nil {
		return fmt.Errorf("target %q: %w", t.Name, err)
	}
	if err := os.Remove(resolved); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
