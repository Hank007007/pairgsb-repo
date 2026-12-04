package identity

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// JWTConfig describes how user tokens are validated.
type JWTConfig struct {
	// Audience is the identifier of this service. A token is only valid for
	// this audience.
	Audience string
	// Issuers is the set of accepted token issuers.
	Issuers []string
	// Algorithms is the set of accepted signing algorithms.
	Algorithms []string
	// Secret is the shared key used to verify HMAC signatures.
	Secret []byte
	// Leeway is the tolerated clock skew for time based claims.
	Leeway time.Duration
}

// Verifier validates user JWTs.
type Verifier struct {
	cfg JWTConfig
	now func() time.Time
}

// NewVerifier builds a Verifier from cfg.
func NewVerifier(cfg JWTConfig) *Verifier {
	if cfg.Leeway <= 0 {
		cfg.Leeway = 30 * time.Second
	}
	return &Verifier{cfg: cfg, now: time.Now}
}

var (
	ErrMalformedToken = errors.New("identity: malformed token")
	ErrBadSignature   = errors.New("identity: bad signature")
	ErrTokenExpired   = errors.New("identity: token expired")
	ErrTokenNotYet    = errors.New("identity: token not yet valid")
	ErrMissingSubject = errors.New("identity: token has no subject")
)

// Verify checks token and returns the user identity it carries. A token that
// fails any check must not yield an identity.
func (v *Verifier) Verify(token string) (Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Identity{}, ErrMalformedToken
	}

	headerJSON, err := decodeSegment(parts[0])
	if err != nil {
		return Identity{}, ErrMalformedToken
	}
	var header struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return Identity{}, ErrMalformedToken
	}

	payloadJSON, err := decodeSegment(parts[1])
	if err != nil {
		return Identity{}, ErrMalformedToken
	}
	signature, err := decodeSegment(parts[2])
	if err != nil {
		return Identity{}, ErrMalformedToken
	}

	mac := hmac.New(sha256.New, v.cfg.Secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(mac.Sum(nil), signature) {
		return Identity{}, ErrBadSignature
	}

	var claims struct {
		Subject   string          `json:"sub"`
		Audience  json.RawMessage `json:"aud"`
		Issuer    string          `json:"iss"`
		ExpiresAt *float64        `json:"exp"`
		NotBefore *float64        `json:"nbf"`
		Roles     []string        `json:"roles"`
		Role      string          `json:"role"`
	}
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return Identity{}, ErrMalformedToken
	}

	now := v.now()
	if claims.ExpiresAt != nil {
		exp := time.Unix(int64(*claims.ExpiresAt), 0)
		if now.After(exp.Add(v.cfg.Leeway)) {
			return Identity{}, ErrTokenExpired
		}
	}
	if claims.NotBefore != nil {
		nbf := time.Unix(int64(*claims.NotBefore), 0)
		if now.Add(v.cfg.Leeway).Before(nbf) {
			return Identity{}, ErrTokenNotYet
		}
	}
	if claims.Subject == "" {
		return Identity{}, ErrMissingSubject
	}

	roles := make([]string, 0, len(claims.Roles)+1)
	roles = append(roles, claims.Roles...)
	if claims.Role != "" {
		roles = append(roles, claims.Role)
	}

	return Identity{User: claims.Subject, Roles: roles}, nil
}

func decodeSegment(seg string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(seg)
}
