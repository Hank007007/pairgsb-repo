package verify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"keymint/internal/apikey"
	"keymint/internal/audit"
	"keymint/internal/store"
)

var testRing = apikey.PepperRing{
	Peppers: []apikey.Pepper{
		{Version: 1, Secret: []byte("pepper-one-v1")},
		{Version: 2, Secret: []byte("pepper-two-v2")},
	},
	Active: 2,
}

func digestFor(pepperSecret, secret string) string {
	m := hmac.New(sha256.New, []byte(pepperSecret))
	m.Write([]byte(secret))
	return hex.EncodeToString(m.Sum(nil))
}

func presented(env, id, secret string) string {
	return "km_" + env + "_" + id + "_" + secret
}

func newHarness(t *testing.T) (*Verifier, *store.Index, *audit.Log, time.Time) {
	t.Helper()
	ix := store.New()
	ali := audit.New()
	now := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	v := &Verifier{
		Index:   ix,
		Peppers: testRing,
		Audit:   ali,
		Now:     func() time.Time { return now },
	}
	return v, ix, ali, now
}

func TestMalformedReturnsDistinctError(t *testing.T) {
	v, _, ali, _ := newHarness(t)

	for _, in := range []string{"not-a-key", "km_PROD_abcdefgh_abcdefghijklmnopqrstuvwxyz234567"} {
		res, err := v.Verify(in, []string{"read:orders"}, "req-1")
		if !errors.Is(err, ErrMalformed) {
			t.Fatalf("Verify(%q) err = %v, want ErrMalformed", in, err)
		}
		if res.Reason != ReasonMalformed {
			t.Fatalf("reason = %q, want Malformed", res.Reason)
		}
	}

	entries := ali.Entries()
	if len(entries) != 2 {
		t.Fatalf("audit entries = %d, want 2", len(entries))
	}
	for _, e := range entries {
		if e.Tenant != "" || e.Env != "" || e.ID != "" {
			t.Fatalf("malformed audit line must carry no tenant/env/id: %+v", e)
		}
	}
}

