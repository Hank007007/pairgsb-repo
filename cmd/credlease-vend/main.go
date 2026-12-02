// Command credlease-vend serves the lease API over mutual TLS.
package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"credlease-vend/internal/broker"
	"credlease-vend/internal/policy"
	"credlease-vend/internal/store"
)

type server struct {
	broker *broker.Broker
	log    *log.Logger
}

type issueRequest struct {
	Role string `json:"role"`
	TTL  string `json:"ttl"`
}

type renewRequest struct {
	TTL string `json:"ttl"`
}

type errorBody struct {
	Error string `json:"error"`
}

func main() {
	addr := flag.String("addr", ":8443", "listen address")
	policyDir := flag.String("policy-dir", "config/policies", "directory of role policy YAML files")
	certFile := flag.String("tls-cert", "", "server certificate PEM (required)")
	keyFile := flag.String("tls-key", "", "server private key PEM (required)")
	clientCA := flag.String("client-ca", "", "client CA bundle PEM (required)")
	flag.Parse()

	logger := log.New(os.Stdout, "credlease-vend ", log.LstdFlags|log.LUTC)

	policies := policy.NewStore()
	if err := policies.LoadDirectory(*policyDir); err != nil {
		logger.Fatalf("load policies: %v", err)
	}
	adapters := store.NewRegistry()
	adapters.Register(store.NewStubAdapter("primary"))
	adapters.Register(store.NewStubAdapter("analytics"))

	srv := &server{broker: broker.New(policies, adapters, store.NewCache()), log: logger}

	tlsCfg, err := serverTLS(*certFile, *keyFile, *clientCA)
	if err != nil {
		logger.Fatalf("tls: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/v1/leases", srv.handleIssue)
	mux.HandleFunc("/v1/leases/", srv.handleLeaseAction)

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		TLSConfig:         tlsCfg,
		ReadHeaderTimeout: 10 * time.Second,
	}
	logger.Printf("listening on %s (policy revision %s)", *addr, policies.Snapshot().Revision())
	if err := httpSrv.ListenAndServeTLS("", ""); err != nil {
		logger.Fatalf("serve: %v", err)
	}
}

func serverTLS(certFile, keyFile, clientCA string) (*tls.Config, error) {
	if certFile == "" || keyFile == "" || clientCA == "" {
		return nil, fmt.Errorf("--tls-cert, --tls-key and --client-ca are required")
	}
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}
	caPEM, err := os.ReadFile(clientCA)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("no certificates found in %s", clientCA)
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
		MinVersion:   tls.VersionTLS13,
	}, nil
}

func (s *server) handleIssue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorBody{Error: "method not allowed"})
		return
	}
	identity, err := broker.IdentityFromTLS(r.TLS)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "unauthenticated"})
		return
	}
	var body issueRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid request body"})
		return
	}
	req := broker.Request{Role: strings.TrimSpace(body.Role)}
	if strings.TrimSpace(body.TTL) != "" {
		ttl, err := time.ParseDuration(strings.TrimSpace(body.TTL))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid ttl"})
			return
		}
		req.TTL = ttl
		req.TTLSet = true
	}
	lease, err := s.broker.Issue(identity, req)
	if err != nil {
		writeBrokerError(w, err)
		return
	}
	s.log.Printf("issued %s role=%s identity=%s ttl=%s", lease.ID, lease.Role, identity.Workload, lease.TTL)
	writeJSON(w, http.StatusCreated, lease)
}

func (s *server) handleLeaseAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorBody{Error: "method not allowed"})
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/v1/leases/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 2 || parts[0] == "" {
		writeJSON(w, http.StatusNotFound, errorBody{Error: "not found"})
		return
	}
	id, action := parts[0], parts[1]
	switch action {
	case "renew":
		identity, err := broker.IdentityFromTLS(r.TLS)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, errorBody{Error: "unauthenticated"})
			return
		}
		lease, ok := s.broker.Lookup(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, errorBody{Error: "lease not found"})
			return
		}
		if lease.Identity != identity.Workload {
			writeJSON(w, http.StatusForbidden, errorBody{Error: "lease belongs to another identity"})
			return
		}
		var body renewRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid request body"})
			return
		}
		req := broker.RenewRequest{}
		if strings.TrimSpace(body.TTL) != "" {
			ttl, err := time.ParseDuration(strings.TrimSpace(body.TTL))
			if err != nil {
				writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid ttl"})
				return
			}
			req.TTL = ttl
			req.TTLSet = true
		}
		out, err := s.broker.Renew(id, req)
		if err != nil {
			writeBrokerError(w, err)
			return
		}
		s.log.Printf("renewed %s role=%s ttl=%s", out.ID, out.Role, out.TTL)
		writeJSON(w, http.StatusOK, out)
	case "revoke":
		if err := s.broker.Revoke(id); err != nil {
			writeBrokerError(w, err)
			return
		}
		s.log.Printf("revoked %s", id)
		writeJSON(w, http.StatusOK, map[string]string{"status": "revoked", "lease_id": id})
	default:
		writeJSON(w, http.StatusNotFound, errorBody{Error: "not found"})
	}
}

func writeBrokerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, broker.ErrRoleNotFound), errors.Is(err, broker.ErrLeaseNotFound):
		writeJSON(w, http.StatusNotFound, errorBody{Error: err.Error()})
	case errors.Is(err, broker.ErrNotAuthorized), errors.Is(err, broker.ErrRenewDisabled):
		writeJSON(w, http.StatusForbidden, errorBody{Error: err.Error()})
	case errors.Is(err, broker.ErrQuotaExceeded):
		writeJSON(w, http.StatusTooManyRequests, errorBody{Error: err.Error()})
	case errors.Is(err, broker.ErrInvalidTTL):
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, errorBody{Error: err.Error()})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
