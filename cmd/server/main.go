// Command breakseal serves the break-glass escrow API over mTLS.
package main

import (
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"breakseal/internal/approval"
	"breakseal/internal/audit"
	"breakseal/internal/escrow"
	"breakseal/internal/service"
)

type rosterFile struct {
	Approvers []struct {
		ID        string `json:"id"`
		PublicKey string `json:"public_key"`
	} `json:"approvers"`
}

func main() {
	addr := flag.String("addr", ":8443", "listen address")
	certFile := flag.String("cert", "server.crt", "server certificate")
	keyFile := flag.String("key", "server.key", "server private key")
	clientCA := flag.String("client-ca", "clients.crt", "CA bundle used to verify client certificates")
	rosterPath := flag.String("roster", "roster.json", "approver roster file")
	auditPath := flag.String("audit", "audit.log", "audit log path")
	required := flag.Int("required", 2, "distinct approvers required to unseal")
	flag.Parse()

	auditF, err := os.OpenFile(*auditPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		log.Fatalf("audit: %v", err)
	}
	defer auditF.Close()

	roster, err := loadRoster(*rosterPath)
	if err != nil {
		log.Fatalf("roster: %v", err)
	}

	srv := service.New(service.Config{
		Store:     escrow.NewStore(),
		Approvals: escrow.NewApprovalStore(),
		Roster:    roster,
		Audit:     audit.NewFileSink(auditF),
		Required:  *required,
		Now:       time.Now,
		Logger:    log.Default(),
	})

	caPEM, err := os.ReadFile(*clientCA)
	if err != nil {
		log.Fatalf("client CA: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		log.Fatal("client CA: no certificates parsed")
	}
	cert, err := tls.LoadX509KeyPair(*certFile, *keyFile)
	if err != nil {
		log.Fatalf("server keypair: %v", err)
	}

	httpSrv := &http.Server{
		Addr:    *addr,
		Handler: srv.Handler(),
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{cert},
			ClientAuth:   tls.RequireAndVerifyClientCert,
			ClientCAs:    pool,
		},
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("breakseal listening on %s", *addr)
	log.Fatal(httpSrv.ListenAndServeTLS("", ""))
}

func loadRoster(path string) (*approval.Roster, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc rosterFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	r := approval.NewRoster()
	for _, a := range doc.Approvers {
		pub, err := base64.StdEncoding.DecodeString(a.PublicKey)
		if err != nil {
			return nil, err
		}
		if len(pub) != ed25519.PublicKeySize {
			return nil, err
		}
		r.Add(a.ID, ed25519.PublicKey(pub))
	}
	return r, nil
}
