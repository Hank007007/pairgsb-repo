// Package tlsconf assembles the tls.Config values used by leafcustody peers.
package tlsconf

import (
	"crypto/tls"
	"crypto/x509"

	"leafcustody/internal/verify"
)

// ClientOptions describes the local material a client needs to establish an
// mTLS connection.
type ClientOptions struct {
	// Roots is the trust anchor pool for the internal CA.
	Roots *x509.CertPool
	// Pins is the set of accepted peer public-key fingerprints.
	Pins *verify.PinSet
	// ServerName is the name the client expects the server to present. It is
	// also the value dialed by the transport.
	ServerName string
	// GetClientCertificate returns the client certificate to present.
	GetClientCertificate func(*tls.CertificateRequestInfo) (*tls.Certificate, error)
}

// NewClientConfig returns a tls.Config for the client side of a leafcustody
// connection.
func NewClientConfig(opts ClientOptions) *tls.Config {
	verifyConnection := func(state tls.ConnectionState) error {
		if opts.Pins == nil {
			return nil
		}
		chain := state.VerifiedChains
		if len(chain) == 0 || len(chain[0]) == 0 {
			chain = [][]*x509.Certificate{state.PeerCertificates}
		}
		return opts.Pins.VerifyPeer(chain[0], opts.Roots)
	}
	return &tls.Config{
		MinVersion:           tls.VersionTLS13,
		RootCAs:              opts.Roots,
		ServerName:           opts.ServerName,
		GetClientCertificate: opts.GetClientCertificate,
		VerifyConnection:     verifyConnection,
	}
}

// ServerOptions describes the local material a server needs to accept mTLS
// connections.
type ServerOptions struct {
	// GetCertificate returns the certificate to present to a client.
	GetCertificate func(*tls.ClientHelloInfo) (*tls.Certificate, error)
	// ClientRoots is the pool used to authenticate client certificates.
	ClientRoots *x509.CertPool
}

// NewServerConfig returns a tls.Config for the server side of a leafcustody
// connection. Clients must present a certificate issued by the internal CA.
func NewServerConfig(opts ServerOptions) *tls.Config {
	return &tls.Config{
		MinVersion:     tls.VersionTLS13,
		GetCertificate: opts.GetCertificate,
		ClientAuth:     tls.RequireAndVerifyClientCert,
		ClientCAs:      opts.ClientRoots,
	}
}
