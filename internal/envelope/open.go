package envelope

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidBlob reports a sealed blob that cannot be decoded or decrypted.
var ErrInvalidBlob = errors.New("envelope: invalid sealed blob")

// errMalformed reports a plaintext envelope whose fields cannot be understood.
var errMalformed = errors.New("envelope: malformed plaintext envelope")

// Open decodes and decrypts blob and returns the secret value it holds.
//
// tenant, path and version are the claims from the manifest entry that
// references blob; they describe the identity the value is expected to belong
// to.
func Open(key []byte, blob, tenant, path string, version int) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(blob)
	if err != nil {
		return "", fmt.Errorf("envelope: decode %q: %v", clip(blob), err)
	}
	_, rest, ok := bytes.Cut(raw, []byte{'\n'})
	if !ok {
		return "", ErrInvalidBlob
	}

	aead, err := newAEAD(key)
	if err != nil {
		return "", ErrInvalidBlob
	}
	if len(rest) < aead.NonceSize()+aead.Overhead() {
		return "", ErrInvalidBlob
	}
	nonce := rest[:aead.NonceSize()]
	sealed := rest[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, sealed, BuildAAD(tenant, path, version))
	if err != nil {
		return "", fmt.Errorf("envelope: open %q: %v", clip(blob), err)
	}

	fields := strings.Split(string(plain), "|")
	if len(fields) < 4 {
		return "", errMalformed
	}
	if fields[1] != path {
		return "", fmt.Errorf("envelope: path %q does not match manifest path %q (envelope %q)", fields[1], path, string(plain))
	}
	envVersion, err := strconv.Atoi(fields[2])
	if err != nil {
		return "", errMalformed
	}
	if envVersion < version {
		return "", fmt.Errorf("envelope: version %d is older than manifest version %d (envelope %q)", envVersion, version, string(plain))
	}
	return fields[3], nil
}

// newAEAD builds the authenticated cipher used for sealed blobs.
func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrInvalidBlob
	}
	return cipher.NewGCM(block)
}

// clip shortens a blob for use in an error message.
func clip(blob string) string {
	const max = 12
	if len(blob) <= max {
		return blob
	}
	return blob[:max]
}
