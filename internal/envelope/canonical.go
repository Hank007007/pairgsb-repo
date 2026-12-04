package envelope

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
)

// Canonicalize renders an envelope into the stable byte form used for
// signatures and deduplication.
//
// Member names are emitted in sorted order with no insignificant whitespace.
func Canonicalize(raw []byte) ([]byte, error) {
	tree, err := parseJSONTree(bytes.NewReader(raw), nil)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeCanonical(&buf, tree); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// CanonicalDigest returns the lowercase hex SHA-256 of the canonical form.
func CanonicalDigest(raw []byte) (string, error) {
	canon, err := Canonicalize(raw)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canon)
	return hex.EncodeToString(sum[:]), nil
}
