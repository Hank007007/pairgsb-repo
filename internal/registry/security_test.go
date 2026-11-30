package registry_test

import (
	"bytes"
	"testing"

	"passfence/internal/registry"
)

func TestSecurityGetByIDReturnsDetachedCopy(t *testing.T) {
	reg := registry.NewMemory()
	original := &registry.Credential{
		ID:         "c1",
		UserID:     "user-1",
		PublicKey:  []byte{1, 2, 3},
		Alg:        -7,
		SignCount:  7,
		Transports: []string{"internal"},
		UserHandle: []byte("handle"),
	}
	if err := reg.Register(original); err != nil {
		t.Fatalf("Register: %v", err)
	}

	got, err := reg.GetByID("c1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	got.SignCount = 9999
	got.PublicKey[0] = 0xff
	got.Transports[0] = "tampered"
	got.UserHandle[0] = 'x'

	reread, err := reg.GetByID("c1")
	if err != nil {
		t.Fatalf("second GetByID: %v", err)
	}
	if reread.SignCount != 7 {
		t.Fatalf("SignCount leaked across copies: %d, want 7", reread.SignCount)
	}
	if !bytes.Equal(reread.PublicKey, []byte{1, 2, 3}) {
		t.Fatalf("PublicKey leaked across copies: %v", reread.PublicKey)
	}
	if reread.Transports[0] != "internal" {
		t.Fatalf("Transports leaked across copies: %v", reread.Transports)
	}
	if string(reread.UserHandle) != "handle" {
		t.Fatalf("UserHandle leaked across copies: %q", reread.UserHandle)
	}
}

func TestSecurityAdvanceCounterPersists(t *testing.T) {
	reg := registry.NewMemory()
	if err := reg.Register(&registry.Credential{ID: "c1", SignCount: 5}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := reg.AdvanceCounter("c1", 6); err != nil {
		t.Fatalf("AdvanceCounter: %v", err)
	}
	got, err := reg.GetByID("c1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.SignCount != 6 {
		t.Fatalf("SignCount = %d, want 6", got.SignCount)
	}

	if err := reg.AdvanceCounter("c1", 6); err == nil {
		t.Fatal("equal counter was accepted, want regression error")
	}
}
