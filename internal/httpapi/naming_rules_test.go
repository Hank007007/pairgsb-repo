package httpapi

import (
	"net/http"
	"testing"
)

func TestRegisterCaseFoldConflict(t *testing.T) {
	srv := newTestServer()
	first := registerRequest{Handle: "Stra\u00dfe", Email: "a@partner.com"}
	if rec := postJSON(t, srv.Mux(), "/v1/register", first); rec.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	second := registerRequest{Handle: "STRASSE", Email: "b@partner.com"}
	if rec := postJSON(t, srv.Mux(), "/v1/register", second); rec.Code != http.StatusConflict {
		t.Fatalf("second status = %d, want 409 (body %s)", rec.Code, rec.Body)
	}
}

func TestRegisterRejectsReservedNormalizedVariants(t *testing.T) {
	for _, handle := range []string{
		"\uff21\uff24\uff2d\uff29\uff2e", // full-width ＡＤＭＩＮ
		"ADM\u0130N",                     // capital dotted I
	} {
		srv := newTestServer()
		rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
			Handle: handle,
			Email:  "a@partner.com",
		})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("handle %q status = %d, want 422 (body %s)", handle, rec.Code, rec.Body)
		}
		if body := decode(t, rec); body["error"] != "reserved" {
			t.Errorf("handle %q error = %v, want reserved", handle, body["error"])
		}
	}
}

func TestRegisterRejectsZeroWidthHandle(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle: "ad\u200bmin",
		Email:  "a@partner.com",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422 (body %s)", rec.Code, rec.Body)
	}
}

func TestRegisterDomainIsWholeName(t *testing.T) {
	for _, domain := range []string{"notpartner.com", "sub.partner.com"} {
		srv := newTestServer()
		rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
			Handle: "alice",
			Email:  "alice@" + domain,
		})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("domain %q status = %d, want 422 (body %s)", domain, rec.Code, rec.Body)
		}
	}
}

func TestRegisterAcceptsSingleTrailingDot(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle: "bob",
		Email:  "bob@partner.com.",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
}

func TestInviteRejectsRegistrationViolations(t *testing.T) {
	cases := []struct {
		name string
		req  inviteRequest
	}{
		{"bad domain", inviteRequest{Email: "bob@notpartner.com", Handle: "bob"}},
		{"reserved handle", inviteRequest{Email: "bob@partner.com", Handle: "admin"}},
		{"zero-width handle", inviteRequest{Email: "bob@partner.com", Handle: "ad\u200bmin"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer()
			rec := postJSON(t, srv.Mux(), "/v1/invites", tc.req)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422 (body %s)", rec.Code, rec.Body)
			}
		})
	}
}

func TestInviteStoredEmailUsesCanonicalDomain(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/invites", inviteRequest{Email: "Carol@Partner.COM."})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	if body := decode(t, rec); body["email"] != "Carol@partner.com" {
		t.Errorf("email = %v, want Carol@partner.com", body["email"])
	}
}
