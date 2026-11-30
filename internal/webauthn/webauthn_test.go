package webauthn_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"passfence/internal/cbor"
	"passfence/internal/webauthn"
)

const testRPID = "example.com"

var testOrigins = []string{"https://app.example.com", "https://admin.example.com"}

func coseES256(t *testing.T, key *ecdsa.PrivateKey) []byte {
	t.Helper()
	x := key.PublicKey.X.FillBytes(make([]byte, 32))
	y := key.PublicKey.Y.FillBytes(make([]byte, 32))
	raw, err := cbor.Marshal(map[int64]any{
		1:  int64(2),
		3:  int64(webauthn.AlgES256),
		-1: int64(1),
		-2: x,
		-3: y,
	})
	if err != nil {
		t.Fatalf("marshal COSE: %v", err)
	}
	return raw
}

func clientDataJSON(t *testing.T, typ, challenge, origin string) []byte {
	t.Helper()
	raw, err := json.Marshal(map[string]string{
		"type":      typ,
		"challenge": challenge,
		"origin":    origin,
	})
	if err != nil {
		t.Fatalf("marshal clientData: %v", err)
	}
	return raw
}

func authData(t *testing.T, flags byte, signCount uint32) []byte {
	t.Helper()
	rp := sha256.Sum256([]byte(testRPID))
	buf := make([]byte, 0, 37)
	buf = append(buf, rp[:]...)
	buf = append(buf, flags)
	var sc [4]byte
	binary.BigEndian.PutUint32(sc[:], signCount)
	buf = append(buf, sc[:]...)
	return buf
}

func TestParseClientData(t *testing.T) {
	raw := []byte(`{"type":"webauthn.get","challenge":"abc123","origin":"https://app.example.com"}`)
	cd, err := webauthn.ParseClientData(raw)
	if err != nil {
		t.Fatalf("ParseClientData: %v", err)
	}
	if cd.Type != "webauthn.get" {
		t.Fatalf("Type = %q", cd.Type)
	}
	if cd.Challenge != "abc123" {
		t.Fatalf("Challenge = %q", cd.Challenge)
	}
	if cd.Origin != "https://app.example.com" {
		t.Fatalf("Origin = %q", cd.Origin)
	}
}

func TestCheckClientDataAllowsKnownOrigin(t *testing.T) {
	cd := &webauthn.ClientData{
		Type:      "webauthn.get",
		Challenge: "abc123",
		Origin:    "https://app.example.com",
	}
	if err := webauthn.CheckClientData(cd, webauthn.CeremonyAssertion, testOrigins); err != nil {
		t.Fatalf("CheckClientData: %v", err)
	}
}

func TestVerifySignatureES256RoundTrip(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	key := &webauthn.COSEKey{
		Kty: 2,
		Alg: webauthn.AlgES256,
		Crv: 1,
		PublicKey: &ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     priv.PublicKey.X,
			Y:     priv.PublicKey.Y,
		},
	}

	message := []byte("authenticatorData || clientDataHash")
	digest := sha256.Sum256(message)
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest[:])
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])

	if err := webauthn.VerifySignature(key, webauthn.AlgES256, message, sig); err != nil {
		t.Fatalf("VerifySignature: %v", err)
	}
}

func TestVerifyAssertionES256(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	pubRaw := coseES256(t, priv)

	challenge := base64.RawURLEncoding.EncodeToString([]byte("challenge-bytes-0123456789"))
	cdJSON := clientDataJSON(t, "webauthn.get", challenge, "https://app.example.com")
	ad := authData(t, webauthn.FlagUP, 1)

	clientHash := sha256.Sum256(cdJSON)
	signed := append(append([]byte(nil), ad...), clientHash[:]...)
	digest := sha256.Sum256(signed)
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest[:])
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])

	reg := newTestRegistry(t, "cred-1", pubRaw, webauthn.AlgES256, 0)
	v := &webauthn.Verifier{Registry: reg, RPID: testRPID, Origins: testOrigins}

	res, err := v.VerifyAssertion(webauthn.AssertionInput{
		CredentialID:      []byte("cred-1"),
		ClientDataJSON:    cdJSON,
		AuthenticatorData: ad,
		Signature:         sig,
	})
	if err != nil {
		t.Fatalf("VerifyAssertion: %v", err)
	}
	if res.NewCount != 1 {
		t.Fatalf("NewCount = %d, want 1", res.NewCount)
	}
}