func TestPipelineReasons(t *testing.T) {
	v, ix, _, now := newHarness(t)

	put := func(id, tenant, env, secret, pepperSecret string, version int, rec store.Record) string {
		rec.Tenant = tenant
		rec.Env = env
		rec.ID = id
		rec.Digest = digestFor(pepperSecret, secret)
		rec.PepperVersion = version
		ix.Put(rec)
		return presented(env, id, secret)
	}

	allowKey := put("aaaaaaaa", "acme", "prod", "allow-00000000000000000000000000", "pepper-one-v1", 1, store.Record{
		Scopes:    []string{"read:orders"},
		ExpiresAt: now.Add(time.Hour),
	})
	revokedKey := put("bbbbbbbb", "umbrella", "prod", "revoked-000000000000000000000000", "pepper-one-v1", 1, store.Record{
		Scopes:    []string{"read:orders"},
		ExpiresAt: now.Add(time.Hour),
		Revoked:   true,
	})
	expiredKey := put("cccccccc", "hooli", "dev", "expired-000000000000000000000000", "pepper-one-v1", 1, store.Record{
		Scopes:    []string{"read:orders"},
		ExpiresAt: now.Add(-time.Hour),
	})
	graceKey := put("dddddddd", "acme", "prod", "grace-00000000000000000000000000", "pepper-one-v1", 1, store.Record{
		Scopes:     []string{"read:orders"},
		ExpiresAt:  now.Add(30 * 24 * time.Hour),
		GraceUntil: now.Add(-time.Hour),
	})
	scopeKey := put("eeeeeeee", "acme", "prod", "scope-00000000000000000000000000", "pepper-one-v1", 1, store.Record{
		Scopes:    []string{"read:orders"},
		ExpiresAt: now.Add(time.Hour),
	})
	wildKey := put("ffffffff", "acme", "prod", "wild-000000000000000000000000000", "pepper-one-v1", 1, store.Record{
		Scopes:    []string{"read:orders:*"},
		ExpiresAt: now.Add(time.Hour),
	})
	registeredKey := put("gggggggg", "acme", "prod", "regwild-000000000000000000000000", "pepper-one-v1", 1, store.Record{
		Scopes:    []string{"read:orders:*"},
		Wildcards: []string{"read:orders:*"},
		ExpiresAt: now.Add(time.Hour),
	})
	pepperGoneKey := put("hhhhhhhh", "acme", "prod", "gone-000000000000000000000000000", "pepper-three-v3", 3, store.Record{
		Scopes:    []string{"read:orders"},
		ExpiresAt: now.Add(time.Hour),
	})
	v2Key := put("iiiiiiii", "initech", "prod", "v2-00000000000000000000000000000", "pepper-two-v2", 2, store.Record{
		Scopes:    []string{"read:orders"},
		ExpiresAt: now.Add(time.Hour),
	})

	cases := []struct {
		name   string
		key    string
		needed []string
		reason string
		err    error
		tenant string
	}{
		{"allow", allowKey, []string{"read:orders"}, ReasonAllow, nil, "acme"},
		{"revoked", revokedKey, []string{"read:orders"}, ReasonRevoked, ErrRevoked, "umbrella"},
		{"revoked beats scope", revokedKey, []string{"write:never"}, ReasonRevoked, ErrRevoked, "umbrella"},
		{"expired", expiredKey, []string{"read:orders"}, ReasonExpired, ErrExpired, "hooli"},
		{"grace expired", graceKey, []string{"read:orders"}, ReasonExpired, ErrExpired, "acme"},
		{"scope denied segment", scopeKey, []string{"read:orders:admin"}, ReasonScopeDenied, ErrScopeDenied, "acme"},
		{"unregistered wildcard inert", wildKey, []string{"read:orders:admin"}, ReasonScopeDenied, ErrScopeDenied, "acme"},
		{"registered wildcard covers admin", registeredKey, []string{"read:orders:admin"}, ReasonAllow, nil, "acme"},
		{"pepper gone", pepperGoneKey, []string{"read:orders"}, ReasonPepperGone, ErrPepperGone, "acme"},
		{"v2 verifies while v2 active", v2Key, []string{"read:orders"}, ReasonAllow, nil, "initech"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := v.Verify(tc.key, tc.needed, "req-"+tc.name)
			if res.Reason != tc.reason {
				t.Fatalf("reason = %q, want %q", res.Reason, tc.reason)
			}
			if tc.err == nil && err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if tc.err != nil && !errors.Is(err, tc.err) {
				t.Fatalf("err = %v, want %v", err, tc.err)
			}
			if res.Tenant != tc.tenant {
				t.Fatalf("tenant = %q, want %q", res.Tenant, tc.tenant)
			}
		})
	}
}

func TestV1RecordStillVerifiesAfterActiveMovesToV2(t *testing.T) {
	v, ix, _, now := newHarness(t)

	secret := "legacy-0000000000000000000000000"
	ix.Put(store.Record{
		Tenant:        "acme",
		Env:           "prod",
		ID:            "aaaaaaaa",
		Digest:        digestFor("pepper-one-v1", secret),
		PepperVersion: 1,
		Scopes:        []string{"read:orders"},
		ExpiresAt:     now.Add(time.Hour),
	})

	res, err := v.Verify(presented("prod", "aaaaaaaa", secret), []string{"read:orders"}, "req")
	if err != nil || res.Reason != ReasonAllow {
		t.Fatalf("v1 record under active=v2: %+v %v", res, err)
	}
}

