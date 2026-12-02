// Command sessiond is a small demonstration front end for claimthaw. It reads
// a session envelope, opens it with the configured key registry and prints the
// resulting session as JSON.
package main

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"claimthaw/internal/envelope"
	"claimthaw/internal/keys"
	"claimthaw/internal/session"
)

type keyFile struct {
	Keys []keyEntry `json:"keys"`
}

type keyEntry struct {
	Issuer  string `json:"iss"`
	KID     string `json:"kid"`
	Alg     string `json:"alg"`
	Secret  string `json:"secret"`
	Public  string `json:"public_pem"`
	SecretB string `json:"secret_b64"`
}

func main() {
	token := flag.String("token", "", "envelope token to open; when empty it is read from stdin")
	keyPath := flag.String("keys", "", "path to the JSON key registry")
	maxCompressed := flag.Int("max-compressed", 64<<10, "maximum compressed payload size in bytes (0 disables)")
	maxInflated := flag.Int("max-inflated", 1<<20, "maximum inflated payload size in bytes (0 disables)")
	flag.Parse()

	registry, err := loadRegistry(*keyPath)
	if err != nil {
		fail(err)
	}

	raw := *token
	if raw == "" {
		data, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
		if err != nil {
			fail(err)
		}
		raw = strings.TrimSpace(string(data))
	}

	sess, err := session.Open(raw, registry, envelope.Limits{
		MaxCompressed: *maxCompressed,
		MaxInflated:   *maxInflated,
	})
	if err != nil {
		fail(err)
	}

	out, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		fail(err)
	}
	fmt.Println(string(out))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "sessiond:", err)
	os.Exit(2)
}

func loadRegistry(path string) (*keys.Registry, error) {
	reg := keys.New()
	if path == "" {
		return reg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file keyFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse key registry: %w", err)
	}
	for _, e := range file.Keys {
		key := envelope.Key{Issuer: e.Issuer, KID: e.KID, Alg: e.Alg}
		switch {
		case e.SecretB != "":
			secret, err := base64.StdEncoding.DecodeString(e.SecretB)
			if err != nil {
				return nil, fmt.Errorf("key %s/%s: %w", e.Issuer, e.KID, err)
			}
			key.Secret = secret
		case e.Secret != "":
			key.Secret = []byte(e.Secret)
		case e.Public != "":
			pub, err := parsePublicPEM([]byte(e.Public))
			if err != nil {
				return nil, fmt.Errorf("key %s/%s: %w", e.Issuer, e.KID, err)
			}
			key.Public = pub
		default:
			return nil, fmt.Errorf("key %s/%s: no material", e.Issuer, e.KID)
		}
		if err := reg.Add(key); err != nil {
			return nil, err
		}
	}
	return reg, nil
}

func parsePublicPEM(data []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("invalid PEM block")
	}
	switch block.Type {
	case "PUBLIC KEY":
		parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		pub, ok := parsed.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("public key is not RSA")
		}
		return pub, nil
	case "RSA PUBLIC KEY":
		return x509.ParsePKCS1PublicKey(block.Bytes)
	}
	return nil, fmt.Errorf("unsupported PEM type %q", block.Type)
}
