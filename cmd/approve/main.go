// Command approve signs an approval token with an approver's private key.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"breakseal/internal/approval"
)

func main() {
	approver := flag.String("approver", "", "approver identity")
	requestID := flag.String("request", "", "unique request id")
	credential := flag.String("credential", "", "escrow credential id")
	version := flag.Int("version", 1, "escrow version")
	keyPath := flag.String("key", "", "Ed25519 private key, base64")
	issuedAt := flag.Duration("ago", 0, "backdate the issue time by this duration")
	flag.Parse()

	if *approver == "" || *requestID == "" || *credential == "" || *keyPath == "" {
		fmt.Fprintln(os.Stderr, "approver, request, credential and key are required")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*keyPath)
	if err != nil {
		log.Fatal(err)
	}
	key, err := base64.StdEncoding.DecodeString(string(trimSpace(raw)))
	if err != nil || len(key) != ed25519.PrivateKeySize {
		log.Fatal("invalid private key")
	}
	a := approval.Sign(approval.Approval{
		Approver:     *approver,
		RequestID:    *requestID,
		CredentialID: *credential,
		Version:      *version,
		IssuedAt:     time.Now().UTC().Add(-*issuedAt),
	}, ed25519.PrivateKey(key))
	token, err := approval.Encode(a)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(token)
}

func trimSpace(b []byte) []byte {
	start, end := 0, len(b)
	for start < end && (b[start] == ' ' || b[start] == '\n' || b[start] == '\r' || b[start] == '\t') {
		start++
	}
	for end > start && (b[end-1] == ' ' || b[end-1] == '\n' || b[end-1] == '\r' || b[end-1] == '\t') {
		end--
	}
	return b[start:end]
}
