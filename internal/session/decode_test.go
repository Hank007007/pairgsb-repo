package session

import (
	"strings"
	"testing"
	"time"

	"claimthaw/internal/envelope"
	"claimthaw/internal/keys"
	"claimthaw/internal/testenv"
)

var baseClaims = map[string]any{
	"sub":    "alice",
	"tenant": "acme",
	"iat":    1700000000,
	"exp":    4102444800,
}

func newRegistry(t *testing.T, key envelope.Key) *keys.Registry {
	t.Helper()
	r := keys.New()
	if err := r.Add(key); err != nil {
		t.Fatalf("Add: %v", err)
	}
	return r
}

func TestOpenHMAC(t *testing.T) {
	secret := []byte("top-secret")
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: baseClaims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Alg: "HS256", Secret: secret})
	sess, err := Open(token, reg, envelope.DefaultLimits)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if sess.Subject != "alice" || sess.Tenant != "acme" {
		t.Fatalf("session = %+v", sess)
	}
	if sess.Issuer != "acme" || sess.KeyID != "v1" {
		t.Fatalf("session = %+v", sess)
	}
	if sess.IssuedAt.Unix() != 1700000000 {
		t.Fatalf("IssuedAt = %v", sess.IssuedAt)
	}
	if sess.ExpiresAt.Unix() != 4102444800 {
		t.Fatalf("ExpiresAt = %v", sess.ExpiresAt)
	}
}

func TestOpenRSA(t *testing.T) {
	priv, err := testenv.NewRSAKey()
	if err != nil {
		t.Fatalf("NewRSAKey: %v", err)
	}
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "r1", Issuer: "acme", Alg: "RS256"},
		Claims: baseClaims,
	}, testenv.RSASigner{Algorithm: "RS256", Key: priv})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "r1", Alg: "RS256", Public: &priv.PublicKey})
	sess, err := Open(token, reg, envelope.DefaultLimits)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if sess.Subject != "alice" {
		t.Fatalf("session = %+v", sess)
	}
}

func TestOpenDefaultsTenantToIssuer(t *testing.T) {
	secret := []byte("s")
	claims := map[string]any{"sub": "bob", "exp": 4102444800}
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "globex", Alg: "HS256"},
		Claims: claims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	reg := newRegistry(t, envelope.Key{Issuer: "globex", KID: "v1", Secret: secret})
	sess, err := Open(token, reg, envelope.DefaultLimits)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if sess.Tenant != "globex" {
		t.Fatalf("Tenant = %q", sess.Tenant)
	}
}

func TestOpenRejectsExpired(t *testing.T) {
	secret := []byte("s")
	claims := map[string]any{"sub": "alice", "exp": time.Now().Add(-time.Hour).Unix()}
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: claims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: secret})
	if _, err := Open(token, reg, envelope.DefaultLimits); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestOpenRejectsNotYetValid(t *testing.T) {
	secret := []byte("s")
	claims := map[string]any{"sub": "alice", "nbf": time.Now().Add(time.Hour).Unix()}
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: claims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: secret})
	if _, err := Open(token, reg, envelope.DefaultLimits); err == nil {
		t.Fatal("expected token to be rejected before nbf")
	}
}

func TestOpenRejectsBadSignature(t *testing.T) {
	secret := []byte("s")
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: baseClaims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: []byte("different")})
	if _, err := Open(token, reg, envelope.DefaultLimits); err == nil {
		t.Fatal("expected signature failure")
	}
}

func TestOpenRejectsWrongSegmentCount(t *testing.T) {
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: []byte("s")})
	for _, tok := range []string{"", "a.b", "a.b.c.d", strings.Repeat("x", 10)} {
		if _, err := Open(tok, reg, envelope.DefaultLimits); err == nil {
			t.Fatalf("expected error for %q", tok)
		}
	}
}

func TestDecodeEnvelopeReturnsHeader(t *testing.T) {
	secret := []byte("s")
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: baseClaims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	h, err := DecodeEnvelope(token)
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	if h.KID != "v1" || h.Issuer != "acme" || h.Alg != "HS256" {
		t.Fatalf("header = %+v", h)
	}
}

func TestParseUnverified(t *testing.T) {
	secret := []byte("s")
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: baseClaims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	claims, err := ParseUnverified(token, envelope.DefaultLimits)
	if err != nil {
		t.Fatalf("ParseUnverified: %v", err)
	}
	if claims["sub"] != "alice" {
		t.Fatalf("claims = %#v", claims)
	}
}

func TestOpenCompressedPayload(t *testing.T) {
	secret := []byte("s")
	big := strings.Repeat("padding-", 512)
	claims := map[string]any{"sub": "alice", "note": big}
	token, err := testenv.Build(testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: claims,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: secret})
	sess, err := Open(token, reg, envelope.DefaultLimits)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if sess.Claims["note"] != big {
		t.Fatal("note claim did not round-trip")
	}
}
