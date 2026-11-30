package webauthn_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"passfence/internal/registry"
	"passfence/internal/webauthn"
)

const vectorDir = "../../testdata/ceremonies"

type vector struct {
	RPID              string `json:"rpId"`
	Origin            string `json:"origin"`
	Challenge         string `json:"challenge"`
	ClientDataJSON    string `json:"clientDataJSON"`
	AuthenticatorData string `json:"authenticatorData"`
	Signature         string `json:"signature"`
	CredentialID      string `json:"credentialId"`
	COSEKey           string `json:"coseKey"`
	Alg               int    `json:"alg"`
	SignCount         uint32 `json:"signCount"`
}

func loadVector(t *testing.T, name string) *vector {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(vectorDir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	var v vector
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	return &v
}

func (v *vector) bytes(t *testing.T, encoded string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("base64: %v", err)
	}
	return b
}

func TestVectorCOSEKeysParse(t *testing.T) {
	for _, name := range []string{"es256_assertion.json", "eddsa_assertion.json"} {
		v := loadVector(t, name)
		key, err := webauthn.ParseCOSEKey(v.bytes(t, v.COSEKey))
		if err != nil {
			t.Fatalf("%s: ParseCOSEKey: %v", name, err)
		}
		if key.Alg != v.Alg {
			t.Fatalf("%s: key.Alg = %d, want %d", name, key.Alg, v.Alg)
		}
	}
}

func TestVectorES256SignatureVerifies(t *testing.T) {
	v := loadVector(t, "es256_assertion.json")
	reg := registry.NewMemory()
	if err := reg.Register(&registry.Credential{
		ID:        string(v.bytes(t, v.CredentialID)),
		UserID:    "user-es256",
		PublicKey: v.bytes(t, v.COSEKey),
		Alg:       v.Alg,
		SignCount: 0,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	verifier := &webauthn.Verifier{
		Registry: reg,
		RPID:     v.RPID,
		Origins:  []string{v.Origin},
	}
	_, err := verifier.VerifyAssertion(webauthn.AssertionInput{
		CredentialID:      v.bytes(t, v.CredentialID),
		ClientDataJSON:    v.bytes(t, v.ClientDataJSON),
		AuthenticatorData: v.bytes(t, v.AuthenticatorData),
		Signature:         v.bytes(t, v.Signature),
	})
	if err != nil {
		t.Fatalf("VerifyAssertion(es256): %v", err)
	}
}

func TestVectorTamperedSignatureRejected(t *testing.T) {
	v := loadVector(t, "es256_assertion.json")
	reg := registry.NewMemory()
	if err := reg.Register(&registry.Credential{
		ID:        string(v.bytes(t, v.CredentialID)),
		UserID:    "user-es256",
		PublicKey: v.bytes(t, v.COSEKey),
		Alg:       v.Alg,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	sig := v.bytes(t, v.Signature)
	sig[0] ^= 0xff
	verifier := &webauthn.Verifier{
		Registry: reg,
		RPID:     v.RPID,
		Origins:  []string{v.Origin},
	}
	_, err := verifier.VerifyAssertion(webauthn.AssertionInput{
		CredentialID:      v.bytes(t, v.CredentialID),
		ClientDataJSON:    v.bytes(t, v.ClientDataJSON),
		AuthenticatorData: v.bytes(t, v.AuthenticatorData),
		Signature:         sig,
	})
	if !errors.Is(err, webauthn.ErrSignature) {
		t.Fatalf("tampered signature error = %v, want ErrSignature", err)
	}
}
