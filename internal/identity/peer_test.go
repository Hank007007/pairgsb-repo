package identity

import (
	"crypto/tls"
	"crypto/x509"
	"net/url"
	"testing"
)

func peerState(t *testing.T, uris ...*url.URL) *tls.ConnectionState {
	t.Helper()
	cert := &x509.Certificate{URIs: uris}
	return &tls.ConnectionState{PeerCertificates: []*x509.Certificate{cert}}
}

func TestFromPeerReturnsSPIFFEIdentity(t *testing.T) {
	u, err := url.Parse("spiffe://cluster.local/ns/payments/sa/checkout")
	if err != nil {
		t.Fatal(err)
	}
	got, err := FromPeer(peerState(t, u))
	if err != nil {
		t.Fatalf("FromPeer: %v", err)
	}
	if want := "spiffe://cluster.local/ns/payments/sa/checkout"; got.Workload != want {
		t.Fatalf("Workload = %q, want %q", got.Workload, want)
	}
}

func TestFromPeerWithoutCertificate(t *testing.T) {
	if _, err := FromPeer(nil); err == nil {
		t.Fatal("expected an error for a nil connection state")
	}
}

func TestFromPeerWithoutSPIFFESAN(t *testing.T) {
	u, err := url.Parse("https://example.com/service")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FromPeer(peerState(t, u)); err == nil {
		t.Fatal("expected an error when no SPIFFE SAN is present")
	}
}
