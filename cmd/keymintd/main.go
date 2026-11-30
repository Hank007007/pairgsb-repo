package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"keymint/internal/apikey"
	"keymint/internal/audit"
	"keymint/internal/store"
	"keymint/internal/verify"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	fixturePath := flag.String("fixtures", "fixtures/records.json", "records to load at startup")
	flag.Parse()

	ix := store.New()
	if err := loadFixtures(ix, *fixturePath); err != nil {
		log.Printf("fixtures: %v", err)
	}

	ali := audit.New()
	v := &verify.Verifier{
		Index: ix,
		Peppers: apikey.PepperRing{
			Peppers: []apikey.Pepper{
				{Version: 1, Secret: []byte(envOr("KEYMINT_PEPPER_V1", "pepper-one-v1"))},
				{Version: 2, Secret: []byte(envOr("KEYMINT_PEPPER_V2", "pepper-two-v2"))},
				{Version: 3, Secret: []byte(envOr("KEYMINT_PEPPER_V3", "pepper-three-v3"))},
			},
			Active: 2,
		},
		Audit: ali,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		const scheme = "ApiKey "
		presented := r.Header.Get("Authorization")
		if len(presented) <= len(scheme) || presented[:len(scheme)] != scheme {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		res, err := v.Verify(presented[len(scheme):], r.URL.Query()["scope"], r.Header.Get("X-Request-Id"))
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
	mux.HandleFunc("/revoke", func(w http.ResponseWriter, r *http.Request) {
		ix.Revoke(r.URL.Query().Get("env"), r.URL.Query().Get("id"))
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/audit", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ali.Entries())
	})

	log.Printf("keymintd listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

type fixtureFile struct {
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

func loadFixtures(ix *store.Index, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f fixtureFile
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	for _, r := range f.Records {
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
			rec.ExpiresAt, err = time.Parse(time.RFC3339, r.ExpiresAt)
			if err != nil {
				return err
			}
		}
		if r.GraceUntil != "" {
			rec.GraceUntil, err = time.Parse(time.RFC3339, r.GraceUntil)
			if err != nil {
				return err
			}
		}
		ix.Put(rec)
	}
	return nil
}
