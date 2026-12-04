// Package dekwrap seals and opens DEKs under versioned KEKs.
//
// A blob is a version prefix followed by the nonce and the AEAD ciphertext of
// the DEK. The associated data ties the ciphertext to the DEK id.
package dekwrap

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"kekcarousel/internal/kekring"
)

// ErrVersionMismatch is returned when a blob and the version it is presented
// with do not agree.
var ErrVersionMismatch = errors.New("dekwrap: key version mismatch")

// ErrNoActiveVersion is returned when the ring has no active version.
var ErrNoActiveVersion = errors.New("dekwrap: ring has no active version")

// ErrWrapVersionNotActive is returned when wrapping is requested for a version
// that is not currently active.
var ErrWrapVersionNotActive = errors.New("dekwrap: wrap version is not active")

const (
	versionPrefixLen = 4
	minBlobLen       = versionPrefixLen + 12 + 16

	// ActiveVersion asks Wrap to use whatever version is currently active.
	ActiveVersion = 0
)

// Wrapper wraps and unwraps DEKs using a KEK ring.
type Wrapper struct {
	ring *kekring.Ring
	rand io.Reader
}

// New returns a Wrapper over ring.
func New(ring *kekring.Ring) *Wrapper {
	return &Wrapper{ring: ring, rand: rand.Reader}
}

// Wrap seals dek under kekVer, or under the active version when kekVer is
// ActiveVersion, and returns the blob together with the version that was used.
func (w *Wrapper) Wrap(dekID string, dek []byte, kekVer int) ([]byte, int, error) {
	if kekVer == ActiveVersion {
		active, ok := w.ring.Active()
		if !ok {
			return nil, 0, ErrNoActiveVersion
		}
		kekVer = active
	}
	state, err := w.ring.State(kekVer)
	if err != nil {
		return nil, 0, err
	}
	if state != kekring.StateActive {
		return nil, 0, fmt.Errorf("%w: version %d is %s", ErrWrapVersionNotActive, kekVer, state)
	}
	key, err := w.ring.Resolve(kekVer)
	if err != nil {
		return nil, 0, err
	}
	aad := buildAAD(dekID, kekVer)

	blob, err := seal(key, aad, dek, w.rand)
	if err != nil {
		return nil, 0, err
	}
	out := make([]byte, versionPrefixLen+len(blob))
	binary.BigEndian.PutUint32(out[:versionPrefixLen], uint32(kekVer))
	copy(out[versionPrefixLen:], blob)
	return out, kekVer, nil
}

// Unwrap opens blob for the given DEK id. The KEK version recorded with the DEK
// selects the key material; the version prefix in the blob must agree with it.
func (w *Wrapper) Unwrap(dekID string, blob []byte, recordedVer int) ([]byte, error) {
	body, blobVer, err := splitBlob(blob)
	if err != nil {
		return nil, err
	}
	key, err := w.ring.Resolve(recordedVer)
	if err != nil {
		return nil, err
	}
	if blobVer != recordedVer {
		return nil, fmt.Errorf("%w: blob on v%d, unwrapping with v%d", ErrVersionMismatch, blobVer, recordedVer)
	}
	aad := buildAAD(dekID, recordedVer)
	return open(key, aad, body)
}

func buildAAD(dekID string, kekVer int) []byte {
	return []byte(fmt.Sprintf("kekcarousel:v1|dek=%s|kekVer=%d", dekID, kekVer))
}

func seal(key, aad, plaintext []byte, r io.Reader) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(r, nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, aad), nil
}

func open(key, aad, body []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(body) < aead.NonceSize() {
		return nil, errors.New("dekwrap: blob too short")
	}
	nonce, ct := body[:aead.NonceSize()], body[aead.NonceSize():]
	return aead.Open(nil, nonce, ct, aad)
}

func splitBlob(blob []byte) (body []byte, ver int, err error) {
	if len(blob) < minBlobLen {
		return nil, 0, errors.New("dekwrap: blob too short")
	}
	ver = int(binary.BigEndian.Uint32(blob[:versionPrefixLen]))
	return blob[versionPrefixLen:], ver, nil
}
