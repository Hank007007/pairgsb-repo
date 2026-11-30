package webauthn_test

import (
	"testing"

	"passfence/internal/registry"
)

func newTestRegistry(t *testing.T, id string, publicKey []byte, alg int, signCount uint32) *registry.Memory {
	t.Helper()
	reg := registry.NewMemory()
	err := reg.Register(&registry.Credential{
		ID:         id,
		UserID:     "user-1",
		PublicKey:  publicKey,
		Alg:        alg,
		SignCount:  signCount,
		Transports: []string{"internal"},
		UserHandle: []byte("user-1-handle"),
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	return reg
}
