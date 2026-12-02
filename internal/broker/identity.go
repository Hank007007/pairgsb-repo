package broker

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/url"
	"strings"
)

// Identity is the workload identity derived from a client certificate (§2.2).
type Identity struct {
	Workload string
	SPIFFE   string
	Source   string
}

// ErrNoIdentity is returned when a certificate carries nothing usable as a
// workload identity.
var ErrNoIdentity = fmt.Errorf("broker: client certificate carries no usable workload identity")

// IdentityFromTLS derives the workload identity from a verified TLS connection
// state.
func IdentityFromTLS(state *tls.ConnectionState) (Identity, error) {
	if state == nil || len(state.PeerCertificates) == 0 {
		return Identity{}, ErrNoIdentity
	}
	return IdentityFromCert(state.PeerCertificates[0])
}

// IdentityFromCert derives the workload identity from a single certificate.
func IdentityFromCert(cert *x509.Certificate) (Identity, error) {
	if cert == nil {
		return Identity{}, ErrNoIdentity
	}
	if len(cert.URIs) > 0 {
		for _, uri := range cert.URIs {
			workload, spiffe, ok := workloadFromURI(uri)
			if ok {
				return Identity{Workload: workload, SPIFFE: spiffe, Source: "uri-san"}, nil
			}
		}
		return Identity{}, ErrNoIdentity
	}
	for _, name := range cert.DNSNames {
		if workload, ok := workloadFromDNS(name); ok {
			return Identity{Workload: workload, Source: "dns-san"}, nil
		}
	}
	return Identity{}, ErrNoIdentity
}

func workloadFromURI(uri *url.URL) (string, string, bool) {
	if uri == nil || uri.Scheme != "spiffe" || uri.Host == "" {
		return "", "", false
	}
	path := strings.TrimPrefix(uri.Path, "/")
	if path == "" {
		return "", "", false
	}
	parts := strings.Split(path, "/")
	segment := parts[len(parts)-1]
	if segment == "" || !validWorkload(segment) {
		return "", "", false
	}
	return segment, uri.String(), true
}

func validWorkload(workload string) bool {
	at := strings.IndexByte(workload, '@')
	return at > 0 && at < len(workload)-1 && strings.Count(workload, "@") == 1
}

func workloadFromDNS(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	idx := strings.Index(name, ".")
	if idx <= 0 || idx == len(name)-1 {
		return "", false
	}
	return name[:idx] + "@" + name[idx+1:], true
}

// principalAllowed reports whether identity may use role per §2.3. Matching is
// on the full workload identity; a lone "*" allows any recognised identity.
func principalAllowed(identity string, allowed []string) bool {
	if identity == "" {
		return false
	}
	for _, entry := range allowed {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if entry == "*" {
			return true
		}
		if identity == entry {
			return true
		}
	}
	return false
}
