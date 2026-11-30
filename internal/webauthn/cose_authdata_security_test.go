package webauthn_test

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"testing"

	"passfence/internal/cbor"
	"passfence/internal/webauthn"
)

func coseMap(t *testing.T, entries map[int64]any) []byte {
	t.Helper()
	raw, err := cbor.Marshal(entries)
	if err != nil {
		t.Fatalf("cbor.Marshal: %v", err)
	}
	return raw
}

func ec2Coordinates(t *testing.T) (x, y []byte) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	return priv.PublicKey.X.FillBytes(make([]byte, 32)), priv.PublicKey.Y.FillBytes(make([]byte, 32))
}

func TestSecurityCOSEAlgAllowlist(t *testing.T) {
	x, y := ec2Coordinates(t)
	cases := []int64{0, -257, -65535, -35}
	for _, alg := range cases {
		raw := coseMap(t, map[int64]any{
			1:  int64(2),
			3:  alg,
			-1: int64(1),
			-2: x,
			-3: y,
		})
		if _, err := webauthn.ParseCOSEKey(raw); !errors.Is(err, webauthn.ErrAlgorithm) {
			t.Fatalf("alg %d error = %v, want ErrAlgorithm", alg, err)
		}
	}
}

func TestSecurityCOSEKtyAlgMismatch(t *testing.T) {
	x, y := ec2Coordinates(t)
	ec2WithEdDSA := coseMap(t, map[int64]any{
		1:  int64(2),
		3:  int64(webauthn.AlgEdDSA),
		-1: int64(1),
		-2: x,
		-3: y,
	})
	if _, err := webauthn.ParseCOSEKey(ec2WithEdDSA); !errors.Is(err, webauthn.ErrAlgorithm) {
		t.Fatalf("EC2+EdDSA error = %v, want ErrAlgorithm", err)
	}

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey ed25519: %v", err)
	}
	okpWithES256 := coseMap(t, map[int64]any{
		1:  int64(1),
		3:  int64(webauthn.AlgES256),
		-1: int64(6),
		-2: []byte(pub),
	})
	if _, err := webauthn.ParseCOSEKey(okpWithES256); !errors.Is(err, webauthn.ErrAlgorithm) {
		t.Fatalf("OKP+ES256 error = %v, want ErrAlgorithm", err)
	}
}

func TestSecurityEdDSARoundTrip(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	raw := coseMap(t, map[int64]any{
		1:  int64(1),
		3:  int64(webauthn.AlgEdDSA),
		-1: int64(6),
		-2: []byte(pub),
	})
	key, err := webauthn.ParseCOSEKey(raw)
	if err != nil {
		t.Fatalf("ParseCOSEKey EdDSA: %v", err)
	}
	message := []byte("authenticatorData || clientDataHash")
	signature := ed25519.Sign(priv, message)
	if err := webauthn.VerifySignature(key, webauthn.AlgEdDSA, message, signature); err != nil {
		t.Fatalf("VerifySignature EdDSA: %v", err)
	}

	signature[0] ^= 0xff
	if err := webauthn.VerifySignature(key, webauthn.AlgEdDSA, message, signature); !errors.Is(err, webauthn.ErrSignature) {
		t.Fatalf("tampered EdDSA error = %v, want ErrSignature", err)
	}

	if err := webauthn.VerifySignature(key, webauthn.AlgEdDSA, message, signature[:8]); !errors.Is(err, webauthn.ErrSignatureFormat) {
		t.Fatalf("short EdDSA error = %v, want ErrSignatureFormat", err)
	}
}

func TestSecurityParseAuthenticatorDataWithAT(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	credID := []byte("credential-id-bytes")
	coseKey := coseES256(t, priv)

	rpHash := sha256.Sum256([]byte(secRPID))
	buf := make([]byte, 0, 37+18+len(credID)+len(coseKey))
	buf = append(buf, rpHash[:]...)
	buf = append(buf, webauthn.FlagUP|webauthn.FlagAT)
	var sc [4]byte
	binary.BigEndian.PutUint32(sc[:], 42)
	buf = append(buf, sc[:]...)
	buf = append(buf, make([]byte, 16)...)
	var idLen [2]byte
	binary.BigEndian.PutUint16(idLen[:], uint16(len(credID)))
	buf = append(buf, idLen[:]...)
	buf = append(buf, credID...)
	buf = append(buf, coseKey...)

	ad, err := webauthn.ParseAuthenticatorData(buf)
	if err != nil {
		t.Fatalf("ParseAuthenticatorData AT=1: %v", err)
	}
	if string(ad.CredentialID) != string(credID) {
		t.Fatalf("CredentialID = %q, want %q", ad.CredentialID, credID)
	}
	if len(ad.CredentialPublicKey) != len(coseKey) {
		t.Fatalf("CredentialPublicKey length = %d, want %d", len(ad.CredentialPublicKey), len(coseKey))
	}
	if ad.SignCount != 42 {
		t.Fatalf("SignCount = %d, want 42", ad.SignCount)
	}
}

func TestSecurityParseAuthenticatorDataTruncatedAT(t *testing.T) {
	rpHash := sha256.Sum256([]byte(secRPID))
	buf := make([]byte, 0, 37+18)
	buf = append(buf, rpHash[:]...)
	buf = append(buf, webauthn.FlagUP|webauthn.FlagAT)
	buf = append(buf, 0, 0, 0, 0)
	buf = append(buf, make([]byte, 16)...)
	buf = append(buf, 0, 16)

	if _, err := webauthn.ParseAuthenticatorData(buf); !errors.Is(err, webauthn.ErrAuthenticatorData) {
		t.Fatalf("truncated AT error = %v, want ErrAuthenticatorData", err)
	}
}

func TestSecurityParseAuthenticatorDataTrailingBytes(t *testing.T) {
	ad := authData(t, webauthn.FlagUP, 1)
	ad = append(ad, 0x01)
	if _, err := webauthn.ParseAuthenticatorData(ad); !errors.Is(err, webauthn.ErrAuthenticatorData) {
		t.Fatalf("trailing byte error = %v, want ErrAuthenticatorData", err)
	}
}
