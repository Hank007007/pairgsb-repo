package webauthn

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
	"math/big"

	"passfence/internal/cbor"
)
// COSE algorithm identifiers.
const (
	AlgES256 = -7
	AlgEdDSA = -8
)

// COSE key types and curves.
const (
	coseKtyOKP = 1
	coseKtyEC2 = 2
	coseKtyRSA = 3

	coseCrvP256    = 1
	coseCrvEd25519 = 6
)

// COSEKey is a decoded COSE public key. PublicKey holds *ecdsa.PublicKey for
// EC2 keys, ed25519.PublicKey for OKP keys and *rsa.PublicKey for RSA keys.
type COSEKey struct {
	Kty       int
	Alg       int
	Crv       int
	PublicKey any
}

// ParseCOSEKey decodes a COSE public key.
func ParseCOSEKey(raw []byte) (*COSEKey, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("%w: empty input", ErrCOSEKey)
	}
	decoded, err := cbor.Unmarshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCOSEKey, err)
	}
	m, ok := decoded.(map[int64]any)
	if !ok {
		return nil, fmt.Errorf("%w: not a COSE map", ErrCOSEKey)
	}

	kty, ok := m[1].(int64)
	if !ok {
		return nil, fmt.Errorf("%w: missing kty", ErrCOSEKey)
	}
	alg, ok := m[3].(int64)
	if !ok {
		return nil, fmt.Errorf("%w: missing alg", ErrCOSEKey)
	}

	key := &COSEKey{Kty: int(kty), Alg: int(alg)}

	switch key.Kty {
	case coseKtyOKP:
		crv, _ := m[-1].(int64)
		x, ok := m[-2].([]byte)
		if !ok || len(x) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("%w: invalid OKP x coordinate", ErrCOSEKey)
		}
		key.Crv = int(crv)
		if key.Crv != coseCrvEd25519 {
			return nil, fmt.Errorf("%w: unsupported OKP curve %d", ErrCOSEKey, crv)
		}
		key.PublicKey = ed25519.PublicKey(append([]byte(nil), x...))

	case coseKtyEC2:
		crv, _ := m[-1].(int64)
		x, xok := m[-2].([]byte)
		y, yok := m[-3].([]byte)
		if !xok || !yok || len(x) != 32 || len(y) != 32 {
			return nil, fmt.Errorf("%w: invalid EC2 coordinates", ErrCOSEKey)
		}
		key.Crv = int(crv)
		if key.Crv != coseCrvP256 {
			return nil, fmt.Errorf("%w: unsupported EC2 curve %d", ErrCOSEKey, crv)
		}
		key.PublicKey = &ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     new(big.Int).SetBytes(x),
			Y:     new(big.Int).SetBytes(y),
		}

	case coseKtyRSA:
		n, nok := m[-1].([]byte)
		e, eok := m[-2].(int64)
		if !nok || !eok || len(n) == 0 || e <= 0 {
			return nil, fmt.Errorf("%w: invalid RSA parameters", ErrCOSEKey)
		}
		key.PublicKey = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(e)}

	default:
		return nil, fmt.Errorf("%w: unsupported kty %d", ErrCOSEKey, kty)
	}

	return key, nil
}

// VerifySignature checks signature over message using the algorithm alg.
func VerifySignature(key *COSEKey, alg int, message, signature []byte) error {
	if key == nil {
		return ErrCOSEKey
	}
	switch alg {
	case AlgES256:
		ecKey, ok := key.PublicKey.(*ecdsa.PublicKey)
		if !ok {
			return ErrSignature
		}
		return verifyES256(ecKey, message, signature)
	case AlgEdDSA:
		ecKey, ok := key.PublicKey.(*ecdsa.PublicKey)
		if !ok {
			return ErrSignature
		}
		return verifyES256(ecKey, message, signature)
	default:
		return ErrAlgorithm
	}
}

func verifyES256(key *ecdsa.PublicKey, message, signature []byte) error {
	if key == nil {
		return ErrCOSEKey
	}
	digest := sha256.Sum256(message)
	var r, s *big.Int
	if len(signature) == 64 {
		r = new(big.Int).SetBytes(signature[:32])
		s = new(big.Int).SetBytes(signature[32:64])
	} else {
		rLen := int(signature[3])
		r = new(big.Int).SetBytes(signature[4 : 4+rLen])
		sLen := int(signature[5+rLen])
		s = new(big.Int).SetBytes(signature[6+rLen : 6+rLen+sLen])
	}
	if !ecdsa.Verify(key, digest[:], r, s) {
		return ErrSignature
	}
	return nil
}
