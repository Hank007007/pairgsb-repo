package webauthn

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"fmt"

	"passfence/internal/cbor"
)

// Flags defined in the authenticator data flags byte.
const (
	// FlagUP is the user-present bit.
	FlagUP byte = 0x01
	// FlagUV is the user-verified bit.
	FlagUV byte = 0x04
	// FlagAT marks the presence of attested credential data.
	FlagAT byte = 0x40
	// FlagED marks the presence of extension data.
	FlagED byte = 0x80
)

// AuthenticatorData is the decoded form of the authenticatorData returned by
// an authenticator.
type AuthenticatorData struct {
	RPIDHash            [32]byte
	Flags               byte
	SignCount           uint32
	AAGUID              [16]byte
	CredentialID        []byte
	CredentialPublicKey []byte
	Extensions          []byte
	Raw                 []byte
}

// ParseAuthenticatorData decodes authenticatorData.
func ParseAuthenticatorData(data []byte) (*AuthenticatorData, error) {
	if len(data) < 37 {
		return nil, fmt.Errorf("%w: need at least 37 bytes, have %d", ErrAuthenticatorData, len(data))
	}
	ad := &AuthenticatorData{
		Raw: append([]byte(nil), data...),
	}
	copy(ad.RPIDHash[:], data[0:32])
	ad.Flags = data[32]
	ad.SignCount = binary.BigEndian.Uint32(data[33:37])

	rest := data[37:]
	if ad.Flags&FlagAT != 0 {
		var err error
		rest, err = parseAttestedCredentialData(ad, rest)
		if err != nil {
			return nil, err
		}
	}
	if ad.Flags&FlagED != 0 {
		decoded, _, err := cbor.UnmarshalPrefix(rest)
		if err != nil {
			return nil, fmt.Errorf("%w: extension segment is not CBOR: %v", ErrAuthenticatorData, err)
		}
		if _, ok := decoded.(map[int64]any); !ok {
			if _, ok := decoded.(map[string]any); !ok {
				return nil, fmt.Errorf("%w: extension segment is not a CBOR map", ErrAuthenticatorData)
			}
		}
		ad.Extensions = append([]byte(nil), rest...)
	} else if len(rest) > 0 {
		return nil, fmt.Errorf("%w: %d trailing bytes without ED flag", ErrAuthenticatorData, len(rest))
	}
	return ad, nil
}

func parseAttestedCredentialData(ad *AuthenticatorData, rest []byte) ([]byte, error) {
	if len(rest) < 18 {
		return nil, fmt.Errorf("%w: attested credential data shorter than AAGUID and id length", ErrAuthenticatorData)
	}
	copy(ad.AAGUID[:], rest[0:16])
	credIDLen := int(binary.BigEndian.Uint16(rest[16:18]))
	rest = rest[18:]
	if credIDLen == 0 {
		return nil, fmt.Errorf("%w: attested credential data has empty credential id", ErrAuthenticatorData)
	}
	if len(rest) < credIDLen {
		return nil, fmt.Errorf("%w: credential id declares %d bytes, %d remain", ErrAuthenticatorData, credIDLen, len(rest))
	}
	ad.CredentialID = append([]byte(nil), rest[:credIDLen]...)
	rest = rest[credIDLen:]
	if len(rest) == 0 {
		return nil, fmt.Errorf("%w: attested credential data missing public key", ErrAuthenticatorData)
	}

	decoded, afterKey, err := cbor.UnmarshalPrefix(rest)
	if err != nil {
		return nil, fmt.Errorf("%w: credential public key is not CBOR: %v", ErrAuthenticatorData, err)
	}
	switch decoded.(type) {
	case map[int64]any, map[string]any:
	default:
		return nil, fmt.Errorf("%w: credential public key is not a COSE map", ErrAuthenticatorData)
	}
	ad.CredentialPublicKey = append([]byte(nil), rest[:len(rest)-len(afterKey)]...)
	return afterKey, nil
}

// CheckRPIDHash verifies that rpIDHash is the SHA-256 of rpID.
func CheckRPIDHash(rpID string, rpIDHash []byte) error {
	if len(rpIDHash) != sha256.Size {
		return fmt.Errorf("%w: hash length %d is not %d", ErrRPIDHash, len(rpIDHash), sha256.Size)
	}
	want := sha256.Sum256([]byte(rpID))
	if subtle.ConstantTimeCompare(want[:], rpIDHash) != 1 {
		return ErrRPIDHash
	}
	return nil
}

// CheckFlags validates the authenticator data flags against the account
// policy.
func CheckFlags(flags byte, requireUV bool) error {
	if flags&FlagUP == 0 {
		return ErrUserPresence
	}
	if requireUV && flags&FlagUV == 0 {
		return ErrUserVerification
	}
	return nil
}
