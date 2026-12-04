package httpapi

import (
	"net/http"
	"testing"
)

func TestRegisterRejectsEquivalentHandles(t *testing.T) {
	srv := newTestServer()
	first := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle: "Stra\u00dfe",
		Email:  "a@partner.com",
	})
	if first.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want 201 (body %s)", first.Code, first.Body)
	}
	second := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle: "STRASSE",
		Email:  "b@partner.com",
	})
	if second.Code != http.StatusConflict {
		t.Fatalf("second status = %d, want 409 (body %s)", second.Code, second.Body)
	}
}

func TestRegisterRejectsReservedForms(t *testing.T) {
	srv := newTestServer()
	for _, handle := range []string{
		"\uff21\uff24\uff2d\uff29\uff2e",
		"ADM\u0130N",
		"ad\u200bmin",
	} {
		rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
			Handle: handle,
			Email:  "c@partner.com",
		})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("handle %q status = %d, want 422 (body %s)", handle, rec.Code, rec.Body)
		}
	}
}

func TestRegisterChecksWholeDomain(t *testing.T) {
	srv := newTestServer()
	for _, email := range []string{
		"alice@notpartner.com",
		"sub@sub.partner.com",
		"dot@partner.com..",
	} {
		rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
			Handle: "alice",
			Email:  email,
		})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("email %q status = %d, want 422 (body %s)", email, rec.Code, rec.Body)
		}
	}
	rec := postJSON(t, srv.Mux(), "/v1/register", registerRequest{
		Handle: "bob",
		Email:  "BOB@Partner.COM.",
	})
	if rec.Code != http.StatusCreated {
		t.Errorf("trailing-dot email status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
}

func TestInviteAppliesRegistrationRules(t *testing.T) {
	srv := newTestServer()
	cases := []struct {
		name   string
		email  string
		handle string
	}{
		{"foreign domain", "BOB@NotPartner.COM.", "admin"},
		{"reserved handle", "bob@partner.com", "admin"},
		{"reserved full-width", "bob@partner.com", "\uff21\uff24\uff2d\uff29\uff2e"},
		{"zero-width handle", "bob@partner.com", "ad\u200bmin"},
	}
	for _, tc := range cases {
		rec := postJSON(t, srv.Mux(), "/v1/invites", inviteRequest{
			Email:  tc.email,
			Handle: tc.handle,
		})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422 (body %s)", tc.name, rec.Code, rec.Body)
		}
	}
}

func TestInviteStoresNormalizedEmail(t *testing.T) {
	srv := newTestServer()
	rec := postJSON(t, srv.Mux(), "/v1/invites", inviteRequest{
		Email:  "BOB@Partner.COM.",
		Handle: "BOB",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["email"] != "bob@partner.com" {
		t.Errorf("email = %v, want bob@partner.com", body["email"])
	}
	if body["handle"] != "bob" {
		t.Errorf("handle = %v, want bob", body["handle"])
	}
}
