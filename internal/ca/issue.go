// Package ca implements the internal certificate authority used by
// leafcustody. The CA signs short-lived leaf certificates for workloads and
// enforces the SAN whitelist configured for the cluster.
package ca

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

const (
	defaultTTL       = time.Hour
	defaultClockSkew = time.Minute
	serialNumberBits = 128
)

// Identity describes the workload identity carried by a leaf certificate.
type Identity struct {
	// CommonName is the subject common name. When empty the first DNS name is
	// used instead.
	CommonName string
	// DNSNames are the subject alternative names requested for the leaf.
	DNSNames []string
	// TTL is the requested lifetime. Zero means the CA default.
	TTL time.Duration
}

// CA is an issuing certificate authority. It holds the CA certificate and the
// private key used to sign leaf certificates.
type CA struct {
	cert *x509.Certificate
	key  crypto.Signer
}

// NewCA creates a self-signed issuing CA with the given common name. The
// returned CA is suitable for signing workload leaf certificates.
func NewCA(commonName string) (*CA, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate CA key: %w", err)
	}

	serial, err := randomSerial()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: commonName, Organization: []string{"leafcustody"}},
		NotBefore:             now.Add(-defaultClockSkew),
		NotAfter:              now.Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, fmt.Errorf("create CA certificate: %w", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("parse CA certificate: %w", err)
	}
	return &CA{cert: cert, key: key}, nil
}

// Certificate returns the CA certificate.
func (c *CA) Certificate() *x509.Certificate {
	return c.cert
}

// CertPool returns a pool containing only the CA certificate. It is used as a
// trust anchor for chains issued by this CA.
func (c *CA) CertPool() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(c.cert)
	return pool
}

// CertPEM returns the CA certificate in PEM form.
func (c *CA) CertPEM() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.cert.Raw})
}

// KeyPEM returns the CA private key in PKCS#8 PEM form.
func (c *CA) KeyPEM() ([]byte, error) {
	block, err := marshalPrivateKey(c.key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(block), nil
}

// Whitelist is the set of SAN patterns a cluster permits for workload
// identities.
type Whitelist struct {
	patterns []string
}

// NewWhitelist constructs a whitelist from SAN patterns. Patterns may use a
// leading "*." wildcard.
func NewWhitelist(patterns ...string) *Whitelist {
	cleaned := make([]string, 0, len(patterns))
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		cleaned = append(cleaned, strings.ToLower(p))
	}
	return &Whitelist{patterns: cleaned}
}

// Patterns returns a copy of the configured patterns.
func (w *Whitelist) Patterns() []string {
	out := make([]string, len(w.patterns))
	copy(out, w.patterns)
	return out
}

// Allowed reports whether host is covered by the whitelist.
func (w *Whitelist) Allowed(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "" {
		return false
	}
	for _, pattern := range w.patterns {
		if pattern == host {
			return true
		}
		if !strings.HasPrefix(pattern, "*.") {
			continue
		}
		suffix := pattern[1:] // leading dot plus the suffix, e.g. ".corp.internal"
		if !strings.HasSuffix(host, suffix) {
			continue
		}
		label := host[:len(host)-len(suffix)]
		if label != "" && !strings.Contains(label, ".") {
			return true
		}
	}
	return false
}

// Issue validates the requested identity against the whitelist and returns a
// freshly signed leaf certificate. The returned tls.Certificate includes the
// parsed leaf in its Leaf field and the CA certificate in its chain.
func (c *CA) Issue(w *Whitelist, id Identity) (*tls.Certificate, error) {
	if len(id.DNSNames) == 0 {
		return nil, errors.New("ca: issue: at least one DNS name is required")
	}
	if w == nil {
		return nil, errors.New("ca: issue: whitelist is required")
	}
	for _, name := range id.DNSNames {
		if !w.Allowed(name) {
			return nil, fmt.Errorf("ca: issue: %q is not permitted by the SAN whitelist", name)
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("ca: issue: generate leaf key: %w", err)
	}
	serial, err := randomSerial()
	if err != nil {
		return nil, err
	}

	ttl := id.TTL
	if ttl <= 0 {
		ttl = defaultTTL
	}
	commonName := id.CommonName
	if commonName == "" {
		commonName = id.DNSNames[0]
	}

	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: commonName, Organization: []string{"leafcustody"}},
		NotBefore:             now.Add(-defaultClockSkew),
		NotAfter:              now.Add(ttl),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		DNSNames:              append([]string(nil), id.DNSNames...),
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, c.cert, &key.PublicKey, c.key)
	if err != nil {
		return nil, fmt.Errorf("ca: issue: sign leaf: %w", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("ca: issue: parse leaf: %w", err)
	}
	return &tls.Certificate{
		Certificate: [][]byte{der, c.cert.Raw},
		PrivateKey:  key,
		Leaf:        leaf,
	}, nil
}

func randomSerial() (*big.Int, error) {
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), serialNumberBits))
	if err != nil {
		return nil, fmt.Errorf("generate serial number: %w", err)
	}
	return serial, nil
}

func marshalPrivateKey(key crypto.Signer) (*pem.Block, error) {
	switch k := key.(type) {
	case *ecdsa.PrivateKey:
		der, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			return nil, fmt.Errorf("marshal CA key: %w", err)
		}
		return &pem.Block{Type: "PRIVATE KEY", Bytes: der}, nil
	case *rsa.PrivateKey:
		der, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			return nil, fmt.Errorf("marshal CA key: %w", err)
		}
		return &pem.Block{Type: "PRIVATE KEY", Bytes: der}, nil
	default:
		return nil, fmt.Errorf("unsupported CA key type %T", key)
	}
}
