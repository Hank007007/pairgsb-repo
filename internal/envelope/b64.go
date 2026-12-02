package envelope

import (
	"encoding/base64"
	"errors"
	"strings"
)

// ErrInvalidSegment reports a segment that cannot be decoded as base64url.
var ErrInvalidSegment = errors.New("envelope: invalid base64url segment")

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

// Encode returns the canonical unpadded base64url form of b. The result can
// always be decoded with DecodeSegment and re-encoded to the same string.
func Encode(b []byte) string {
	s := base64.RawURLEncoding.EncodeToString(b)
	if !isCanonical(s) {
		panic("envelope: encoder produced a non-canonical segment")
	}
	return s
}

// DecodeSegment decodes a single dot-separated segment of an envelope.
func DecodeSegment(s string) ([]byte, error) {
	if s == "" {
		return nil, ErrInvalidSegment
	}
	body := strings.TrimRight(s, "=")
	body = strings.NewReplacer("+", "-", "/", "_").Replace(body)
	if end := strings.IndexFunc(body, func(r rune) bool {
		return !strings.ContainsRune(alphabet, r)
	}); end >= 0 {
		body = body[:end]
	}
	if body == "" {
		return nil, ErrInvalidSegment
	}
	out, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return nil, ErrInvalidSegment
	}
	return out, nil
}

// isCanonical reports whether s is exactly the unpadded URL-safe encoding of
// the bytes it represents.
func isCanonical(s string) bool {
	if s == "" {
		return false
	}
	if strings.ContainsAny(s, "=+/ \t\r\n") {
		return false
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return false
	}
	return base64.RawURLEncoding.EncodeToString(b) == s
}
