package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer() *Server {
	return New([]string{"partner.com", "example.org"})
}

func postJSON(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(data))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return out
}

func TestRegisterCreatesAccount(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle:      "alice",
		DisplayName: "Alice",
		Email:       "alice@partner.com",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
	}
	body := decode(t, rec)
	if got := body["key"]; got != "alice@accounts.foldlatch.test" {
		t.Errorf("key = %v, want alice@accounts.foldlatch.test", got)
	}
	if got := body["handle"]; got != "alice" {
		t.Errorf("handle = %v, want alice", got)
	}
}

func TestRegisterConflictsOnRepeat(t *testing.T) {
	srv := newTestServer()
	req := registerRequest{Handle: "alice", Email: "alice@partner.com"}
	if rec := postJSON(t, srv.Mux(), "/v1/register", req); rec.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want 201", rec.Code)
	}
	rec := postJSON(t, srv.Mux(), "/v1/register", req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second status = %d, want %d", rec.Code, http.StatusConflict)
	}
}

func TestRegisterRejectsControlCharacter(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle: "ali\tce",
		Email:  "alice@partner.com",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
}

func TestRegisterRejectsUnknownDomain(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle: "alice",
		Email:  "alice@unlisted.test",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	if body := decode(t, rec); body["error"] != "domain_not_allowed" {
		t.Errorf("error = %v, want domain_not_allowed", body["error"])
	}
}

func TestInviteCreatesPendingInvitation(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/invites", inviteRequest{
		Email:  "bob@partner.com",
		Handle: "bob",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["status"] != "pending" {
		t.Errorf("status = %v, want pending", body["status"])
	}
	if body["email"] != "bob@partner.com" {
		t.Errorf("email = %v, want bob@partner.com", body["email"])
	}
	if body["handle"] != "bob" {
		t.Errorf("handle = %v, want bob", body["handle"])
	}
}

func TestInviteWithoutHandle(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/invites", inviteRequest{Email: "carol@example.org"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	if body := decode(t, rec); body["email"] != "carol@example.org" {
		t.Errorf("email = %v, want carol@example.org", body["email"])
	}
}

func TestInviteRejectsMalformedEmail(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/invites", inviteRequest{Email: "not-an-address"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
}