func TestNotFoundForUnknownIdAndWrongSecret(t *testing.T) {
	v, ix, _, now := newHarness(t)

	secret := "good-000000000000000000000000000"
	ix.Put(store.Record{
		Tenant:        "acme",
		Env:           "prod",
		ID:            "aaaaaaaa",
		Digest:        digestFor("pepper-one-v1", secret),
		PepperVersion: 1,
		Scopes:        []string{"read:orders"},
		ExpiresAt:     now.Add(time.Hour),
	})

	res, err := v.Verify(presented("prod", "zzzzzzzz", "unknown-000000000000000000000000"), []string{"read:orders"}, "req-unknown")
	if !errors.Is(err, ErrNotFound) || res.Reason != ReasonNotFound || res.Tenant != "" {
		t.Fatalf("unknown id: %+v %v", res, err)
	}

	wrongSecret := "wrong-00000000000000000000000000"
	res, err = v.Verify(presented("prod", "aaaaaaaa", wrongSecret), []string{"read:orders"}, "req-wrong")
	if !errors.Is(err, ErrNotFound) || res.Reason != ReasonNotFound || res.Tenant != "" {
		t.Fatalf("wrong secret must look like NotFound: %+v %v", res, err)
	}

	res, err = v.Verify(presented("prod", "aaaaaaaa", secret), []string{"read:orders"}, "req-good")
	if err != nil || res.Reason != ReasonAllow {
		t.Fatalf("correct secret no longer verifies: %+v %v", res, err)
	}
}

func TestRevocationVisibleInSameProcess(t *testing.T) {
	v, ix, _, now := newHarness(t)

	secret := "cache-00000000000000000000000000"
	ix.Put(store.Record{
		Tenant:        "acme",
		Env:           "prod",
		ID:            "aaaaaaaa",
		Digest:        digestFor("pepper-one-v1", secret),
		PepperVersion: 1,
		Scopes:        []string{"read:orders"},
		ExpiresAt:     now.Add(time.Hour),
	})
	key := presented("prod", "aaaaaaaa", secret)

	if res, _ := v.Verify(key, []string{"read:orders"}, "req-1"); res.Reason != ReasonAllow {
		t.Fatalf("first verify = %q, want allow", res.Reason)
	}

	ix.Revoke("prod", "aaaaaaaa")

	res, err := v.Verify(key, []string{"read:orders"}, "req-2")
	if !errors.Is(err, ErrRevoked) || res.Reason != ReasonRevoked {
		t.Fatalf("post-revoke verify = %q / %v, want Revoked", res.Reason, err)
	}
}

func TestAuditNeverContainsCredential(t *testing.T) {
	v, ix, ali, now := newHarness(t)

	secret := "audit-00000000000000000000000000"
	ix.Put(store.Record{
		Tenant:        "acme",
		Env:           "prod",
		ID:            "aaaaaaaa",
		Digest:        digestFor("pepper-one-v1", secret),
		PepperVersion: 1,
		Scopes:        []string{"read:orders"},
		ExpiresAt:     now.Add(time.Hour),
	})

	key := presented("prod", "aaaaaaaa", secret)
	wrongSecret := "wrong-00000000000000000000000000"
	wrongKey := presented("prod", "aaaaaaaa", wrongSecret)
	malformed := "not-a-key"

	v.Verify(key, []string{"read:orders"}, "req-allow")
	v.Verify(wrongKey, []string{"read:orders"}, "req-deny")
	v.Verify(malformed, nil, "req-malformed")

	entries := ali.Entries()
	if len(entries) != 3 {
		t.Fatalf("audit entries = %d, want 3", len(entries))
	}
	for _, e := range entries {
		serialized := e.Tenant + e.Env + e.ID + e.Reason + e.ReqID + e.Time.String()
		if strings.Contains(serialized, secret) ||
			strings.Contains(serialized, wrongSecret) ||
			strings.Contains(serialized, key) ||
			strings.Contains(serialized, wrongKey) ||
			strings.Contains(serialized, malformed) {
			t.Fatalf("audit entry leaks credential material: %+v", e)
		}
	}

	if entries[0].Reason != ReasonAllow || entries[0].Tenant != "acme" || entries[0].ID != "aaaaaaaa" {
		t.Fatalf("allow audit line wrong: %+v", entries[0])
	}
	if entries[1].Reason != ReasonNotFound || entries[1].Tenant != "" || entries[1].ID != "aaaaaaaa" {
		t.Fatalf("notFound audit line wrong: %+v", entries[1])
	}
	if entries[2].Reason != ReasonMalformed || entries[2].Tenant != "" || entries[2].ID != "" {
		t.Fatalf("malformed audit line wrong: %+v", entries[2])
	}
}
