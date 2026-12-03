package tlsconf

import (
	"crypto/tls"
	"net"
	"testing"
	"time"

	"leafcustody/internal/ca"
	"leafcustody/internal/verify"
)

func TestServerAndClientHandshake(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	whitelist := ca.NewWhitelist("*.corp.internal")
	serverLeaf, err := authority.Issue(whitelist, ca.Identity{DNSNames: []string{"api.corp.internal"}, TTL: time.Hour})
	if err != nil {
		t.Fatalf("issue server cert: %v", err)
	}
	clientLeaf, err := authority.Issue(whitelist, ca.Identity{DNSNames: []string{"client.corp.internal"}, TTL: time.Hour})
	if err != nil {
		t.Fatalf("issue client cert: %v", err)
	}

	pins := verify.NewPinSet()
	fp, err := verify.Fingerprint(authority.Certificate())
	if err != nil {
		t.Fatalf("fingerprint CA: %v", err)
	}
	pins.Add(fp)

	serverCfg := NewServerConfig(ServerOptions{
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return serverLeaf, nil
		},
		ClientRoots: authority.CertPool(),
	})
	clientCfg := NewClientConfig(ClientOptions{
		Roots:      authority.CertPool(),
		Pins:       pins,
		ServerName: "api.corp.internal",
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return clientLeaf, nil
		},
	})

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	errCh := make(chan error, 1)
	go func() {
		tlsServer := tls.Server(serverConn, serverCfg)
		errCh <- tlsServer.Handshake()
	}()

	tlsClient := tls.Client(clientConn, clientCfg)
	if err := tlsClient.Handshake(); err != nil {
		t.Fatalf("client handshake: %v", err)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("server handshake: %v", err)
	}
	state := tlsClient.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		t.Fatal("client saw no peer certificates")
	}
}

func TestServerConfigRequiresClientCert(t *testing.T) {
	authority, err := ca.NewCA("leafcustody test CA")
	if err != nil {
		t.Fatalf("NewCA: %v", err)
	}
	cfg := NewServerConfig(ServerOptions{
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return nil, nil
		},
		ClientRoots: authority.CertPool(),
	})
	if cfg.ClientAuth != tls.RequireAndVerifyClientCert {
		t.Fatalf("ClientAuth = %v, want RequireAndVerifyClientCert", cfg.ClientAuth)
	}
	if cfg.ClientCAs == nil {
		t.Fatal("ClientCAs is nil")
	}
}
