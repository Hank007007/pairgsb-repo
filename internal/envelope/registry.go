package envelope

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// Codec turns the raw bytes of an envelope body into a Go value.
type Codec interface {
	// Kind is the envelope kind this codec handles.
	Kind() string
	// Decode receives the raw JSON object found in the body member.
	Decode(raw []byte) (any, error)
}

// Registry maps kind names to codecs.
//
// Built-in codecs are registered once at process start. Application code
// may add codecs for its own kinds.
type Registry struct {
	mu        sync.RWMutex
	codecs    map[string]Codec
	protected map[string]Codec
}

// Registry errors.
var (
	ErrEmptyKind     = errors.New("envelope: codec kind is empty")
	ErrNilCodec      = errors.New("envelope: codec is nil")
	ErrProtectedKind = errors.New("envelope: kind is reserved by a built-in codec")
)

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		codecs:    make(map[string]Codec),
		protected: make(map[string]Codec),
	}
}

// Register adds an application codec.
//
// Kind names are case-sensitive (docs/envelope-format.md §4.1): "Order.Created"
// and "order.created" are distinct keys. Registration of a kind occupied by a
// built-in codec fails with ErrProtectedKind and leaves the built-in codec
// untouched (§4.3). Re-registering an application kind replaces the previous
// application codec, per DESIGN.md §4.
func (r *Registry) Register(codec Codec) error {
	if codec == nil {
		return ErrNilCodec
	}
	kind := normalizeKind(codec.Kind())
	if kind == "" {
		return ErrEmptyKind
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, reserved := r.protected[kind]; reserved {
		return ErrProtectedKind
	}
	r.codecs[kind] = codec
	return nil
}

// RegisterBuiltin adds a codec shipped with tagloom and records it as
// reserved.
func (r *Registry) RegisterBuiltin(codec Codec) error {
	if codec == nil {
		return ErrNilCodec
	}
	kind := normalizeKind(codec.Kind())
	if kind == "" {
		return ErrEmptyKind
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.codecs[kind] = codec
	r.protected[kind] = codec
	return nil
}

// Lookup returns the codec registered for kind.
func (r *Registry) Lookup(kind string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	codec, ok := r.codecs[normalizeKind(kind)]
	return codec, ok
}

// Len reports how many codecs are registered.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.codecs)
}

// normalizeKind returns the exact registry key for a kind name. Kind is
// case-sensitive, so no case folding is performed; only surrounding ASCII
// whitespace is trimmed so a whitespace-only kind is reported as empty.
func normalizeKind(kind string) string {
	return trimSpace(kind)
}

func trimSpace(s string) string {
	start := 0
	for start < len(s) && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	end := len(s)
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

// decodeJSONObject is a small helper shared by the built-in codecs.
func decodeJSONObject(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("envelope: decode body: %w", err)
	}
	return nil
}
