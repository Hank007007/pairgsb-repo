package service

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"breakseal/internal/approval"
	"breakseal/internal/audit"
	"breakseal/internal/escrow"
)

type harness struct {
	t      *testing.T
	srv    *Server
	roster *approval.Roster
	keys   map[string]ed25519.PrivateKey
	now    time.Time
}

func newHarness(t *testing.T, approvers ...string) *harness {
	t.Helper()
	roster := approval.NewRoster()
	keys := make(map[string]ed25519.PrivateKey, len(approvers))
	for _, id := range approvers {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		roster.Add(id, pub)
		keys[id] = priv
	}
	h := &harness{
		t:      t,
		roster: roster,
		keys:   keys,
		now:    time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC),
	}
	h.srv = New(Config{
		Store:     escrow.NewStore(),
		Approvals: escrow.NewApprovalStore(),
		Roster:    roster,
		Audit:     audit.NewFileSink(io.Discard),
		Required:  2,
		Now:       func() time.Time { return h.now },
		Logger:    log.New(io.Discard, "", 0),
	})
	return h
}

func (h *harness) seal(id, secret string) int {
	h.t.Helper()
	body, _ := json.Marshal(map[string]any{"id": id, "secret": secret})
	rec := h.do(withCert(nil, "operator"), http.MethodPost, "/v1/escrows", body)
	if rec.Code != http.StatusCreated {
		h.t.Fatalf("seal: status = %d body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		h.t.Fatal(err)
	}
	return resp.Version
}

func (h *harness) token(approver, requestID, id string, version int) string {
	h.t.Helper()
	a := approval.Sign(approval.Approval{
		Approver:     approver,
		RequestID:    requestID,
		CredentialID: id,
		Version:      version,
		IssuedAt:     h.now,
	}, h.keys[approver])
	tok, err := approval.Encode(a)
	if err != nil {
		h.t.Fatal(err)
	}
	return tok
}

func (h *harness) approve(approver, requestID, id string, version int) *httptest.ResponseRecorder {
	h.t.Helper()
	body, _ := json.Marshal(map[string]any{
		"token":         h.token(approver, requestID, id, version),
		"credential_id": id,
		"version":       version,
	})
	return h.do(withCert(nil, approver), http.MethodPost, "/v1/approvals", body)
}

func (h *harness) unseal(id string, version int, query string, approver string) *httptest.ResponseRecorder {
	h.t.Helper()
	body, _ := json.Marshal(map[string]any{"id": id, "version": version})
	return h.do(withCert(nil, approver), http.MethodPost, "/v1/escrows/unseal"+query, body)
}

func (h *harness) do(req *http.Request, method, path string, body []byte) *httptest.ResponseRecorder {
	h.t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if req != nil && req.TLS != nil {
		r.TLS = req.TLS
	}
	rec := httptest.NewRecorder()
	h.srv.Handler().ServeHTTP(rec, r)
	return rec
}

// withCert attaches a client certificate carrying the given common name, so
// handlers see an authenticated peer just as they would after TLS termination.
func withCert(r *http.Request, commonName string) *http.Request {
	if r == nil {
		r = httptest.NewRequest(http.MethodGet, "/", nil)
	}
	r.TLS = &tls.ConnectionState{
		PeerCertificates: []*x509.Certificate{{
			Subject:      pkix.Name{CommonName: commonName},
			SerialNumber: big.NewInt(1),
		}},
	}
	return r
}

func TestSealAndUnsealHappyPath(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")

	if rec := h.approve("alice", "r-1", "db-root", version); rec.Code != http.StatusCreated {
		t.Fatalf("alice approval: status = %d body = %s", rec.Code, rec.Body.String())
	}
	if rec := h.approve("bob", "r-2", "db-root", version); rec.Code != http.StatusCreated {
		t.Fatalf("bob approval: status = %d body = %s", rec.Code, rec.Body.String())
	}

	rec := h.unseal("db-root", version, "?consume=1", "operator")
	if rec.Code != http.StatusOK {
		t.Fatalf("unseal: status = %d body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Credential string `json:"credential"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Credential != "s3cret" {
		t.Fatalf("credential = %q; want %q", resp.Credential, "s3cret")
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestUnsealWithConsumeThenUsed(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")
	h.approve("alice", "r-1", "db-root", version)
	h.approve("bob", "r-2", "db-root", version)

	if rec := h.unseal("db-root", version, "?consume=1", "operator"); rec.Code != http.StatusOK {
		t.Fatalf("first unseal: status = %d", rec.Code)
	}
	if rec := h.unseal("db-root", version, "?consume=1", "operator"); rec.Code != http.StatusConflict {
		t.Fatalf("second unseal: status = %d; want %d", rec.Code, http.StatusConflict)
	}
}

func TestUnsealWithoutQuorum(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")
	h.approve("alice", "r-1", "db-root", version)

	rec := h.unseal("db-root", version, "?consume=1", "operator")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusForbidden)
	}
	if strings.Contains(rec.Body.String(), "s3cret") {
		t.Fatal("denied response leaked the credential")
	}
}

func TestApprovalForUnknownVersionRejected(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	h.seal("db-root", "s3cret")

	rec := h.approve("alice", "r-1", "db-root", 7)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusNotFound)
	}
}

func TestSealRequiresFields(t *testing.T) {
	h := newHarness(t, "alice")
	rec := h.do(withCert(nil, "operator"), http.MethodPost, "/v1/escrows", []byte(`{"id":"db-root"}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := newHarness(t, "alice")
	rec := h.do(nil, http.MethodGet, "/v1/escrows", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
