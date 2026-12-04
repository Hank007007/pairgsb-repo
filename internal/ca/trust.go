package ca

import (
	"bytes"
	"fmt"

	"golang.org/x/crypto/ssh"
)

// TrustStore holds the CA public keys the bastion accepts as issuers of user
// certificates.
type TrustStore struct {
	keys []ssh.PublicKey
}

// NewTrustStore builds a trust store from the given CA public keys.
func NewTrustStore(keys ...ssh.PublicKey) *TrustStore {
	return &TrustStore{keys: append([]ssh.PublicKey(nil), keys...)}
}

// Trusted reports whether key belongs to a configured CA.
func (t *TrustStore) Trusted(key ssh.PublicKey) bool {
	if key == nil {
		return false
	}
	for _, k := range t.keys {
		if k != nil && bytes.Equal(k.Marshal(), key.Marshal()) {
			return true
		}
	}
	return false
}

// Keys returns a copy of the configured CA public keys.
func (t *TrustStore) Keys() []ssh.PublicKey {
	return append([]ssh.PublicKey(nil), t.keys...)
}

// ParseUserCert parses a marshalled user certificate.
func ParseUserCert(wire []byte) (*ssh.Certificate, error) {
	key, err := ssh.ParsePublicKey(wire)
	if err != nil {
		return nil, fmt.Errorf("ca: parse certificate: %w", err)
	}
	cert, ok := key.(*ssh.Certificate)
	if !ok {
		return nil, fmt.Errorf("ca: parse certificate: not a certificate")
	}
	return cert, nil
}
