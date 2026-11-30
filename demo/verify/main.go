// Command verify prints the decision keymint would return for each key listed
// in fixtures/keys.txt, using the records in fixtures/records.json.
//
// The key list and the record file are read from the repository's fixtures
// directory; the demo is meant to be run from the repository root:
//
//	go run ./demo/verify
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"keymint/internal/apikey"
	"keymint/internal/audit"
	"keymint/internal/store"
	"keymint/internal/verify"
)

type fixtureRecords struct {
	PepperVersions []int `json:"pepperVersions"`
	Records        []struct {
		Tenant        string   `json:"tenant"`
		Env           string   `json:"env"`
		ID            string   `json:"id"`
		Digest        string   `json:"digest"`
		PepperVersion int      `json:"pepperVersion"`
		Scopes        []string `json:"scopes"`
		Wildcards     []string `json:"wildcards"`
		ExpiresAt     string   `json:"expiresAt"`
		GraceUntil    string   `json:"graceUntil"`
		Revoked       bool     `json:"revoked"`
	} `json:"records"`
}

// scopeFor pairs each demo key with the scope the demo asks for, in the same
// order as fixtures/keys.txt.
var scopeFor = []string{
	"read:orders",
	"read:orders",
	"read:orders",
	"read:orders",
	"read:orders",
	"read:orders",
	"read:orders",
	"read:orders",
	"read:orders:admin",
	"read:orders:admin",
	"read:orders",
	"read:orders:admin",
}

func main() {
	ix := store.New()
	ring := apikey.PepperRing{Active: 1}

	data, err := os.ReadFile("fixtures/records.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "read records: %v\n", err)
		os.Exit(1)
	}
	var fx fixtureRecords
	if err := json.Unmarshal(data, &fx); err != nil {
		fmt.Fprintf(os.Stderr, "parse records: %v\n", err)
		os.Exit(1)
	}
	for _, r := range fx.Records {
		rec := store.Record{
			Tenant:        r.Tenant,
			Env:           r.Env,
			ID:            r.ID,
			Digest:        r.Digest,
			PepperVersion: r.PepperVersion,
			Scopes:        r.Scopes,
			Wildcards:     r.Wildcards,
			Revoked:       r.Revoked,
		}
		if r.ExpiresAt != "" {
			rec.ExpiresAt, _ = time.Parse(time.RFC3339, r.ExpiresAt)
		}
		if r.GraceUntil != "" {
			rec.GraceUntil, _ = time.Parse(time.RFC3339, r.GraceUntil)
		}
		ix.Put(rec)
	}
	for _, v := range fx.PepperVersions {
		ring.Peppers = append(ring.Peppers, apikey.Pepper{Version: v, Secret: pepperSecret(v)})
	}

	f, err := os.Open("fixtures/keys.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "read keys: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	ali := audit.New()
	v := &verify.Verifier{Index: ix, Peppers: ring, Audit: ali}
	now := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	v.Now = func() time.Time { return now }

	var keys []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		keys = append(keys, line)
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "read keys: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%-4s %-14s %-10s %s\n", "#", "reason", "tenant", "key")
	for i, key := range keys {
		needed := []string{"read:orders"}
		if i < len(scopeFor) {
			needed = []string{scopeFor[i]}
		}
		res, _ := v.Verify(key, needed, fmt.Sprintf("demo-%d", i+1))
		tenant := res.Tenant
		if tenant == "" {
			tenant = "-"
		}
		fmt.Printf("%-4d %-14s %-10s %s\n", i+1, res.Reason, tenant, key)
	}
}

// pepperSecret returns the demo pepper material for a version.
func pepperSecret(version int) []byte {
	switch version {
	case 1:
		return []byte("pepper-one-v1")
	case 2:
		return []byte("pepper-two-v2")
	default:
		return []byte("pepper-unknown")
	}
}
