// Package rotate maintains the short-lived leaf certificate used by a
// workload. A background daemon watches the certificate lifetime and renews
// it ahead of expiry, publishing the replacement so that in-flight and new
// connections keep working.
package rotate

import (
	"context"
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// File names inside the material directory. These are part of the deployment
// contract and must not change.
const (
	CertFile = "tls.crt"
	KeyFile  = "tls.key"
	CAFile   = "ca.crt"
)

const defaultMaxBackoff = 5 * time.Minute

// IssueFunc signs a new leaf certificate valid for ttl and returns it together
// with the issuing CA certificate in PEM form.
type IssueFunc func(ttl time.Duration) (leaf *tls.Certificate, caPEM []byte, err error)

// Config configures a Daemon.
type Config struct {
	// Dir is the material directory holding the certificate files.
	Dir string
	// Issue obtains a freshly signed certificate.
	Issue IssueFunc
	// TTL is requested when renewing.
	TTL time.Duration
	// RenewBefore is how long before expiry a renewal is attempted.
	RenewBefore time.Duration
	// Interval is the delay between lifetime checks.
	Interval time.Duration
	// MaxBackoff caps the wait between consecutive failed renewal attempts.
	MaxBackoff time.Duration
	// Now returns the current time. Defaults to time.Now.
	Now func() time.Time
	// Logf receives lifecycle messages. May be nil.
	Logf func(format string, args ...any)
}

// Daemon owns the working certificate and renews it in the background.
type Daemon struct {
	cfg Config

	mu   sync.RWMutex
	cert *tls.Certificate
}

// New returns a Daemon and loads any certificate already present in the
// material directory.
func New(cfg Config) (*Daemon, error) {
	if cfg.Dir == "" {
		return nil, errors.New("rotate: material directory is required")
	}
	if cfg.Issue == nil {
		return nil, errors.New("rotate: issue function is required")
	}
	if cfg.TTL <= 0 {
		cfg.TTL = time.Hour
	}
	if cfg.RenewBefore <= 0 {
		cfg.RenewBefore = cfg.TTL / 3
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 10 * time.Second
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = defaultMaxBackoff
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}

	d := &Daemon{cfg: cfg}
	if _, err := os.Stat(filepath.Join(cfg.Dir, CertFile)); err == nil {
		if err := d.loadFromDisk(); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// Current returns the certificate currently published for use by new
// connections. The returned pointer is never mutated in place.
func (d *Daemon) Current() *tls.Certificate {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.cert != nil && d.cert.Leaf != nil && !d.cfg.Now().Before(d.cert.Leaf.NotAfter) {
		return nil
	}
	return d.cert
}

// Renew signs a replacement certificate, persists it to the material
// directory, and records it for publication.
func (d *Daemon) Renew() error {
	leaf, caPEM, err := d.cfg.Issue(d.cfg.TTL)
	if err != nil {
		return fmt.Errorf("rotate: issue replacement: %w", err)
	}
	if leaf == nil || leaf.Leaf == nil {
		return errors.New("rotate: issued certificate is missing parsed leaf")
	}
	if err := d.writeMaterial(leaf, caPEM); err != nil {
		return err
	}
	d.publish(leaf)
	d.cfg.Logf("rotate: wrote replacement certificate serial=%s notAfter=%s",
		leaf.Leaf.SerialNumber, leaf.Leaf.NotAfter.Format(time.RFC3339))
	return nil
}

// Run checks the certificate lifetime until ctx is cancelled. It renews the
// certificate when it is within RenewBefore of expiry.
func (d *Daemon) Run(ctx context.Context) error {
	var failures int
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		if err := d.loadFromDisk(); err != nil {
			d.cfg.Logf("rotate: reload failed: %v", err)
		}

		if d.needsRenew() {
			if err := d.Renew(); err != nil {
				failures++
				wait := d.backoff(failures)
				d.cfg.Logf("rotate: renewal failed (consecutive failure %d): %v; retrying in %s",
					failures, err, wait)
				if !d.wait(ctx, wait) {
					return nil
				}
				continue
			}
			failures = 0
		}

		if !d.wait(ctx, d.cfg.Interval) {
			return nil
		}
	}
}

// wait blocks for delay or until ctx is cancelled. It reports false when the
// context is done.
func (d *Daemon) wait(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// backoff returns the wait after failures consecutive failed attempts. The
// wait doubles with each failure and is capped at MaxBackoff.
func (d *Daemon) backoff(failures int) time.Duration {
	wait := d.cfg.Interval
	for i := 1; i < failures; i++ {
		wait *= 2
		if wait >= d.cfg.MaxBackoff {
			return d.cfg.MaxBackoff
		}
	}
	return wait
}

// Ensure issues and publishes a certificate immediately if none is loaded.
func (d *Daemon) Ensure() error {
	if d.Current() != nil {
		return nil
	}
	leaf, caPEM, err := d.cfg.Issue(d.cfg.TTL)
	if err != nil {
		return fmt.Errorf("rotate: bootstrap: %w", err)
	}
	if err := d.writeMaterial(leaf, caPEM); err != nil {
		return err
	}
	d.publish(leaf)
	return nil
}

// needsRenew reports whether the currently loaded certificate is inside the
// renewal window. A missing certificate always needs renewal.
func (d *Daemon) needsRenew() bool {
	cert := d.Current()
	if cert == nil || cert.Leaf == nil {
		return true
	}
	deadline := cert.Leaf.NotAfter.Add(-d.cfg.RenewBefore)
	return !d.cfg.Now().Before(deadline)
}

// loadFromDisk reads the working certificate from the material directory and
// publishes it.
func (d *Daemon) loadFromDisk() error {
	certPEM, err := os.ReadFile(filepath.Join(d.cfg.Dir, CertFile))
	if err != nil {
		return err
	}
	keyPEM, err := os.ReadFile(filepath.Join(d.cfg.Dir, KeyFile))
	if err != nil {
		return err
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return err
	}
	leaf, err := parseLeaf(certPEM)
	if err != nil {
		return err
	}
	pair.Leaf = leaf
	d.publish(&pair)
	return nil
}

func (d *Daemon) publish(cert *tls.Certificate) {
	d.mu.Lock()
	d.cert = cert
	d.mu.Unlock()
}

func (d *Daemon) writeMaterial(leaf *tls.Certificate, caPEM []byte) error {
	certPEM := encodeCertificates(leaf.Certificate)
	keyPEM, err := encodeKey(leaf.PrivateKey)
	if err != nil {
		return err
	}
	// Write the key first and the certificate last so the material directory
	// never presents a certificate whose matching key is not yet in place.
	if err := writeFileAtomic(filepath.Join(d.cfg.Dir, KeyFile), keyPEM, 0o600); err != nil {
		return err
	}
	if len(caPEM) > 0 {
		if err := writeFileAtomic(filepath.Join(d.cfg.Dir, CAFile), caPEM, 0o644); err != nil {
			return err
		}
	}
	if err := writeFileAtomic(filepath.Join(d.cfg.Dir, CertFile), certPEM, 0o644); err != nil {
		return err
	}
	return nil
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("rotate: create material directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("rotate: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rotate: replace %s: %w", path, err)
	}
	return nil
}

func encodeCertificates(chain [][]byte) []byte {
	var out []byte
	for _, der := range chain {
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	return out
}

func encodeKey(key crypto.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("rotate: marshal private key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

func splitCertificates(certPEM []byte) [][]byte {
	var chain [][]byte
	for {
		var block *pem.Block
		block, certPEM = pem.Decode(certPEM)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		chain = append(chain, block.Bytes)
	}
	return chain
}

func parseLeaf(certPEM []byte) (*x509.Certificate, error) {
	chain := splitCertificates(certPEM)
	if len(chain) == 0 {
		return nil, errors.New("rotate: no certificate in material")
	}
	return x509.ParseCertificate(chain[0])
}
