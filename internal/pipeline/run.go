package pipeline

import (
	"fmt"

	"sealbox/internal/access"
	"sealbox/internal/envelope"
	"sealbox/internal/render"
)

// Entry is one item of a tenant's sealed manifest.
type Entry struct {
	Name    string
	Blob    string
	Readers []string
}

// Manifest is a tenant's list of sealed entries.
type Manifest struct {
	Tenant  string
	Path    string
	Version int
	Entries []Entry
}

// Result is what a successful Run produces: env file content and the masked
// view exported to the console.
type Result struct {
	Env  string
	View string
}

// Run turns a manifest into env file content and a masked view.
//
// key is the KMS data key. tenantACL is the set of principals allowed to read
// this tenant's secrets.
func Run(key []byte, tenantACL []string, m Manifest) (Result, error) {
	type opened struct {
		name  string
		value string
	}

	for _, e := range m.Entries {
		if !access.Subset(e.Readers, tenantACL) {
			return Result{}, fmt.Errorf("pipeline: entry %s is not readable by this tenant", e.Name)
		}
	}

	var values []opened
	for _, e := range m.Entries {
		value, err := envelope.Open(key, e.Blob, m.Tenant, m.Path, m.Version)
		if err != nil {
			return Result{}, fmt.Errorf("pipeline: entry %s: %w", e.Name, err)
		}
		values = append(values, opened{name: e.Name, value: value})
	}

	entries := make([]render.Entry, 0, len(values))
	view := make([]string, 0, len(values))
	for _, v := range values {
		entries = append(entries, render.Entry{Name: v.name, Value: v.value})
		view = append(view, v.name+"="+access.Mask(v.value))
	}

	env, err := render.Render(entries)
	if err != nil {
		return Result{}, err
	}
	return Result{Env: env, View: FormatView(view)}, nil
}

// FormatView renders the masked view as text, one entry per line.
func FormatView(lines []string) string {
	var out string
	for _, line := range lines {
		out += line + "\n"
	}
	return out
}
