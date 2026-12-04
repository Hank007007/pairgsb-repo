package ca

import (
	"crypto/ed25519"
	"crypto/rand"
	"reflect"
	"testing"
	"time"

	"gatepost/internal/role"
)

func testAuthority(t *testing.T) *Authority {
	t.Helper()
	a, err := New(2 * time.Hour)
	if err != nil {
		t.Fatalf("new authority: %v", err)
	}
	return a
}

func testUserKey(t *testing.T) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate user key: %v", err)
	}
	return pub
}

func TestSignUserCertShortRequestedTTL(t *testing.T) {
	a := testAuthority(t)
	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	req := SignRequest{
		User:     "alice",
		Groups:   []string{"payments"},
		RoleName: "developer",
		Role: role.Role{
			PrincipalTemplates: []string{"{user}"},
			AllowedHosts:       []string{"dev-*:22"},
			MaxTTL:             "1h",
			AllowPTY:           true,
			SourceCIDRs:        []string{"10.20.0.0/16"},
		},
		PublicKey: testUserKey(t),
		TTL:       10 * time.Minute,
		Now:       now,
	}

	signed, err := a.SignUserCert(req)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if got, want := signed.Cert.ValidPrincipals, []string{"alice"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("principals = %v, want %v", got, want)
	}
	if got, want := signed.Cert.ValidAfter, uint64(now.Unix()); got != want {
		t.Fatalf("valid after = %d, want %d", got, want)
	}
	if got, want := signed.Cert.ValidBefore, uint64(now.Add(10*time.Minute).Unix()); got != want {
		t.Fatalf("valid before = %d, want %d", got, want)
	}
	if signed.Cert.CertType != 1 {
		t.Fatalf("cert type = %d, want user certificate", signed.Cert.CertType)
	}
	if signed.Cert.KeyId != "alice" {
		t.Fatalf("key id = %q, want alice", signed.Cert.KeyId)
	}
	if signed.Cert.Permissions.CriticalOptions["permit-pty"] != "yes" {
		t.Fatalf("permit-pty = %q, want yes", signed.Cert.Permissions.CriticalOptions["permit-pty"])
	}
}

func TestSignUserCertIncrementsSerial(t *testing.T) {
	a := testAuthority(t)
	base := SignRequest{
		User:     "bob",
		Groups:   []string{"infra"},
		RoleName: "developer",
		Role: role.Role{
			PrincipalTemplates: []string{"{user}"},
			MaxTTL:             "1h",
			AllowPTY:           true,
		},
		TTL: time.Minute,
	}
	first := base
	first.PublicKey = testUserKey(t)
	s1, err := a.SignUserCert(first)
	if err != nil {
		t.Fatalf("sign first: %v", err)
	}
	second := base
	second.PublicKey = testUserKey(t)
	s2, err := a.SignUserCert(second)
	if err != nil {
		t.Fatalf("sign second: %v", err)
	}
	if s2.Serial <= s1.Serial {
		t.Fatalf("serial did not advance: %d then %d", s1.Serial, s2.Serial)
	}
	if s1.Fingerprint == s2.Fingerprint {
		t.Fatalf("distinct certificates share a fingerprint")
	}
}

func TestTrustStoreRejectsUnknownIssuer(t *testing.T) {
	trusted := testAuthority(t)
	other := testAuthority(t)
	trust := NewTrustStore(trusted.PublicKey())

	if !trust.Trusted(trusted.PublicKey()) {
		t.Fatalf("configured CA is not trusted")
	}
	if trust.Trusted(other.PublicKey()) {
		t.Fatalf("unconfigured CA is trusted")
	}
}
