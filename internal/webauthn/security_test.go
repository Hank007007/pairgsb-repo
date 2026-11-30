package webauthn_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"testing"

	"passfence/internal/registry"
	"passfence/internal/webauthn"
)

const secRPID = "example.com"

var secOrigins = []string{"https://app.example.com", "https://admin.example.com:8443"}

type secFixture struct {
	priv    *ecdsa.PrivateKey
	pubCOSE []byte
	reg     *registry.Memory
	cdJSON  []byte
	ad      []byte
	sig     []byte
}

func newES256Fixture(t *testing.T, signCount uint32) *secFixture {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	pubCOSE := coseES256(t, priv)

	challenge := base64.RawURLEncoding.EncodeToString([]byte("security-challenge-0001"))
	cdJSON := clientDataJSON(t, "webauthn.get", challenge, "https://app.example.com")
	assertionCount := signCount + 1
	ad := authData(t, webauthn.FlagUP, assertionCount)
	sig := signES256(t, priv, append(append([]byte(nil), ad...), clientHash(cdJSON)...))

	reg := newTestRegistry(t, "cred-sec", pubCOSE, webauthn.AlgES256, signCount)
	return &secFixture{priv: priv, pubCOSE: pubCOSE, reg: reg, cdJSON: cdJSON, ad: ad, sig: sig}
}

func signES256(t *testing.T, priv *ecdsa.PrivateKey, message []byte) []byte {
	t.Helper()
	digest := sha256.Sum256(message)
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest[:])
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return sig
}

func clientHash(raw []byte) []byte {
	h := sha256.Sum256(raw)
	return h[:]
}

func signedData(ad, cdJSON []byte) []byte {
	return append(append([]byte(nil), ad...), clientHash(cdJSON)...)
}

func (f *secFixture) verifier() *webauthn.Verifier {
	return &webauthn.Verifier{Registry: f.reg, RPID: secRPID, Origins: secOrigins}
}

func (f *secFixture) input() webauthn.AssertionInput {
	return webauthn.AssertionInput{
		CredentialID:      []byte("cred-sec"),
		ClientDataJSON:    f.cdJSON,
		AuthenticatorData: f.ad,
		Signature:         f.sig,
	}
}

func (f *secFixture) assertRejected(t *testing.T, want error, mutate func(*webauthn.AssertionInput)) {
	t.Helper()
	in := f.input()
	mutate(&in)
	if _, err := f.verifier().VerifyAssertion(in); !errors.Is(err, want) {
		t.Fatalf("VerifyAssertion error = %v, want %v", err, want)
	}
}

func clientDataWith(t *testing.T, mutate func(map[string]string)) []byte {
	t.Helper()
	cd := map[string]string{
		"type":      "webauthn.get",
		"challenge": base64.RawURLEncoding.EncodeToString([]byte("security-challenge-0001")),
		"origin":    "https://app.example.com",
	}
	mutate(cd)
	raw, err := json.Marshal(cd)
	if err != nil {
		t.Fatalf("marshal clientData: %v", err)
	}
	return raw
}

func authDataWith(t *testing.T, rpID string, flags byte, signCount uint32) []byte {
	t.Helper()
	hash := sha256.Sum256([]byte(rpID))
	buf := make([]byte, 0, 37)
	buf = append(buf, hash[:]...)
	buf = append(buf, flags)
	var sc [4]byte
	binary.BigEndian.PutUint32(sc[:], signCount)
	buf = append(buf, sc[:]...)
	return buf
}

func TestSecurityBaselineAssertionSucceeds(t *testing.T) {
	f := newES256Fixture(t, 1)
	if _, err := f.verifier().VerifyAssertion(f.input()); err != nil {
		t.Fatalf("baseline VerifyAssertion: %v", err)
	}
}

func TestSecurityOriginPrefixSpoofRejected(t *testing.T) {
	f := newES256Fixture(t, 1)
	f.assertRejected(t, webauthn.ErrOrigin, func(in *webauthn.AssertionInput) {
		in.ClientDataJSON = clientDataWith(t, func(cd map[string]string) {
			cd["origin"] = "https://app.example.com.evil.com"
		})
	})
}

