package decode

import (
	"errors"
	"fmt"
	"os"

	"yamlgrit/internal/normalize"
	"yamlgrit/internal/tree"
	"yamlgrit/internal/yaml"
)

// LoaderOptions controls how a manifest document is read.
type LoaderOptions struct {
	// StrictFields rejects mapping keys that the ServiceManifest schema does
	// not define. See docs/decode-rules.md §3.2.
	StrictFields bool
}

// Loader reads ServiceManifest documents.
type Loader struct {
	opts LoaderOptions
}

// NewLoader returns a Loader with the given options.
func NewLoader(opts LoaderOptions) *Loader {
	return &Loader{opts: opts}
}

// WithStrictFields returns a copy of the loader with strict unknown-field
// checking enabled or disabled.
func (l *Loader) WithStrictFields(strict bool) *Loader {
	clone := *l
	clone.opts.StrictFields = strict
	return &clone
}

// Options returns the loader's current options.
func (l *Loader) Options() LoaderOptions { return l.opts }

// LoadFile reads and decodes the manifest at path.
func (l *Loader) LoadFile(path string) (*tree.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("yamlgrit: read %s: %w", path, err)
	}
	return l.Load(data)
}

// Load decodes a manifest document.
func (l *Loader) Load(data []byte) (*tree.Node, error) {
	if len(data) == 0 {
		return nil, errors.New("yamlgrit: empty manifest")
	}
	doc, err := yaml.Parse(string(data))
	if err != nil {
		return nil, err
	}
	return l.Decode(doc)
}

// Decode expands aliases and normalizes keys.
func (l *Loader) Decode(doc *yaml.Node) (*tree.Node, error) {
	root, err := ExpandAliases(doc)
	if err != nil {
		return nil, err
	}
	if err := CheckUnknownFields(root, ServiceManifestSchema, l.opts.StrictFields); err != nil {
		return nil, err
	}
	root, err = normalize.NormalizeKeys(root)
	if err != nil {
		return nil, err
	}
	return root, nil
}
