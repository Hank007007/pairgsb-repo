package mint

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"time"

	"keymint/internal/apikey"
	"keymint/internal/store"
)

// MaxGrace is the upper bound on a rotation grace window (docs/rotation.md
// §4.4).
const MaxGrace = 7 * 24 * time.Hour

// Request describes a key to issue.
type Request struct {
	Tenant    string
	Env       string
	Scopes    []string
	Wildcards []string
	// Grace is the rotation grace window. Zero means no grace.
	Grace time.Duration
	// TTL is the lifetime of the key. Zero means no expiry.
	TTL time.Duration
	Now time.Time
}

// ErrBadEnv is returned for an env outside the allowed set.
var ErrBadEnv = errors.New("mint: invalid env")

// ErrBadGrace is returned when the requested grace window is out of bounds.
var ErrBadGrace = errors.New("mint: invalid grace window")

// ErrNoActivePepper is returned when the ring has no active pepper to mint
// under.
var ErrNoActivePepper = errors.New("mint: no active pepper")

var envs = map[string]bool{"prod": true, "staging": true, "dev": true}

var idEncoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

const secretAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Mint issues a key and returns the presented string together with the record
// to store. The presented string is the only time the secret exists; only the
// digest goes into the record.
func Mint(ring apikey.PepperRing, req Request) (string, store.Record, error) {
	if !envs[req.Env] {
		return "", store.Record{}, ErrBadEnv
	}
	if req.Grace < 0 || req.Grace > MaxGrace {
		return "", store.Record{}, ErrBadGrace
	}
	if _, ok := ring.ActivePepper(); !ok {
		return "", store.Record{}, ErrNoActivePepper
	}

	raw := make([]byte, 5)
	if _, err := rand.Read(raw); err != nil {
		return "", store.Record{}, err
	}
	id := idEncoding.EncodeToString(raw)

	secretBytes := make([]byte, apikey.SecretLen)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", store.Record{}, err
	}
	var b strings.Builder
	for _, x := range secretBytes {
		b.WriteByte(secretAlphabet[int(x)%len(secretAlphabet)])
	}
	secret := b.String()

	k := apikey.Key{Env: req.Env, ID: id, Secret: secret}
	digest, version := apikey.Digest(ring, k)

	rec := store.Record{
		Tenant:        req.Tenant,
		Env:           req.Env,
		ID:            id,
		Digest:        digest,
		PepperVersion: version,
		Scopes:        req.Scopes,
		Wildcards:     req.Wildcards,
	}
	if req.TTL > 0 {
		rec.ExpiresAt = req.Now.Add(req.TTL)
	}
	if req.Grace > 0 {
		rec.GraceUntil = req.Now.Add(req.Grace)
	}

	return apikey.Prefix + "_" + req.Env + "_" + id + "_" + secret, rec, nil
}