func TestSecurityOriginPortNormalization(t *testing.T) {
	f := newES256Fixture(t, 1)

	in := f.input()
	in.ClientDataJSON = clientDataWith(t, func(cd map[string]string) {
		cd["origin"] = "https://app.example.com:443"
	})
	in.Signature = signES256(t, f.priv, signedData(in.AuthenticatorData, in.ClientDataJSON))
	if _, err := f.verifier().VerifyAssertion(in); err != nil {
		t.Fatalf("default https port should match allowed origin: %v", err)
	}

	f.assertRejected(t, webauthn.ErrOrigin, func(in *webauthn.AssertionInput) {
		in.ClientDataJSON = clientDataWith(t, func(cd map[string]string) {
			cd["origin"] = "https://app.example.com:8443"
		})
	})
}

func TestSecurityWrongTypeRejected(t *testing.T) {
	f := newES256Fixture(t, 1)
	f.assertRejected(t, webauthn.ErrClientDataType, func(in *webauthn.AssertionInput) {
		in.ClientDataJSON = clientDataWith(t, func(cd map[string]string) {
			cd["type"] = "webauthn.create"
		})
	})
}

func TestSecurityRPIDHashMismatchRejected(t *testing.T) {
	f := newES256Fixture(t, 1)
	f.assertRejected(t, webauthn.ErrRPIDHash, func(in *webauthn.AssertionInput) {
		in.AuthenticatorData = authDataWith(t, "evil.com", webauthn.FlagUP, 1)
	})
}

func TestSecurityUserPresenceRequired(t *testing.T) {
	f := newES256Fixture(t, 1)
	f.assertRejected(t, webauthn.ErrUserPresence, func(in *webauthn.AssertionInput) {
		in.AuthenticatorData = authDataWith(t, secRPID, 0, 1)
	})
}

func TestSecurityUserVerificationPolicy(t *testing.T) {
	f := newES256Fixture(t, 1)

	verifier := f.verifier()
	verifier.RequireUV = true
	in := f.input()
	in.AuthenticatorData = authDataWith(t, secRPID, webauthn.FlagUP, 2)
	if _, err := verifier.VerifyAssertion(in); !errors.Is(err, webauthn.ErrUserVerification) {
		t.Fatalf("UV=0 with required policy error = %v, want ErrUserVerification", err)
	}

	in.AuthenticatorData = authDataWith(t, secRPID, webauthn.FlagUP|webauthn.FlagUV, 2)
	in.Signature = signES256(t, f.priv, append(append([]byte(nil), in.AuthenticatorData...), clientHash(f.cdJSON)...))
	if _, err := verifier.VerifyAssertion(in); err != nil {
		t.Fatalf("UV=1 with required policy: %v", err)
	}
}

func TestSecurityTruncatedSignatureDoesNotPanic(t *testing.T) {
	f := newES256Fixture(t, 1)
	f.assertRejected(t, webauthn.ErrSignatureFormat, func(in *webauthn.AssertionInput) {
		in.Signature = f.sig[:1]
	})
}

func TestSecurityMalformedDERSignatureRejectedNotPanic(t *testing.T) {
	f := newES256Fixture(t, 1)
	malformed := [][]byte{
		{0x30, 0x10},
		{0x30, 0x10, 0x02, 0x08, 0x01},
		{0x02, 0x01, 0x01},
		{0x30, 0x06, 0x02, 0x01, 0x00, 0x02, 0x01, 0x01},
	}
	for _, sig := range malformed {
		f.assertRejected(t, webauthn.ErrSignatureFormat, func(in *webauthn.AssertionInput) {
			in.Signature = sig
		})
	}
}

func TestSecurityEmptySignatureRejected(t *testing.T) {
	f := newES256Fixture(t, 1)
	f.assertRejected(t, webauthn.ErrSignatureFormat, func(in *webauthn.AssertionInput) {
		in.Signature = nil
	})
}

func TestSecurityAssertionAlgHeaderMustMatch(t *testing.T) {
	f := newES256Fixture(t, 1)
	eddsa := webauthn.AlgEdDSA
	f.assertRejected(t, webauthn.ErrAlgorithm, func(in *webauthn.AssertionInput) {
		in.Alg = &eddsa
	})
}

