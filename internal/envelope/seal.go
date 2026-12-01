package envelope

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
)

// FixtureKey returns the data key the committed fixtures were sealed with.
//
// It stands in for the KMS-held tenant data key so the demo and tests can read
// the sample blobs without a KMS round trip.
func FixtureKey() []byte {
	sum := sha256.Sum256([]byte("sealbox fixtures v1"))
	return sum[:]
}

// Seal produces a sealed blob for value under the identity tenant/path/version.
//
// A sealed blob is base64 text. Decoded, it is a cleartext header line naming
// the identity, followed by a nonce and the authenticated ciphertext of the
// plaintext envelope.
func Seal(key []byte, tenant, path string, version int, value string) (string, error) {
	header := tenant + "|" + path + "|" + strconv.Itoa(version)
	return SealPlain(key, header, header+"|"+value)
}

// SealPlain seals plain under the identity named by header.
//
// The header is the "tenant|path|version" line a blob carries in the clear.
// Fixture material uses this entry point to assemble a blob from explicitly
// chosen header and plaintext parts.
func SealPlain(key []byte, header, plain string) (string, error) {
	tenant, path, version, err := parseHeader(header)
	if err != nil {
		return "", err
	}
	aead, err := newAEAD(key)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256([]byte(header + "\x00" + plain))
	nonce := make([]byte, aead.NonceSize())
	copy(nonce, sum[:])

	sealed := aead.Seal(nil, nonce, []byte(plain), BuildAAD(tenant, path, version))
	raw := header + "\n" + string(nonce) + string(sealed)
	return base64.StdEncoding.EncodeToString([]byte(raw)), nil
}

// MustSeal is Seal for fixture construction, where a failure is a programming
// mistake rather than a runtime condition.
func MustSeal(key []byte, tenant, path string, version int, value string) string {
	s, err := Seal(key, tenant, path, version, value)
	if err != nil {
		panic(err)
	}
	return s
}

// parseHeader splits a "tenant|path|version" header into its components.
func parseHeader(header string) (tenant, path string, version int, err error) {
	parts := strings.Split(header, "|")
	if len(parts) != 3 {
		return "", "", 0, errors.New("envelope: malformed header")
	}
	if parts[0] == "" || parts[1] == "" {
		return "", "", 0, errors.New("envelope: malformed header")
	}
	version, err = strconv.Atoi(parts[2])
	if err != nil || version < 1 {
		return "", "", 0, errors.New("envelope: malformed header version")
	}
	return parts[0], parts[1], version, nil
}
