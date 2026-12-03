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

// Render expands tpl against values and returns the file contents.
func Render(tpl string, values map[string]string) ([]byte, error) {
	t, err := template.New("output").Parse(tpl)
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
	if !fsguard.IsWithinRoot(i.Root, t.Path) {
		return fmt.Errorf("target %q: path %q is outside root %q", t.Name, t.Path, i.Root)
	}
	return Swap(t.Path, data, t.Mode)
}

// Remove deletes target, if present.
func (i *Installer) Remove(t Target) error {
	if !fsguard.IsWithinRoot(i.Root, t.Path) {
		return fmt.Errorf("target %q: path %q is outside root %q", t.Name, t.Path, i.Root)
	}
	if err := os.Remove(t.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
