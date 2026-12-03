package rotate

import (
	"context"
	"crypto/tls"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"leafcustody/internal/ca"
)

func newIssueFunc(t *testing.T, authority *ca.CA) IssueFunc {
	t.Helper()
	whitelist := ca.NewWhitelist("*.corp.internal")
	return func(ttl time.Duration) (*tls.Certificate, []byte, error) {
		leaf, err := authority.Issue(whitelist, ca.Identity{DNSNames: []string{"api.corp.internal"}, TTL: ttl})
		if err != nil {
			return nil, nil, err
		}
		return leaf, authority.CertPEM(), nil
	}
}

func TestEnsureWritesMaterialAndPublishes(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	dir := t.TempDir()
	daemon, err := New(Config{
		Dir:   dir,
		Issue: newIssueFunc(t, authority),
		TTL:   time.Hour,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := daemon.Ensure(); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if daemon.Current() == nil {
		t.Fatal("Current is nil after Ensure")
	}
	for _, name := range []string{CertFile, KeyFile, CAFile} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("material file %s missing: %v", name, err)
		}
	}
}

func TestRenewWritesNewMaterial(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	dir := t.TempDir()
	daemon, err := New(Config{
		Dir:         dir,
		Issue:       newIssueFunc(t, authority),
		TTL:         time.Hour,
		RenewBefore: 20 * time.Minute,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := daemon.Ensure(); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	before := daemon.Current().Leaf.SerialNumber

	if err := daemon.Renew(); err != nil {
		t.Fatalf("Renew: %v", err)
	}

	certPEM, err := os.ReadFile(filepath.Join(dir, CertFile))
	if err != nil {
		t.Fatalf("read material: %v", err)
	}
	keyPEM, err := os.ReadFile(filepath.Join(dir, KeyFile))
	if err != nil {
		t.Fatalf("read key: %v", err)
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("material does not form a key pair: %v", err)
	}
	leaf, err := parseLeaf(certPEM)
	if err != nil {
		t.Fatalf("parse material leaf: %v", err)
	}
	if leaf.SerialNumber.Cmp(before) == 0 {
		t.Fatal("renewed certificate reused the previous serial number")
	}
	if len(pair.Certificate) != 2 {
		t.Fatalf("material chain length = %d, want 2", len(pair.Certificate))
	}
}

func TestRunRenewsAndStops(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	dir := t.TempDir()
	daemon, err := New(Config{
		Dir:         dir,
		Issue:       newIssueFunc(t, authority),
		TTL:         time.Hour,
		RenewBefore: 20 * time.Minute,
		Interval:    5 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = daemon.Run(ctx)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for daemon.Current() == nil {
		if time.Now().After(deadline) {
			cancel()
			<-done
			t.Fatal("daemon did not publish a certificate")
		}
		time.Sleep(2 * time.Millisecond)
	}
	cancel()
	<-done
	if daemon.Current() == nil {
		t.Fatal("Current is nil after shutdown")
	}
}

func TestCurrentIsSafeForConcurrentReaders(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	daemon, err := New(Config{
		Dir:   t.TempDir(),
		Issue: newIssueFunc(t, authority),
		TTL:   time.Hour,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := daemon.Ensure(); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if cert := daemon.Current(); cert == nil || cert.Leaf == nil {
					t.Error("Current returned an incomplete certificate")
					return
				}
			}
		}()
	}
	wg.Wait()
}
