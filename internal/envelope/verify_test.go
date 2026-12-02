package envelope

import (
	"crypto/hmac"
	"crypto/sha256"
	"testing"

	"claimthaw/internal/testenv"
)

func signHS256(secret, input []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write(input)
	return mac.Sum(nil)
}

func TestVerifyHMAC(t *testing.T) {
	secret := []byte("shared-secret")
	input := []byte("header.payload")
	sig := signHS256(secret, input)
	key := Key{Issuer: "acme", KID: "k1", Secret: secret}
	if err := Verify(input, sig, key, "HS256"); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if err := Verify([]byte("header.payload2"), sig, key, "HS256"); err == nil {
		t.Fatal("expected verification failure for modified input")
	}
	if err := Verify(input, sig, Key{Issuer: "acme", KID: "k1", Secret: []byte("other")}, "HS256"); err == nil {
		t.Fatal("expected verification failure for wrong secret")
	}
}

func TestVerifyRSA(t *testing.T) {
	priv, err := testenv.NewRSAKey()
	if err != nil {
		t.Fatalf("new RSA key: %v", err)
	}
	signer := testenv.RSASigner{Algorithm: "RS256", Key: priv}
	input := []byte("header.payload")
	sig, err := signer.Sign(input)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	key := Key{Issuer: "acme", KID: "r1", Public: &priv.PublicKey}
	if err := Verify(input, sig, key, "RS256"); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if err := Verify([]byte("header.payload-x"), sig, key, "RS256"); err == nil {
		t.Fatal("expected verification failure for modified input")
	}
}

func TestVerifyRejectsUnknownAlgorithm(t *testing.T) {
	key := Key{Issuer: "acme", KID: "k1", Secret: []byte("s")}
	if err := Verify([]byte("x"), []byte("sig"), key, "none"); err == nil {
		t.Fatal("expected error for unknown algorithm")
	}
}
