package verify

import (
	"errors"
	"time"

	"keymint/internal/apikey"
	"keymint/internal/audit"
	"keymint/internal/policy"
	"keymint/internal/store"
)

// Reason codes reported by Verify. See docs/verification.md §3.2.
const (
	ReasonMalformed   = "Malformed"
	ReasonNotFound    = "NotFound"
	ReasonRevoked     = "Revoked"
	ReasonExpired     = "Expired"
	ReasonScopeDenied = "ScopeDenied"
	ReasonPepperGone  = "PepperGone"
	ReasonAllow       = "allow"
)

// Result is the outcome of a verify call.
type Result struct {
	Allowed bool
	Reason  string
	Tenant  string
	Env     string
	ID      string
	Scopes  []string
}

var (
	// ErrMalformed is returned when the presented string is not a key.
	ErrMalformed = errors.New("verify: malformed key")
	// ErrNotFound is returned when no record exists for the presented id.
	ErrNotFound = errors.New("verify: key not found")
	// ErrRevoked is returned when the presented key has been revoked.
	ErrRevoked = errors.New("verify: key revoked")
	// ErrExpired is returned when the presented key is past its expiry.
	ErrExpired = errors.New("verify: key expired")
	// ErrScopeDenied is returned when the key does not hold a needed scope.
	ErrScopeDenied = errors.New("verify: scope denied")
	// ErrPepperGone is returned when the record's pepper version is retired.
	ErrPepperGone = errors.New("verify: pepper version unavailable")
)

// Verifier checks presented keys against the index.
type Verifier struct {
	Index   *store.Index
	Peppers apikey.PepperRing
	Audit   *audit.Log

	// Now is the clock used for expiry and grace checks. Tests inject it.
	Now func() time.Time
}

func (v *Verifier) now() time.Time {
	if v.Now != nil {
		return v.Now()
	}
	return time.Now()
}

func (v *Verifier) record(tenant, env, id, reason, reqID string) {
	if v.Audit == nil {
		return
	}
	v.Audit.Record(tenant, env, id, reason, reqID, v.now())
}

// expired reports whether the record is past its expiry or grace window.
func expired(rec store.Record, now time.Time) bool {
	if !rec.GraceUntil.IsZero() && !now.Before(rec.GraceUntil) {
		return true
	}
	if !rec.ExpiresAt.IsZero() && !now.Before(rec.ExpiresAt) {
		return true
	}
	return false
}

// Verify evaluates a presented key for a caller that needs the given scopes.
func (v *Verifier) Verify(presented string, needed []string, reqID string) (Result, error) {
	k, err := apikey.Parse(presented)
	if err != nil {
		v.record("", "", "", ReasonMalformed, reqID)
		return Result{Reason: ReasonMalformed}, ErrMalformed
	}

	rec, ok := v.Index.Lookup(k.Env, k.ID)
	if !ok {
		v.record("", k.Env, k.ID, ReasonNotFound, reqID)
		return Result{Env: k.Env, ID: k.ID, Reason: ReasonNotFound}, ErrNotFound
	}

	match, pepperPresent := apikey.VerifyDigest(v.Peppers, rec.Digest, rec.PepperVersion, k)
	if !pepperPresent {
		v.record(rec.Tenant, k.Env, k.ID, ReasonPepperGone, reqID)
		return Result{
			Tenant: rec.Tenant,
			Env:    rec.Env,
			ID:     rec.ID,
			Reason: ReasonPepperGone,
		}, ErrPepperGone
	}
	if !match {
		v.record("", k.Env, k.ID, ReasonNotFound, reqID)
		return Result{Env: k.Env, ID: k.ID, Reason: ReasonNotFound}, ErrNotFound
	}

	if rec.Revoked {
		v.record(rec.Tenant, k.Env, k.ID, ReasonRevoked, reqID)
		return Result{
			Tenant: rec.Tenant,
			Env:    rec.Env,
			ID:     rec.ID,
			Reason: ReasonRevoked,
		}, ErrRevoked
	}

	if expired(rec, v.now()) {
		v.record(rec.Tenant, k.Env, k.ID, ReasonExpired, reqID)
		return Result{
			Tenant: rec.Tenant,
			Env:    rec.Env,
			ID:     rec.ID,
			Reason: ReasonExpired,
		}, ErrExpired
	}

	if !policy.Allows(rec.Scopes, rec.Wildcards, needed) {
		v.record(rec.Tenant, k.Env, k.ID, ReasonScopeDenied, reqID)
		return Result{
			Tenant: rec.Tenant,
			Env:    rec.Env,
			ID:     rec.ID,
			Reason: ReasonScopeDenied,
		}, ErrScopeDenied
	}

	v.record(rec.Tenant, k.Env, k.ID, ReasonAllow, reqID)
	return Result{
		Allowed: true,
		Reason:  ReasonAllow,
		Tenant: rec.Tenant,
		Env:     rec.Env,
		ID:      rec.ID,
		Scopes:  rec.Scopes,
	}, nil
}
