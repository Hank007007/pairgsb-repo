// Package approval implements the signed approval tokens that approvers
// present when they endorse an escrow version.
package approval

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ValidationWindow is how long an approval stays valid after it was issued.
const ValidationWindow = 30 * time.Minute

var (
	// ErrUnknownApprover is returned when the signer is not on the roster.
	ErrUnknownApprover = errors.New("approval: approver not on roster")
	// ErrBadSignature is returned when the signature does not verify.
	ErrBadSignature = errors.New("approval: signature does not verify")
	// ErrExpired is returned when an approval is older than the window.
	ErrExpired = errors.New("approval: approval has expired")
	// ErrMalformed is returned when a token cannot be decoded.
	ErrMalformed = errors.New("approval: malformed token")
)

// Approval is the statement an approver makes about one escrow version.
type Approval struct {
	Approver     string    `json:"approver"`
	RequestID    string    `json:"request_id"`
	CredentialID string    `json:"credential_id"`
	Version      int       `json:"version"`
	IssuedAt     time.Time `json:"issued_at"`
	Signature    []byte    `json:"signature"`
}

// binding is the identity of the escrow version an approval belongs to.
func bindCredential(credentialID string, version int) string {
	return credentialID + "#" + strconv.Itoa(version)
}

// signingPayload is the byte string covered by the signature.
func signingPayload(a Approval) []byte {
	parts := []string{
		a.Approver,
		a.RequestID,
		a.IssuedAt.UTC().Format(time.RFC3339Nano),
		bindCredential(a.CredentialID, a.Version),
	}
	return []byte(strings.Join(parts, "\x00"))
}

// Sign approves a statement with the given private key. It fills in the
// Signature field and returns the completed approval.
func Sign(a Approval, priv ed25519.PrivateKey) Approval {
	a.Signature = ed25519.Sign(priv, signingPayload(a))
	return a
}

// Encode serialises an approval as an opaque, URL-safe token.
func Encode(a Approval) (string, error) {
	raw, err := json.Marshal(a)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// Decode parses an approval token produced by Encode.
func Decode(token string) (Approval, error) {
	var a Approval
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return a, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return a, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if a.Approver == "" || a.RequestID == "" || a.CredentialID == "" {
		return a, ErrMalformed
	}
	if a.Version <= 0 {
		return a, ErrMalformed
	}
	return a, nil
}

// VerifyApproval checks that the approval was signed by a roster member and
// that the token is still current as of now.
func (r *Roster) VerifyApproval(a Approval, now time.Time) error {
	pub, ok := r.PublicKey(a.Approver)
	if !ok {
		return ErrUnknownApprover
	}
	if len(a.Signature) != ed25519.SignatureSize {
		return ErrBadSignature
	}
	if !ed25519.Verify(pub, signingPayload(a), a.Signature) {
		return ErrBadSignature
	}
	if now.After(a.IssuedAt.Add(ValidationWindow)) {
		return ErrExpired
	}
	return nil
}
