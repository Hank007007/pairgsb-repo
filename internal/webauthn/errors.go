// Package webauthn implements the relying-party side of WebAuthn registration
// and assertion for passfence.
//
// The rules implemented here are specified in docs/ceremony.md,
// docs/authdata.md, docs/credentials.md and docs/errors.md.
package webauthn

import (
	"errors"
	"fmt"
)

// ErrClient is the base for every error caused by submitted data.
var ErrClient = errors.New("webauthn: client error")

// ErrServer is the base for failures caused by server-side state.
var ErrServer = errors.New("webauthn: server error")

var (
	// ErrClientData reports clientDataJSON that cannot be decoded or is missing
	// required fields.
	ErrClientData = fmt.Errorf("%w: malformed clientDataJSON", ErrClient)
	// ErrClientDataType reports a clientData type that is not valid for the
	// ceremony being performed.
	ErrClientDataType = fmt.Errorf("%w: clientData type does not match ceremony", ErrClient)
	// ErrOrigin reports an origin that is not in the allowed table.
	ErrOrigin = fmt.Errorf("%w: origin is not allowed", ErrClient)
	// ErrAuthenticatorData reports truncated or inconsistent authenticator data.
	ErrAuthenticatorData = fmt.Errorf("%w: malformed authenticatorData", ErrClient)
	// ErrRPIDHash reports an rpIdHash that does not match the relying party ID.
	ErrRPIDHash = fmt.Errorf("%w: rpIdHash mismatch", ErrClient)
	// ErrUserPresence reports a missing user-presence flag.
	ErrUserPresence = fmt.Errorf("%w: user presence required", ErrClient)
	// ErrUserVerification reports a missing user-verification flag when the
	// account policy requires it.
	ErrUserVerification = fmt.Errorf("%w: user verification required", ErrClient)
	// ErrCOSEKey reports a public key that is not a decodable COSE key.
	ErrCOSEKey = fmt.Errorf("%w: malformed COSE key", ErrClient)
	// ErrAlgorithm reports an unsupported or inconsistent COSE algorithm.
	ErrAlgorithm = fmt.Errorf("%w: unsupported or mismatched algorithm", ErrClient)
	// ErrSignatureFormat reports a signature with an invalid encoding or length.
	ErrSignatureFormat = fmt.Errorf("%w: malformed signature", ErrClient)
	// ErrSignature reports a signature that does not verify.
	ErrSignature = fmt.Errorf("%w: signature verification failed", ErrClient)
	// ErrSignCount reports a signature counter that did not advance.
	ErrSignCount = fmt.Errorf("%w: signature counter did not advance", ErrClient)
	// ErrUserHandle reports a discoverable-credential userHandle mismatch.
	ErrUserHandle = fmt.Errorf("%w: userHandle mismatch", ErrClient)
	// ErrCredentialNotConfigured reports a verifier missing its registry or
	// challenge store.
	ErrCredentialNotConfigured = fmt.Errorf("%w: verifier is not configured", ErrServer)
)
