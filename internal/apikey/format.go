package apikey

import (
	"errors"
	"strings"
)

// Key is the decomposed form of an API key as it was presented to keymint.
//
// The secret field is the sensitive part of the key. It must never be written
// to a log, an audit line or an error message; see docs/audit.md §5.2.
type Key struct {
	Env    string
	ID     string
	Secret string
}

// ErrMalformed is returned by Parse when the presented string does not have
// the shape described in docs/key-format.md §2.1.
var ErrMalformed = errors.New("apikey: malformed key")

const (
	// Prefix is the literal that every key starts with.
	Prefix = "km"

	// SecretLen is the length of the secret field of a key.
	SecretLen = 32

	// IDLen is the length of the id field of a key.
	IDLen = 8
)

// Parse splits a presented string into its fields.
//
// A key is a single bearer string of the form km_<env>_<id>_<secret>; the
// fields are documented in docs/key-format.md §2.1.
func Parse(s string) (Key, error) {
	parts := strings.Split(s, "_")
	if len(parts) != 4 || parts[0] != Prefix {
		return Key{}, ErrMalformed
	}
	env, id, secret := parts[1], parts[2], parts[3]
	if !validEnv(env) || !validID(id) || !validSecret(secret) {
		return Key{}, ErrMalformed
	}
	return Key{Env: env, ID: id, Secret: secret}, nil
}

func validEnv(env string) bool {
	switch env {
	case "prod", "staging", "dev":
		return true
	default:
		return false
	}
}

func validID(id string) bool {
	if len(id) != IDLen {
		return false
	}
	for _, b := range []byte(id) {
		if !((b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')) {
			return false
		}
	}
	return true
}

func validSecret(secret string) bool {
	if len(secret) != SecretLen {
		return false
	}
	for _, b := range []byte(secret) {
		if b < 0x21 || b > 0x7e || b == '_' {
			return false
		}
	}
	return true
}
