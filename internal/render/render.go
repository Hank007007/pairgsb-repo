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
	// Re-validate immediately before the write: the tree may have changed
	// since startup, so a cached verdict is not safe to act on.
	safe, err := fsguard.CheckPath(i.Root, t.Path)
	if err != nil {
		return fmt.Errorf("target %q: %w", t.Name, err)
	}
	// Do not churn the path when the bytes are unchanged; readers must not be
	// woken for an update that changes nothing.
	if existing, err := os.ReadFile(safe); err == nil && bytes.Equal(existing, data) {
		return nil
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("target %q: inspect %q: %w", t.Name, safe, err)
	}
	return Swap(safe, data, t.Mode)
}

// Remove deletes target, if present.
func (i *Installer) Remove(t Target) error {
	safe, err := fsguard.CheckPath(i.Root, t.Path)
	if err != nil {
		return fmt.Errorf("target %q: %w", t.Name, err)
	}
	if err := os.Remove(safe); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
