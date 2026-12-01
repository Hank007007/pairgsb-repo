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
		return "", ErrInvalidBlob
	}
	headerEnd := bytes.IndexByte(raw, '\n')
	if headerEnd < 0 {
		return "", ErrInvalidBlob
	}
	header := string(raw[:headerEnd])
	envTenant, envPath, envVersion, err := parseHeader(header)
	if err != nil {
		return "", ErrInvalidBlob
	}
	rest := raw[headerEnd+1:]

	aead, err := newAEAD(key)
	if err != nil {
		return "", ErrInvalidBlob
	}
	if len(rest) < aead.NonceSize()+aead.Overhead() {
		return "", ErrInvalidBlob
	}
	nonce := rest[:aead.NonceSize()]
	sealed := rest[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, sealed, BuildAAD(envTenant, envPath, envVersion))
	if err != nil {
		return "", ErrInvalidBlob
	}

	fields := splitFields(string(plain))
	if len(fields) < 4 {
		return "", errMalformed
	}
	plainTenant, plainPath := fields[0], fields[1]
	plainVersion, err := strconv.Atoi(fields[2])
	if err != nil {
		return "", errMalformed
	}
	if plainVersion < 1 {
		return "", errMalformed
	}
	if envTenant != plainTenant || envPath != plainPath || envVersion != plainVersion {
		return "", errMalformed
	}
	if plainTenant != tenant || plainPath != path || plainVersion != version {
		return "", fmt.Errorf("envelope: identity mismatch for manifest tenant %q path %q version %d", tenant, path, version)
	}
	return strings.Join(fields[3:], "|"), nil
}

// newAEAD builds the authenticated cipher used for sealed blobs.
func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrInvalidBlob
	}
	return cipher.NewGCM(block)
}
