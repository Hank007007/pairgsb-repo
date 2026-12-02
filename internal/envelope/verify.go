package envelope

import (
	"crypto"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"errors"
	"hash"
	"strings"
)

// Key is a registered verification key. Exactly one of Secret or Public is
// expected to be set.
type Key struct {
	Issuer string
	KID    string
	Alg    string
	Secret []byte
	Public *rsa.PublicKey
}

var (
	ErrUnsupportedAlgorithm = errors.New("envelope: unsupported algorithm")
	ErrKeyType              = errors.New("envelope: key type does not match algorithm")
	ErrSignature            = errors.New("envelope: signature verification failed")
)

// Verify checks sig over input using key and the algorithm named in the header.
func Verify(input, sig []byte, key Key, alg string) error {
	newHash, digest, err := hashFor(alg)
	if err != nil {
		return err
	}
	switch {
	case strings.HasPrefix(alg, "HS"):
		mac := hmac.New(newHash, signingMaterial(key))
		mac.Write(input)
		if !hmac.Equal(mac.Sum(nil), sig) {
			return ErrSignature
		}
		return nil
	case strings.HasPrefix(alg, "RS"):
		if key.Public == nil {
			return ErrKeyType
		}
		h := newHash()
		h.Write(input)
		if err := rsa.VerifyPKCS1v15(key.Public, digest, h.Sum(nil), sig); err != nil {
			return ErrSignature
		}
		return nil
	case strings.HasPrefix(alg, "PS"):
		if key.Public == nil {
			return ErrKeyType
		}
		h := newHash()
		h.Write(input)
		if err := rsa.VerifyPSS(key.Public, digest, h.Sum(nil), sig, nil); err != nil {
			return ErrSignature
		}
		return nil
	}
	return ErrUnsupportedAlgorithm
}

func hashFor(alg string) (func() hash.Hash, crypto.Hash, error) {
	switch alg {
	case "HS256", "RS256", "PS256":
		return sha256.New, crypto.SHA256, nil
	case "HS384", "RS384", "PS384":
		return sha512.New384, crypto.SHA384, nil
	case "HS512", "RS512", "PS512":
		return sha512.New, crypto.SHA512, nil
	}
	return nil, 0, ErrUnsupportedAlgorithm
}

// signingMaterial returns the bytes used as the HMAC key for key.
func signingMaterial(key Key) []byte {
	if len(key.Secret) > 0 {
		return key.Secret
	}
	if key.Public != nil {
		der, err := x509.MarshalPKIXPublicKey(key.Public)
		if err == nil {
			return der
		}
	}
	return nil
}
