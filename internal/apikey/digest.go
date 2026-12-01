package apikey

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// Pepper is one version of the HMAC key used to derive stored digests.
//
// Peppers are configured as a ring; see docs/rotation.md, section 4.5.
type Pepper struct {
	Version int
	Secret  []byte
}

// PepperRing is the configured set of peppers plus the version that minting
// currently uses.
type PepperRing struct {
	Peppers []Pepper
	Active  int
}

// ActivePepper returns the pepper that new records are minted under.
func (r PepperRing) ActivePepper() (Pepper, bool) {
	for _, p := range r.Peppers {
		if p.Version == r.Active {
			return p, true
		}
	}
	return Pepper{}, false
}

// ByVersion returns the pepper with the given version.
func (r PepperRing) ByVersion(v int) (Pepper, bool) {
	for _, p := range r.Peppers {
		if p.Version == v {
			return p, true
		}
	}
	return Pepper{}, false
}

// digestBare derives a digest from the secret alone.
func digestBare(pepper []byte, secret string) []byte {
	m := hmac.New(sha256.New, pepper)
	m.Write([]byte(secret))
	return m.Sum(nil)
}

// digestBound derives a digest from the pepper and the key fields. The env and
// id are written into the MAC input so a digest is tied to the key it was
// minted for.
func digestBound(pepper []byte, env, id, secret string) []byte {
	m := hmac.New(sha256.New, pepper)
	m.Write([]byte(env))
	m.Write([]byte{0})
	m.Write([]byte(id))
	m.Write([]byte{0})
	m.Write([]byte(secret))
	return m.Sum(nil)
}

// Digest returns the hex encoded digest stored for a key, along with the
// pepper version it was derived under.
func Digest(ring PepperRing, k Key) (string, int) {
	p, ok := ring.ActivePepper()
	if !ok {
		return "", 0
	}
	return hex.EncodeToString(digestBare(p.Secret, k.Secret)), p.Version
}

// VerifyDigest recomputes the digest with the pepper version the record was
// minted under (docs/verification.md, section 3.4). It returns whether the
// ring still holds that pepper and, when it does, whether the recomputed
// digest equals the stored one. A missing pepper is reported separately so
// the verifier can return PepperGone rather than a credential failure.
func VerifyDigest(ring PepperRing, stored string, storedVersion int, k Key) (match bool, pepperPresent bool) {
	p, ok := ring.ByVersion(storedVersion)
	if !ok {
		return false, false
	}
	want, err := hex.DecodeString(stored)
	if err != nil {
		return false, true
	}
	got := digestBare(p.Secret, k.Secret)
	return hmac.Equal(got, want), true
}
