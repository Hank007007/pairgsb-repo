package session

import (
	"crypto/x509"
	"errors"
	"strings"
	"testing"

	"claimthaw/internal/envelope"
	"claimthaw/internal/keys"
	"claimthaw/internal/testenv"
)

func mustBuild(t *testing.T, opts testenv.Options, signer testenv.Signer) string {
	t.Helper()
	token, err := testenv.Build(opts, signer)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return token
}

func TestRejectsNonCanonicalSegments(t *testing.T) {
	secret := []byte("s")
	token := mustBuild(t, testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		Claims: map[string]any{"sub": "alice", "exp": 4102444800},
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: secret})

	for name, bad := range map[string]string{
		"padded signature": token + "==",
		"trailing garbage": token + "garbage",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Open(bad, reg, envelope.DefaultLimits); err == nil {
				t.Fatal("Open accepted a non-canonical segment")
			}
			if _, err := ParseUnverified(bad, envelope.DefaultLimits); err == nil {
				t.Fatal("ParseUnverified accepted a non-canonical segment")
			}
			if _, err := DecodeEnvelope(bad); err == nil {
				t.Fatal("DecodeEnvelope accepted a non-canonical segment")
			}
		})
	}
}

func TestVerifiesBeforeDecompressing(t *testing.T) {
	secret := []byte("s")
	big, err := testenv.Compress([]byte(`{"sub":"alice","note":"` + strings.Repeat("x", 2<<20) + `"}`))
	if err != nil {
		t.Fatalf("Compress: %v", err)
	}
	token := mustBuild(t, testenv.Options{
		Header:     testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		RawPayload: big,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: []byte("wrong")})
	if _, err := Open(token, reg, envelope.Limits{MaxCompressed: 1 << 20, MaxInflated: 1 << 20}); !errors.Is(err, envelope.ErrSignature) {
		t.Fatalf("got %v, want signature error before decompression", err)
	}
}

func TestInflatedBudgetIsEnforced(t *testing.T) {
	secret := []byte("s")
	big, err := testenv.Compress([]byte(`{"sub":"alice","note":"` + strings.Repeat("x", 2<<20) + `"}`))
	if err != nil {
		t.Fatalf("Compress: %v", err)
	}
	token := mustBuild(t, testenv.Options{
		Header:     testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		RawPayload: big,
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: secret})
	if _, err := Open(token, reg, envelope.Limits{MaxCompressed: 1 << 20, MaxInflated: 1 << 20}); !errors.Is(err, envelope.ErrInflatedTooLarge) {
		t.Fatalf("got %v, want inflated budget error", err)
	}
}

func TestRejectsDuplicateClaims(t *testing.T) {
	secret := []byte("s")
	token := mustBuild(t, testenv.Options{
		Header:    testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256"},
		RawClaims: []byte(`{"sub":"alice","sub":"mallory","exp":4102444800}`),
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: secret})
	if _, err := Open(token, reg, envelope.DefaultLimits); !errors.Is(err, ErrInvalidClaim) {
		t.Fatalf("got %v, want duplicate claim rejection", err)
	}
	if _, err := ParseUnverified(token, envelope.DefaultLimits); !errors.Is(err, ErrInvalidClaim) {
		t.Fatalf("got %v, want duplicate claim rejection", err)
	}
}

func TestResolveUsesIssuerNamespace(t *testing.T) {
	acmeSecret := []byte("acme-secret")
	globexSecret := []byte("globex-secret")
	reg := keys.New()
	for _, key := range []envelope.Key{
		{Issuer: "acme", KID: "v1", Alg: "HS256", Secret: acmeSecret},
		{Issuer: "globex", KID: "v1", Alg: "HS256", Secret: globexSecret},
	} {
		if err := reg.Add(key); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}

	// Signed with acme's key but claiming globex must not verify.
	forged := mustBuild(t, testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "globex", Alg: "HS256"},
		Claims: map[string]any{"sub": "alice"},
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: acmeSecret})
	if _, err := Open(forged, reg, envelope.DefaultLimits); !errors.Is(err, envelope.ErrSignature) {
		t.Fatalf("got %v, want signature failure", err)
	}

	// The genuine globex key must verify.
	valid := mustBuild(t, testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "globex", Alg: "HS256"},
		Claims: map[string]any{"sub": "alice"},
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: globexSecret})
	if _, err := Open(valid, reg, envelope.DefaultLimits); err != nil {
		t.Fatalf("Open with genuine globex key: %v", err)
	}
}

func TestRejectsAlgorithmConfusion(t *testing.T) {
	priv, err := testenv.NewRSAKey()
	if err != nil {
		t.Fatalf("NewRSAKey: %v", err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}
	token := mustBuild(t, testenv.Options{
		Header: testenv.Header{KID: "r1", Issuer: "acme", Alg: "HS256"},
		Claims: map[string]any{"sub": "mallory"},
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: der})
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "r1", Alg: "RS256", Public: &priv.PublicKey})
	if _, err := Open(token, reg, envelope.DefaultLimits); err == nil {
		t.Fatal("HMAC token verified with an RSA public key")
	}
}

func TestCriticalHeadersRejectedOnAllEntries(t *testing.T) {
	secret := []byte("s")
	token := mustBuild(t, testenv.Options{
		Header: testenv.Header{KID: "v1", Issuer: "acme", Alg: "HS256", Crit: []string{"exp"}},
		Claims: map[string]any{"sub": "alice", "exp": 4102444800},
	}, testenv.HMACSigner{Algorithm: "HS256", Secret: secret})
	reg := newRegistry(t, envelope.Key{Issuer: "acme", KID: "v1", Secret: secret})
	if _, err := Open(token, reg, envelope.DefaultLimits); !errors.Is(err, ErrUnsupportedCrit) {
		t.Fatalf("Open: got %v, want critical header rejection", err)
	}
	if _, err := ParseUnverified(token, envelope.DefaultLimits); !errors.Is(err, ErrUnsupportedCrit) {
		t.Fatalf("ParseUnverified: got %v, want critical header rejection", err)
	}
	if _, err := DecodeEnvelope(token); !errors.Is(err, ErrUnsupportedCrit) {
		t.Fatalf("DecodeEnvelope: got %v, want critical header rejection", err)
	}
}
