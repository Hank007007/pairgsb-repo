package dekwrap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"kekcarousel/internal/kekring"
)

func rotationTestKey(seed byte) []byte {
	return bytes.Repeat([]byte{seed}, 32)
}

func TestUnwrapUsesRecordedVersionAfterRotation(t *testing.T) {
	oldKey := rotationTestKey(1)
	newKey := rotationTestKey(2)
	ring := kekring.New()
	ring.Add(1, kekring.StateActive, oldKey)
	wrapper := New(ring)

	dek := []byte("rotation-dek-material")
	blob, wrappedVer, err := wrapper.Wrap("d1", dek, ActiveVersion)
	if err != nil {
		t.Fatalf("wrap v1: %v", err)
	}
	if wrappedVer != 1 {
		t.Fatalf("wrapped version = %d, want 1", wrappedVer)
	}

	ring.Add(1, kekring.StateRetired, oldKey)
	ring.Add(2, kekring.StateActive, newKey)

	got, err := wrapper.Unwrap("d1", blob, 1)
	if err != nil {
		t.Fatalf("unwrap recorded retired v1: %v", err)
	}
	if !bytes.Equal(got, dek) {
		t.Fatalf("unwrapped dek = %q, want %q", got, dek)
	}

	if _, err := wrapper.Unwrap("d1", blob, 2); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("unwrap v1 blob as v2 error = %v, want ErrVersionMismatch", err)
	}
	if _, err := wrapper.Unwrap("d1", blob, 42); !errors.Is(err, kekring.ErrUnknownVersion) {
		t.Fatalf("unwrap unknown recorded version error = %v, want ErrUnknownVersion", err)
	}
}

func TestWrapRefusesRetiredVersion(t *testing.T) {
	key1 := rotationTestKey(1)
	key2 := rotationTestKey(2)
	ring := kekring.New()
	ring.Add(1, kekring.StateActive, key1)
	wrapper := New(ring)

	blob, _, err := wrapper.Wrap("d1", []byte("dek"), ActiveVersion)
	if err != nil {
		t.Fatalf("wrap before rotation: %v", err)
	}

	ring.Add(1, kekring.StateRetired, key1)
	ring.Add(2, kekring.StateActive, key2)

	if _, _, err := wrapper.Wrap("d1", []byte("new-dek"), 1); !errors.Is(err, ErrWrapVersionNotActive) {
		t.Fatalf("wrap under retired v1 error = %v, want ErrWrapVersionNotActive", err)
	}

	newBlob, newVer, err := wrapper.Wrap("d1", []byte("new-dek"), ActiveVersion)
	if err != nil {
		t.Fatalf("wrap under active v2: %v", err)
	}
	if newVer != 2 {
		t.Fatalf("active wrap version = %d, want 2", newVer)
	}
	if _, err := wrapper.Unwrap("d1", newBlob, newVer); err != nil {
		t.Fatalf("unwrap active v2 blob: %v", err)
	}

	if _, err := wrapper.Unwrap("d1", blob, 1); err != nil {
		t.Fatalf("old v1 blob remains readable after rotation: %v", err)
	}
}

func TestRelabelledSameMaterialBlobIsRejectedByAAD(t *testing.T) {
	key := rotationTestKey(7)
	ring := kekring.New()
	ring.Add(1, kekring.StateActive, key)
	wrapper := New(ring)

	dek := []byte("00112233445566778899aabbccddeeff")
	original, _, err := wrapper.Wrap("dek-x", dek, ActiveVersion)
	if err != nil {
		t.Fatalf("wrap original v1 blob: %v", err)
	}

	// The same KEK material is re-imported under v1 (retired) and v2 (active).
	ring.Add(1, kekring.StateRetired, key)
	ring.Add(2, kekring.StateActive, key)

	forged := append([]byte(nil), original...)
	binary.BigEndian.PutUint32(forged[:versionPrefixLen], 2)

	if got, err := wrapper.Unwrap("dek-x", forged, 2); err == nil {
		t.Fatalf("relabelled cross-version blob decrypted to %q", got)
	}
	if got, err := wrapper.Unwrap("dek-x", original, 1); err != nil || !bytes.Equal(got, dek) {
		t.Fatalf("original v1 blob after rotation: got %q err %v", got, err)
	}
}