func TestSecuritySignCountReplayAndPersistence(t *testing.T) {
	f := newES256Fixture(t, 5)
	f.reg = registry.NewMemory()
	if err := f.reg.Register(&registry.Credential{
		ID:        "cred-sec",
		UserID:    "user-1",
		PublicKey: f.pubCOSE,
		Alg:       webauthn.AlgES256,
		SignCount: 5,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	f.assertRejected(t, webauthn.ErrSignCount, func(in *webauthn.AssertionInput) {
		in.AuthenticatorData = authDataWith(t, secRPID, webauthn.FlagUP, 5)
		in.Signature = signES256(t, f.priv, append(append([]byte(nil), in.AuthenticatorData...), clientHash(f.cdJSON)...))
	})

	in := f.input()
	in.AuthenticatorData = authDataWith(t, secRPID, webauthn.FlagUP, 6)
	in.Signature = signES256(t, f.priv, append(append([]byte(nil), in.AuthenticatorData...), clientHash(f.cdJSON)...))
	if _, err := f.verifier().VerifyAssertion(in); err != nil {
		t.Fatalf("advancing assertion: %v", err)
	}
	got, err := f.reg.GetByID("cred-sec")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.SignCount != 6 {
		t.Fatalf("stored SignCount = %d, want 6", got.SignCount)
	}
}

func TestSecurityFailedAssertionDoesNotAdvanceCounter(t *testing.T) {
	f := newES256Fixture(t, 5)
	f.assertRejected(t, webauthn.ErrSignature, func(in *webauthn.AssertionInput) {
		in.AuthenticatorData = authDataWith(t, secRPID, webauthn.FlagUP, 9)
		in.Signature = signES256(t, f.priv, []byte("wrong-message"))
	})
	got, err := f.reg.GetByID("cred-sec")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.SignCount != 5 {
		t.Fatalf("SignCount = %d after failed assertion, want unchanged 5", got.SignCount)
	}
}

func TestSecurityZeroCounterPassesWithoutUpdate(t *testing.T) {
	f := newES256Fixture(t, 0)
	in := f.input()
	in.AuthenticatorData = authDataWith(t, secRPID, webauthn.FlagUP, 0)
	in.Signature = signES256(t, f.priv, append(append([]byte(nil), in.AuthenticatorData...), clientHash(f.cdJSON)...))
	if _, err := f.verifier().VerifyAssertion(in); err != nil {
		t.Fatalf("zero counter assertion: %v", err)
	}
	got, err := f.reg.GetByID("cred-sec")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.SignCount != 0 {
		t.Fatalf("SignCount = %d, want unchanged 0", got.SignCount)
	}
}

func TestSecurityRegistryCounterNotMutableViaFetchedObject(t *testing.T) {
	f := newES256Fixture(t, 5)
	f.reg = registry.NewMemory()
	if err := f.reg.Register(&registry.Credential{
		ID:        "cred-sec",
		UserID:    "user-1",
		PublicKey: f.pubCOSE,
		Alg:       webauthn.AlgES256,
		SignCount: 5,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	got, err := f.reg.GetByID("cred-sec")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	got.SignCount = 9999

	reread, err := f.reg.GetByID("cred-sec")
	if err != nil {
		t.Fatalf("second GetByID: %v", err)
	}
	if reread.SignCount != 5 {
		t.Fatalf("SignCount = %d, want stored 5", reread.SignCount)
	}

	in := f.input()
	in.AuthenticatorData = authDataWith(t, secRPID, webauthn.FlagUP, 6)
	in.Signature = signES256(t, f.priv, signedData(in.AuthenticatorData, f.cdJSON))
	if _, err := f.verifier().VerifyAssertion(in); err != nil {
		t.Fatalf("VerifyAssertion: %v", err)
	}
	reread, err = f.reg.GetByID("cred-sec")
	if err != nil {
		t.Fatalf("GetByID after assertion: %v", err)
	}
	if reread.SignCount != 6 {
		t.Fatalf("SignCount = %d, want persisted 6", reread.SignCount)
	}
}

func TestSecurityDiscoverableUserHandleMismatch(t *testing.T) {
	f := newES256Fixture(t, 1)
	reg := registry.NewMemory()
	if err := reg.Register(&registry.Credential{
		ID:           "cred-sec",
		UserID:       "user-1",
		PublicKey:    f.pubCOSE,
		Alg:          webauthn.AlgES256,
		SignCount:    1,
		UserHandle:   []byte("stored-handle"),
		Discoverable: true,
	}); err != nil {
		t.Fatalf("Register discoverable: %v", err)
	}
	f.reg = reg
	f.assertRejected(t, webauthn.ErrUserHandle, func(in *webauthn.AssertionInput) {
		in.UserHandle = []byte("different-handle")
	})

	in := f.input()
	in.UserHandle = []byte("stored-handle")
	if _, err := f.verifier().VerifyAssertion(in); err != nil {
		t.Fatalf("matching userHandle: %v", err)
	}
}
