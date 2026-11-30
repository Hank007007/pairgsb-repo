package webauthn

import (
	"encoding/json"
	"fmt"
	"net/url"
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
	if ceremony != CeremonyRegister && ceremony != CeremonyAssertion {
		return fmt.Errorf("%w: unknown ceremony", ErrClientData)
	}

	wantType := ""
	switch ceremony {
	case CeremonyRegister:
		wantType = "webauthn.create"
	case CeremonyAssertion:
		wantType = "webauthn.get"
	}
	if cd.Type != wantType {
		return fmt.Errorf("%w: got type %q, want %q", ErrClientDataType, cd.Type, wantType)
	}

	actual, err := parseOrigin(cd.Origin)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrOrigin, err)
	}
	for _, allowed := range allowedOrigins {
		want, err := parseOrigin(allowed)
		if err != nil {
			continue
		}
		if originEqual(actual, want) {
			return nil
		}
	}
	return ErrOrigin
}

type originParts struct {
	scheme string
	host   string
	port   string
}

func parseOrigin(raw string) (originParts, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Hostname() == "" {
		return originParts{}, fmt.Errorf("origin %q is not a valid URL", raw)
	}
	port := u.Port()
	if port == "" {
		switch u.Scheme {
		case "https":
			port = "443"
		case "http":
			port = "80"
		}
	}
	return originParts{scheme: u.Scheme, host: u.Hostname(), port: port}, nil
}

func originEqual(a, b originParts) bool {
	return a.scheme == b.scheme && a.host == b.host && a.port == b.port
}
