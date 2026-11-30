package webauthn

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"

	"passfence/internal/registry"
)

// CredentialFetcher looks up a registered credential and records its use.
type CredentialFetcher interface {
	GetByID(id string) (*registry.Credential, error)
	AdvanceCounter(id string, newCount uint32) error
	Touch(id string) error
}

// AssertionInput is the data a browser submits for an assertion ceremony.
type AssertionInput struct {
	CredentialID      []byte
	ClientDataJSON    []byte
	AuthenticatorData []byte
	Signature         []byte
	UserHandle        []byte
	// Alg is the algorithm header supplied with the assertion. When nil the
	// assertion carries no header and the registered algorithm is used.
	Alg *int
}

// AssertionResult describes a verified assertion.
type AssertionResult struct {
	Credential *registry.Credential
	NewCount   uint32
}

// Verifier validates assertions against registered credentials.
type Verifier struct {
	Registry  CredentialFetcher
	RPID      string
	Origins   []string
	RequireUV bool
	Now       func() int64
}

// VerifyAssertion validates one assertion against the registered credential.
func (v *Verifier) VerifyAssertion(in AssertionInput) (*AssertionResult, error) {
	if v.Registry == nil {
		return nil, ErrCredentialNotConfigured
	}
	if len(in.CredentialID) == 0 {
		return nil, fmt.Errorf("%w: empty credential ID", ErrClientData)
	}

	cred, err := v.Registry.GetByID(string(in.CredentialID))
	if err != nil {
		if errors.Is(err, registry.ErrNotFound) {
			return nil, fmt.Errorf("%w: credential not found", ErrServer)
		}
		return nil, fmt.Errorf("%w: %v", ErrServer, err)
	}

	cd, err := ParseClientData(in.ClientDataJSON)
	if err != nil {
		return nil, err
	}
	if err := CheckClientData(cd, CeremonyAssertion, v.Origins); err != nil {
		return nil, err
	}

	ad, err := ParseAuthenticatorData(in.AuthenticatorData)
	if err != nil {
		return nil, err
	}
	if err := CheckRPIDHash(v.RPID, ad.RPIDHash[:]); err != nil {
		return nil, err
	}
	requireUV := v.RequireUV || cred.RequireUV
	if err := CheckFlags(ad.Flags, requireUV); err != nil {
		return nil, err
	}

	key, err := ParseCOSEKey(cred.PublicKey)
	if err != nil {
		return nil, err
	}
	if key.Alg != cred.Alg {
		return nil, fmt.Errorf("%w: key alg %d, registered alg %d", ErrAlgorithm, key.Alg, cred.Alg)
	}
	if in.Alg != nil && *in.Alg != cred.Alg {
		return nil, fmt.Errorf("%w: assertion alg %d, registered alg %d", ErrAlgorithm, *in.Alg, cred.Alg)
	}

	clientHash := sha256.Sum256(in.ClientDataJSON)
	signed := make([]byte, 0, len(in.AuthenticatorData)+len(clientHash))
	signed = append(signed, in.AuthenticatorData...)
	signed = append(signed, clientHash[:]...)
	if err := VerifySignature(key, cred.Alg, signed, in.Signature); err != nil {
		return nil, err
	}

	if err := checkUserHandle(cred, in.UserHandle); err != nil {
		return nil, err
	}

	if ad.SignCount != 0 {
		if err := v.Registry.AdvanceCounter(cred.ID, ad.SignCount); err != nil {
			if errors.Is(err, registry.ErrSignCount) {
				return nil, fmt.Errorf("%w: %v", ErrSignCount, err)
			}
			return nil, fmt.Errorf("%w: %v", ErrServer, err)
		}
		cred.SignCount = ad.SignCount
	} else if err := v.Registry.Touch(cred.ID); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServer, err)
	}

	return &AssertionResult{Credential: cred, NewCount: ad.SignCount}, nil
}

func checkUserHandle(cred *registry.Credential, submitted []byte) error {
	if !cred.Discoverable {
		return nil
	}
	if len(cred.UserHandle) == 0 {
		return nil
	}
	if subtle.ConstantTimeCompare(cred.UserHandle, submitted) != 1 {
		return ErrUserHandle
	}
	return nil
}
