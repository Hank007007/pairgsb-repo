// Package identity extracts the two identities proxident works with: the
// workload identity carried by the mTLS peer certificate and the optional
// end-user identity carried by an upstream-issued JWT.
package identity

import (
	"crypto/tls"
	"errors"
	"net/http"
	"strings"
)

// Identity is one authenticated principal.
//
// Workload is the SPIFFE ID of the calling workload. User and Roles are only
// populated when a user JWT was presented and accepted.
type Identity struct {
	Workload string
	User     string
	Roles    []string
}

// ErrNoPeerIdentity is returned when the TLS connection does not carry a
// certificate with a SPIFFE URI SAN.
var ErrNoPeerIdentity = errors.New("identity: no verifiable peer identity")

// FromPeer returns the workload identity carried by the peer certificate of
// an established mTLS connection. Only the URI SAN of the leaf certificate is
// considered; other certificate fields and request headers are not.
func FromPeer(state *tls.ConnectionState) (Identity, error) {
	if state == nil || len(state.PeerCertificates) == 0 {
		return Identity{}, ErrNoPeerIdentity
	}
	leaf := state.PeerCertificates[0]
	for _, uri := range leaf.URIs {
		if uri != nil && uri.Scheme == "spiffe" {
			return Identity{Workload: uri.String()}, nil
		}
	}
	return Identity{}, ErrNoPeerIdentity
}

// FromHeader reads the workload identity hint a caller placed in the
// x-client-id request header. It performs no verification.
func FromHeader(r *http.Request) Identity {
	if r == nil {
		return Identity{}
	}
	return Identity{Workload: strings.TrimSpace(r.Header.Get("x-client-id"))}
}

// HasRole reports whether roles contains want.
func HasRole(roles []string, want string) bool {
	for _, r := range roles {
		if r == want {
			return true
		}
	}
	return false
}
