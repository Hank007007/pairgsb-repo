// Command credlease-vend-keygen writes a local dev CA plus a server certificate
// and a sample client certificate carrying a SPIFFE URI SAN.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	out := flag.String("out", "tmp/tls", "output directory")
	workload := flag.String("workload", "db-readonly@ns", "workload identity, used as the client DNS SAN")
	uriWorkload := flag.String("uri-workload", "", "additional SPIFFE URI SAN workload identity for the client")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fatal(err)
	}
	caKey, caCert := newCA()
	writePEM(filepath.Join(*out, "ca.pem"), "CERTIFICATE", caCert.Raw)

	serverKey, serverCert := issue(caCert, caKey, "credlease-vend", []string{"localhost"}, nil)
	writePEM(filepath.Join(*out, "server.pem"), "CERTIFICATE", serverCert.Raw)
	writeKey(filepath.Join(*out, "server-key.pem"), serverKey)

	var uris []*url.URL
	if *uriWorkload != "" {
		spiffe, err := url.Parse("spiffe://prod/db/" + *uriWorkload)
		if err != nil {
			fatal(err)
		}
		uris = append(uris, spiffe)
	}
	clientKey, clientCert := issue(caCert, caKey, "client", []string{workloadToDNS(*workload)}, uris)
	writePEM(filepath.Join(*out, "client.pem"), "CERTIFICATE", clientCert.Raw)
	writeKey(filepath.Join(*out, "client-key.pem"), clientKey)

	fmt.Printf("wrote CA, server and client material to %s\n", *out)
	fmt.Printf("client workload identity: %s\n", *workload)
	if *uriWorkload != "" {
		fmt.Printf("client SPIFFE URI SAN:    %s\n", *uriWorkload)
	}
}

// workloadToDNS renders <name>@<namespace> as <name>.<namespace> for use in a
// DNS SAN.
func workloadToDNS(workload string) string {
	at := strings.LastIndex(workload, "@")
	if at < 0 {
		return workload
	}
	return workload[:at] + "." + workload[at+1:]
}

func newCA() (*ecdsa.PrivateKey, *x509.Certificate) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "credlease-vend dev CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		fatal(err)
	}
	return key, cert
}

func issue(ca *x509.Certificate, caKey *ecdsa.PrivateKey, cn string, dns []string, uris []*url.URL) (*ecdsa.PrivateKey, *x509.Certificate) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fatal(err)
	}
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(12 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:     dns,
		URIs:         uris,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		fatal(err)
	}
	return key, cert
}

func writePEM(path, blockType string, der []byte) {
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der}), 0o644); err != nil {
		fatal(err)
	}
}

func writeKey(path string, key *ecdsa.PrivateKey) {
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		fatal(err)
	}
	writePEM(path, "EC PRIVATE KEY", der)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "keygen:", err)
	os.Exit(1)
}
