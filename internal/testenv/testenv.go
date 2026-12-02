// Package testenv builds signed session envelopes for tests and demos. It is
// deliberately small: it mirrors the wire format described in docs/envelope.md.
package testenv

import (
	"bytes"
	"compress/zlib"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"hash"
	"strings"
)

// Signer produces the signature bytes for a signing input.
type Signer interface {
	Alg() string
	Sign(input []byte) ([]byte, error)
}

// HMACSigner signs with a shared secret.
type HMACSigner struct {
	Algorithm string
	Secret    []byte
}

func (s HMACSigner) Alg() string { return s.Algorithm }

func (s HMACSigner) Sign(input []byte) ([]byte, error) {
	newHash, _, err := hashFor(s.Algorithm)
	if err != nil {
		return nil, err
	}
	mac := hmac.New(newHash, s.Secret)
	mac.Write(input)
	return mac.Sum(nil), nil
}

// RSASigner signs with an RSA private key using PKCS#1 v1.5.
type RSASigner struct {
	Algorithm string
	Key       *rsa.PrivateKey
}

func (s RSASigner) Alg() string { return s.Algorithm }

func (s RSASigner) Sign(input []byte) ([]byte, error) {
	_, digest, err := hashFor(s.Algorithm)
	if err != nil {
		return nil, err
	}
	h := digest.New()
	h.Write(input)
	return rsa.SignPKCS1v15(rand.Reader, s.Key, digest, h.Sum(nil))
}

// Header is the wire header written into envelopes.
type Header struct {
	KID    string   `json:"kid"`
	Issuer string   `json:"iss"`
	Alg    string   `json:"alg"`
	Crit   []string `json:"crit,omitempty"`
}

// Options controls Build.
type Options struct {
	Header Header
	Claims map[string]any
	// RawClaims, when non-nil, is used verbatim as the payload JSON instead of
	// marshalling Claims. Useful for constructing duplicate-key payloads.
	RawClaims []byte
	// NoCompress writes the payload JSON without zlib.
	NoCompress bool
	// RawPayload, when non-nil, is used verbatim as the payload bytes.
	RawPayload []byte
}

// Parts is the decoded shape of an envelope, with segments already encoded.
type Parts struct {
	Header  string
	Payload string
	Sig     string
}

// Build assembles a complete envelope string.
func Build(opts Options, signer Signer) (string, error) {
	headerJSON, err := json.Marshal(opts.Header)
	if err != nil {
		return "", err
	}
	var payloadJSON []byte
	switch {
	case opts.RawPayload != nil:
		payloadJSON = opts.RawPayload
	case opts.RawClaims != nil:
		payloadJSON = opts.RawClaims
	default:
		payloadJSON, err = json.Marshal(opts.Claims)
		if err != nil {
			return "", err
		}
	}
	payload := payloadJSON
	if !opts.NoCompress && opts.RawPayload == nil {
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		if _, err := zw.Write(payloadJSON); err != nil {
			return "", err
		}
		if err := zw.Close(); err != nil {
			return "", err
		}
		payload = buf.Bytes()
	}
	h := EncodeSegment(headerJSON)
	p := EncodeSegment(payload)
	sig, err := signer.Sign([]byte(h + "." + p))
	if err != nil {
		return "", err
	}
	return h + "." + p + "." + EncodeSegment(sig), nil
}

// EncodeSegment returns the canonical unpadded URL-safe encoding of b.
func EncodeSegment(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

// DecodeSegment decodes an unpadded URL-safe segment.
func DecodeSegment(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}

// ReplaceSegment swaps one segment (0 header, 1 payload, 2 sig) of token with
// the supplied replacement string.
func ReplaceSegment(token string, index int, replacement string) string {
	segs := strings.Split(token, ".")
	segs[index] = replacement
	return strings.Join(segs, ".")
}

// NewRSAKey returns a fresh 2048-bit RSA key.
func NewRSAKey() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}

// PublicPEM renders an RSA public key as PEM.
func PublicPEM(pub *rsa.PublicKey) []byte {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
}

// Compress zlib-compresses b.
func Compress(b []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(b); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func hashFor(alg string) (func() hash.Hash, crypto.Hash, error) {
	switch alg {
	case "HS256", "RS256":
		return sha256.New, crypto.SHA256, nil
	case "HS384", "RS384":
		return sha512.New384, crypto.SHA384, nil
	case "HS512", "RS512":
		return sha512.New, crypto.SHA512, nil
	}
	return nil, 0, errUnsupported(alg)
}

type errUnsupported string

func (e errUnsupported) Error() string { return "testenv: unsupported algorithm " + string(e) }
