// Package bus is the intake pipeline for tagloom envelopes.
//
// It verifies signatures, decodes envelopes through their registered codecs,
// applies the control-plane ceilings and suppresses duplicates.
package bus

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"tagloom/internal/envelope"
)

// Bus is the intake pipeline. It verifies signatures, decodes envelopes
// through their codecs, enforces budgets and suppresses duplicates.
type Bus struct {
	opts   Options
	secret []byte
	reg    *envelope.Registry
	dedup  *Dedup
}

// New returns a bus using the supplied options, signing secret and registry.
func New(opts Options, secret []byte, reg *envelope.Registry) *Bus {
	if reg == nil {
		reg = envelope.NewDefaultRegistry()
	}
	return &Bus{
		opts:   opts,
		secret: append([]byte(nil), secret...),
		reg:    reg,
		dedup:  NewDedup(opts.DedupWindow),
	}
}

// Options reports the intake ceilings in force.
func (b *Bus) Options() Options { return b.opts }

// Registry reports the codec registry in use.
func (b *Bus) Registry() *envelope.Registry { return b.reg }

// Dedup reports the duplicate window.
func (b *Bus) Dedup() *Dedup { return b.dedup }

// Submit runs one envelope through the intake pipeline.
//
// The order follows docs/intake-limits.md §3: signature check first, then
// strict parse with the depth/node/body-byte budgets, then canonical digest,
// then the digest-keyed dedup window. The body byte ceiling is enforced while
// walking the body inside Decode; the raw wire length is never substituted
// for max_body_bytes (§2.3).
func (b *Bus) Submit(raw []byte) (Receipt, error) {
	if err := b.verifySignature(raw); err != nil {
		return Receipt{}, err
	}

	env, err := envelope.Decode(raw, envelope.DecodeOptions{
		Registry:     b.reg,
		MaxDepth:     b.opts.MaxDepth,
		MaxNodes:     b.opts.MaxNodes,
		MaxBodyBytes: b.opts.MaxBodyBytes,
	})
	if err != nil {
		return Receipt{}, err
	}

	digest, err := envelope.CanonicalDigest(raw)
	if err != nil {
		return Receipt{}, err
	}

	ref := &EnvelopeRef{
		ID:     env.ID,
		Kind:   env.Kind,
		Raw:    raw,
		Digest: digest,
	}
	duplicate := b.dedup.Seen(ref)

	return Receipt{
		ID:        env.ID,
		Kind:      env.Kind,
		Digest:    digest,
		Duplicate: duplicate,
	}, nil
}

// verifySignature checks the HMAC carried in the sig member.
//
// The MAC covers the canonical form of the envelope with the sig member
// removed, keyed with the bus secret. The sig member holds lowercase hex.
func (b *Bus) verifySignature(raw []byte) error {
	if len(b.secret) == 0 {
		return ErrMissingSecret
	}

	sig, err := extractSig(raw)
	if err != nil {
		return err
	}
	if sig == "" {
		return fmt.Errorf("%w: sig member is missing", ErrBadSignature)
	}

	unsigned, err := stripMember(raw, "sig")
	if err != nil {
		return err
	}
	canon, err := envelope.Canonicalize(unsigned)
	if err != nil {
		return err
	}

	mac := hmac.New(sha256.New, b.secret)
	mac.Write(canon)
	want := hex.EncodeToString(mac.Sum(nil))

	got := strings.ToLower(strings.TrimSpace(sig))
	if !hmac.Equal([]byte(got), []byte(want)) {
		return ErrBadSignature
	}
	return nil
}

func extractSig(raw []byte) (string, error) {
	var wire struct {
		Sig string `json:"sig"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return "", fmt.Errorf("%w: %v", ErrBadSignature, err)
	}
	return wire.Sig, nil
}

// stripMember returns the envelope bytes with the named top-level member
// removed.
func stripMember(raw []byte, name string) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadSignature, err)
	}
	delete(fields, name)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(fields); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadSignature, err)
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
