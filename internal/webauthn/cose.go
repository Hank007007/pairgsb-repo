package webauthn

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/asn1"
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

	coseCrvP256    = 1
	coseCrvEd25519 = 6
)

// COSEKey is a decoded COSE public key. PublicKey holds *ecdsa.PublicKey for
// EC2 keys and ed25519.PublicKey for OKP keys.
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

	switch key.Alg {
	case AlgES256, AlgEdDSA:
	default:
		return nil, fmt.Errorf("%w: alg %d is not in the allowlist", ErrAlgorithm, key.Alg)
	}

	switch key.Kty {
	case coseKtyOKP:
		if key.Alg != AlgEdDSA {
			return nil, fmt.Errorf("%w: OKP key cannot carry alg %d", ErrAlgorithm, key.Alg)
		}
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
		if key.Alg != AlgES256 {
			return nil, fmt.Errorf("%w: EC2 key cannot carry alg %d", ErrAlgorithm, key.Alg)
		}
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
		edKey, ok := key.PublicKey.(ed25519.PublicKey)
		if !ok {
			return ErrSignature
		}
		return verifyEdDSA(edKey, message, signature)
	default:
		return ErrAlgorithm
	}
}

func verifyEdDSA(key ed25519.PublicKey, message, signature []byte) error {
	if len(key) != ed25519.PublicKeySize {
		return ErrCOSEKey
	}
	if len(signature) != ed25519.SignatureSize {
		return fmt.Errorf("%w: EdDSA signature is %d bytes, want %d", ErrSignatureFormat, len(signature), ed25519.SignatureSize)
	}
	if !ed25519.Verify(key, message, signature) {
		return ErrSignature
	}
	return nil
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
	} else if len(signature) == 0 {
		return fmt.Errorf("%w: empty signature", ErrSignatureFormat)
	} else {
		parsedR, parsedS, rest, err := parseECDSASignatureDER(signature)
		if err != nil {
			return err
		}
		if len(rest) != 0 {
			return fmt.Errorf("%w: %d trailing bytes after DER signature", ErrSignatureFormat, len(rest))
		}
		r, s = parsedR, parsedS
	}
	if !ecdsa.Verify(key, digest[:], r, s) {
		return ErrSignature
	}
	return nil
}

// ecdsaSignature is the ASN.1 structure of an ECDSA signature:
// SEQUENCE { INTEGER r, INTEGER s }.
type ecdsaSignature struct {
	R, S *big.Int
}

func parseECDSASignatureDER(signature []byte) (*big.Int, *big.Int, []byte, error) {
	var parsed ecdsaSignature
	rest, err := asn1.Unmarshal(signature, &parsed)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%w: %v", ErrSignatureFormat, err)
	}
	if parsed.R == nil || parsed.S == nil || parsed.R.Sign() <= 0 || parsed.S.Sign() <= 0 {
		return nil, nil, nil, fmt.Errorf("%w: non-positive r or s", ErrSignatureFormat)
	}
	return parsed.R, parsed.S, rest, nil
}
