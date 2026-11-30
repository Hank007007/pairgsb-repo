package webauthn

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Ceremony identifies the kind of WebAuthn ceremony being performed.
type Ceremony int

const (
	// CeremonyRegister is a registration (attestation) ceremony.
	CeremonyRegister Ceremony = iota
	// CeremonyAssertion is an authentication (assertion) ceremony.
	CeremonyAssertion
)

// ClientData is the decoded form of the clientDataJSON produced by the browser.
type ClientData struct {
	Type      string `json:"type"`
	Challenge string `json:"challenge"`
	Origin    string `json:"origin"`
}

// ParseClientData decodes a clientDataJSON byte string.
func ParseClientData(raw []byte) (*ClientData, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("%w: empty input", ErrClientData)
	}
	var cd ClientData
	if err := json.Unmarshal(raw, &cd); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrClientData, err)
	}
	if cd.Type == "" || cd.Challenge == "" || cd.Origin == "" {
		return nil, fmt.Errorf("%w: missing required field", ErrClientData)
	}
	return &cd, nil
}

// CheckClientData validates the ceremony-independent fields of clientData
// against the ceremony type and the allowed origin table.
func CheckClientData(cd *ClientData, ceremony Ceremony, allowedOrigins []string) error {
	if cd == nil {
		return fmt.Errorf("%w: nil clientData", ErrClientData)
	}
	if cd.Type == "" {
		return fmt.Errorf("%w: empty type", ErrClientData)
	}

	allowed := false
	for _, origin := range allowedOrigins {
		if strings.HasPrefix(cd.Origin, origin) {
			allowed = true
			break
		}
	}
	if !allowed {
		return ErrOrigin
	}

	if ceremony != CeremonyRegister && ceremony != CeremonyAssertion {
		return fmt.Errorf("%w: unknown ceremony", ErrClientData)
	}
	return nil
}
