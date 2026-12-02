package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"claimthaw/internal/envelope"
)

var (
	ErrMalformed       = errors.New("session: malformed envelope")
	ErrHeader          = errors.New("session: invalid header")
	ErrUnsupportedCrit = errors.New("session: unsupported critical header")
	ErrMissingSubject  = errors.New("session: missing subject")
	ErrInvalidClaim    = errors.New("session: invalid claim value")
	ErrExpired         = errors.New("session: token expired")
	ErrNotYetValid     = errors.New("session: token not yet valid")
)

// Resolver looks up the verification key for an issuer-scoped kid.
type Resolver interface {
	Resolve(issuer, kid string) (envelope.Key, error)
}

type parts struct {
	header       Header
	payload      []byte
	sig          []byte
	signingInput []byte
}

var supportedCritical = map[string]bool{}

func decodeParts(token string) (*parts, error) {
	if token == "" {
		return nil, ErrMalformed
	}
	segs := strings.Split(token, ".")
	if len(segs) != 3 {
		return nil, ErrMalformed
	}
	headerRaw, err := envelope.DecodeSegment(segs[0])
	if err != nil {
		return nil, fmt.Errorf("%w: header segment", ErrMalformed)
	}
	payloadRaw, err := envelope.DecodeSegment(segs[1])
	if err != nil {
		return nil, fmt.Errorf("%w: payload segment", ErrMalformed)
	}
	sig, err := envelope.DecodeSegment(segs[2])
	if err != nil {
		return nil, fmt.Errorf("%w: signature segment", ErrMalformed)
	}
	var wire struct {
		KID    string          `json:"kid"`
		Issuer string          `json:"iss"`
		Alg    string          `json:"alg"`
		Crit   json.RawMessage `json:"crit"`
	}
	if err := json.Unmarshal(headerRaw, &wire); err != nil {
		return nil, fmt.Errorf("%w: header json", ErrHeader)
	}
	h := Header{KID: wire.KID, Issuer: wire.Issuer, Alg: wire.Alg}
	if len(wire.Crit) > 0 {
		if strings.TrimSpace(string(wire.Crit)) == "null" {
			return nil, fmt.Errorf("%w: crit must be a string array", ErrHeader)
		}
		if err := json.Unmarshal(wire.Crit, &h.Crit); err != nil {
			return nil, fmt.Errorf("%w: crit must be a string array", ErrHeader)
		}
	}
	return &parts{
		header:       h,
		payload:      payloadRaw,
		sig:          sig,
		signingInput: []byte(segs[0] + "." + segs[1]),
	}, nil
}

func validateHeader(h Header) error {
	if h.KID == "" || h.Issuer == "" || h.Alg == "" {
		return fmt.Errorf("%w: kid, iss and alg are required", ErrHeader)
	}
	seen := make(map[string]bool, len(h.Crit))
	for _, name := range h.Crit {
		if name == "" {
			return fmt.Errorf("%w: empty crit entry", ErrHeader)
		}
		if seen[name] {
			return fmt.Errorf("%w: duplicate crit entry %q", ErrHeader, name)
		}
		seen[name] = true
	}
	return nil
}

func checkCritical(h Header) error {
	for _, name := range h.Crit {
		if !supportedCritical[name] {
			return fmt.Errorf("%w: %q", ErrUnsupportedCrit, name)
		}
	}
	return nil
}

// DecodeEnvelope decodes the header of token and validates its critical
// header extensions.
func DecodeEnvelope(token string) (Header, error) {
	p, err := decodeParts(token)
	if err != nil {
		return Header{}, err
	}
	if err := validateHeader(p.header); err != nil {
		return Header{}, err
	}
	if err := checkCritical(p.header); err != nil {
		return Header{}, err
	}
	return p.header, nil
}

// Open parses, verifies and validates token, returning the authenticated
// session.
func Open(token string, reg Resolver, lim envelope.Limits) (*Session, error) {
	p, err := decodeParts(token)
	if err != nil {
		return nil, err
	}
	if err := validateHeader(p.header); err != nil {
		return nil, err
	}
	if err := checkCritical(p.header); err != nil {
		return nil, err
	}

	key, err := reg.Resolve(p.header.Issuer, p.header.KID)
	if err != nil {
		return nil, err
	}
	if err := envelope.Verify(p.signingInput, p.sig, key, p.header.Alg); err != nil {
		return nil, err
	}

	raw, err := envelope.Decompress(p.payload, lim)
	if err != nil {
		return nil, err
	}

	claims, err := ParseClaims(raw)
	if err != nil {
		return nil, err
	}
	return sessionFromClaims(claims, p.header, time.Now())
}

// ParseUnverified returns the claims carried by token without checking its
// signature. It is intended for diagnostics.
func ParseUnverified(token string, lim envelope.Limits) (map[string]any, error) {
	p, err := decodeParts(token)
	if err != nil {
		return nil, err
	}
	if err := validateHeader(p.header); err != nil {
		return nil, err
	}
	if err := checkCritical(p.header); err != nil {
		return nil, err
	}
	raw, err := envelope.Decompress(p.payload, lim)
	if err != nil {
		return nil, err
	}
	return ParseClaims(raw)
}

func sessionFromClaims(claims map[string]any, h Header, now time.Time) (*Session, error) {
	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return nil, ErrMissingSubject
	}
	tenant := h.Issuer
	if v, ok := claims["tenant"]; ok {
		s, ok := v.(string)
		if !ok || s == "" {
			return nil, fmt.Errorf("%w: tenant", ErrInvalidClaim)
		}
		tenant = s
	}
	iat, _, err := timeClaim(claims, "iat")
	if err != nil {
		return nil, err
	}
	exp, hasExp, err := timeClaim(claims, "exp")
	if err != nil {
		return nil, err
	}
	nbf, hasNbf, err := timeClaim(claims, "nbf")
	if err != nil {
		return nil, err
	}
	if hasExp && !now.Before(exp) {
		return nil, ErrExpired
	}
	if hasNbf && now.Before(nbf) {
		return nil, ErrNotYetValid
	}
	return &Session{
		Subject:   sub,
		Tenant:    tenant,
		Issuer:    h.Issuer,
		KeyID:     h.KID,
		IssuedAt:  iat,
		ExpiresAt: exp,
		NotBefore: nbf,
		Claims:    claims,
	}, nil
}

func timeClaim(claims map[string]any, name string) (time.Time, bool, error) {
	v, ok := claims[name]
	if !ok {
		return time.Time{}, false, nil
	}
	f, ok := v.(float64)
	if !ok {
		return time.Time{}, false, fmt.Errorf("%w: %s must be a number", ErrInvalidClaim, name)
	}
	if f != float64(int64(f)) {
		return time.Time{}, false, fmt.Errorf("%w: %s must be an integer", ErrInvalidClaim, name)
	}
	return time.Unix(int64(f), 0).UTC(), true, nil
}
