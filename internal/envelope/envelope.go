// Package envelope parses, canonicalizes and dispatches tagloom envelopes.
//
// An envelope is the wire form emitted by upstream services:
//
//	{"id":"...","kind":"...","schema":"...","ts":123,"body":{...},"sig":"..."}
//
// The package keeps the raw bytes around so callers can canonicalize the same
// input that was decoded.
package envelope

import (
	"encoding/json"
	"errors"
)

// Envelope is the decoded form of one wire message.
type Envelope struct {
	ID     string      `json:"id"`
	Kind   string      `json:"kind"`
	Schema string      `json:"schema"`
	TS     json.Number `json:"ts"`
	Body   any         `json:"-"`
	Sig    string      `json:"sig"`

	// Raw is the original wire bytes handed to Decode.
	Raw []byte `json:"-"`
}

// DecodeOptions carries the dependencies and ceilings used while parsing.
//
// A ceiling of zero means "not configured"; positive values are inclusive.
type DecodeOptions struct {
	Registry     *Registry
	MaxDepth     int
	MaxNodes     int
	MaxBodyBytes int
}

// Parsing errors.
var (
	ErrMissingKind       = errors.New("envelope: missing kind")
	ErrMissingBody       = errors.New("envelope: missing body")
	ErrMissingMember     = errors.New("envelope: missing required member")
	ErrMalformedEnvelope = errors.New("envelope: malformed envelope")
	ErrUnknownKind       = errors.New("envelope: no codec registered for kind")
)
