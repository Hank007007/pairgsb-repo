// Package verify implements certificate chain validation and public-key
// fingerprint pinning for leafcustody peers.
package verify

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// Fingerprint returns the SHA-256 fingerprint of the certificate's
// DER-encoded SubjectPublicKeyInfo, as lowercase hex.
func Fingerprint(cert *x509.Certificate) (string, error) {
	if cert == nil {
		return "", errors.New("verify: fingerprint of nil certificate")
	}
	spki, err := x509.MarshalPKIXPublicKey(cert.PublicKey)
	if err != nil {
		return "", fmt.Errorf("verify: marshal public key: %w", err)
	}
	sum := sha256.Sum256(spki)
	return hex.EncodeToString(sum[:]), nil
}

// PinSet is a set of public-key fingerprints. A peer is accepted when the
// fingerprint of the certificate of the CA that issued it appears in the set.
type PinSet struct {
	pins map[string]struct{}
}

// NewPinSet builds a pin set from hex-encoded fingerprints.
func NewPinSet(fingerprints ...string) *PinSet {
	set := &PinSet{pins: make(map[string]struct{}, len(fingerprints))}
	for _, fp := range fingerprints {
		set.Add(fp)
	}
	return set
}

// Add inserts a fingerprint into the set.
func (s *PinSet) Add(fingerprint string) {
	if s.pins == nil {
		s.pins = make(map[string]struct{})
	}
	fp := normalize(fingerprint)
	if fp == "" {
		return
	}
	s.pins[fp] = struct{}{}
}

// Contains reports whether the fingerprint is present in the set.
func (s *PinSet) Contains(fingerprint string) bool {
	if s == nil {
		return false
	}
	_, ok := s.pins[normalize(fingerprint)]
	return ok
}

// Len returns the number of fingerprints in the set.
func (s *PinSet) Len() int {
	if s == nil {
		return 0
	}
	return len(s.pins)
}

// PinsFor builds the pin set that callers distribute for the issuing CA. The
// leaf certificate is accepted for call-site symmetry but its rotating public
// key is not part of the pin set: the set identifies CAs, not individual
// leaves.
func PinsFor(caCert, leafCert *x509.Certificate) *PinSet {
	set := NewPinSet()
	if caCert != nil {
		if fp, err := Fingerprint(caCert); err == nil {
			set.Add(fp)
		}
	}
	return set
}

// VerifyPeer validates the peer chain against roots and requires the peer
// certificate's issuing CA to be covered by the pin set.
func (s *PinSet) VerifyPeer(chain []*x509.Certificate, roots *x509.CertPool) error {
	if len(chain) == 0 {
		return errors.New("verify: empty peer certificate chain")
	}
	if roots == nil {
		return errors.New("verify: no root pool configured")
	}

	intermediates := x509.NewCertPool()
	for _, cert := range chain[1:] {
		intermediates.AddCert(cert)
	}

	opts := x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}
	if _, err := chain[0].Verify(opts); err != nil {
		return fmt.Errorf("verify: peer chain is not trusted: %w", err)
	}

	issuer, err := issuingCA(chain)
	if err != nil {
		return err
	}
	fp, err := Fingerprint(issuer)
	if err != nil {
		return err
	}
	if !s.Contains(fp) {
		return fmt.Errorf("verify: issuing CA public key fingerprint %s is not pinned", fp)
	}
	return nil
}

// issuingCA returns the certificate that signed the peer leaf. A peer must
// present the issuing CA certificate in its chain.
func issuingCA(chain []*x509.Certificate) (*x509.Certificate, error) {
	leaf := chain[0]
	for _, cert := range chain[1:] {
		if leaf.CheckSignatureFrom(cert) == nil {
			return cert, nil
		}
	}
	if len(chain) > 1 {
		return nil, errors.New("verify: no certificate in the peer chain signed the leaf")
	}
	return nil, errors.New("verify: peer presented a leaf without its issuing CA certificate")
}

func normalize(fingerprint string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(fingerprint), ":", ""))
}
