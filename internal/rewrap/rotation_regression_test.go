package rewrap

import (
	"bytes"
	"encoding/binary"
	"log"
	"testing"

	"kekcarousel/internal/dekwrap"
	"kekcarousel/internal/kekring"
	"kekcarousel/internal/store"
)

func rotationRegressionKey(seed byte) []byte {
	return bytes.Repeat([]byte{seed}, 32)
}

func rotationRegressionRing() (*kekring.Ring, map[int][]byte) {
	keys := map[int][]byte{
		1: rotationRegressionKey(1),
		2: rotationRegressionKey(2),
		3: rotationRegressionKey(3),
	}
	ring := kekring.New()
	ring.Add(1, kekring.StateRetired, keys[1])
	ring.Add(2, kekring.StateRetired, keys[2])
	ring.Add(3, kekring.StateActive, keys[3])
	return ring, keys
}

func rotationRegressionBlob(t *testing.T, id string, version int, key []byte, dek []byte) []byte {
	t.Helper()
	ring := kekring.New()
	ring.Add(version, kekring.StateActive, key)
	wrapper := dekwrap.New(ring)
	blob, gotVersion, err := wrapper.Wrap(id, dek, dekwrap.ActiveVersion)
	if err != nil {
		t.Fatalf("wrap fixture v%d: %v", version, err)
	}
	if gotVersion != version {
		t.Fatalf("fixture version = %d, want %d", gotVersion, version)
	}
	return blob
}

func TestRunSelectsOnlyPreviousGenerationAndConverges(t *testing.T) {
	ring, keys := rotationRegressionRing()
	meta := store.NewMeta()
	wrapper := dekwrap.New(ring)

	oldTwoGenerationsBlob := rotationRegressionBlob(t, "old-two-generations", 1, keys[1], []byte("dek-v1"))
	previousBlob := rotationRegressionBlob(t, "previous", 2, keys[2], []byte("dek-v2"))
	records := []store.Record{
		{ID: "old-two-generations", Blob: oldTwoGenerationsBlob, KekVer: 1},
		{ID: "previous", Blob: previousBlob, KekVer: 2},
		{ID: "future", Blob: []byte("future-version-placeholder"), KekVer: 4},
		{ID: "absent", Blob: []byte("unknown-version-placeholder"), KekVer: 9},
	}
	for _, record := range records {
		if err := meta.Create(record); err != nil {
			t.Fatalf("create %s: %v", record.ID, err)
		}
	}

	job := New(meta, ring, wrapper, log.New(&bytes.Buffer{}, "", 0))

	dryRun, err := job.Run(true)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if dryRun.Scanned != 1 || dryRun.Changed != 1 || !dryRun.DryRun {
		t.Fatalf("dry run result = %+v, want scanned=1 changed=1 dryRun=true", dryRun)
	}
	dryPrevious, err := meta.Get("previous")
	if err != nil {
		t.Fatalf("get previous after dry run: %v", err)
	}
	if dryPrevious.KekVer != 2 || !bytes.Equal(dryPrevious.Blob, previousBlob) {
		t.Fatalf("dry run mutated previous record: ver=%d blob-equal=%v", dryPrevious.KekVer, bytes.Equal(dryPrevious.Blob, previousBlob))
	}

	realRun, err := job.Run(false)
	if err != nil {
		t.Fatalf("real run: %v", err)
	}
	if realRun.Scanned != 1 || realRun.Changed != 1 || realRun.DryRun {
		t.Fatalf("real run result = %+v, want scanned=1 changed=1 dryRun=false", realRun)
	}

	migrated, err := meta.Get("previous")
	if err != nil {
		t.Fatalf("get migrated previous: %v", err)
	}
	if migrated.KekVer != 3 {
		t.Fatalf("migrated KekVer = %d, want 3", migrated.KekVer)
	}
	if blobVersion := int(binary.BigEndian.Uint32(migrated.Blob[:4])); blobVersion != 3 {
		t.Fatalf("migrated blob prefix = v%d, want v3", blobVersion)
	}
	if bytes.Equal(migrated.Blob, previousBlob) {
		t.Fatal("rewrap did not replace the blob")
	}
	migratedDEK, err := wrapper.Unwrap("previous", migrated.Blob, migrated.KekVer)
	if err != nil {
		t.Fatalf("unwrap migrated record: %v", err)
	}
	if string(migratedDEK) != "dek-v2" {
		t.Fatalf("migrated DEK = %q, want dek-v2", migratedDEK)
	}

	unchanged := []struct {
		id      string
		version int
		blob    []byte
	}{
		{"old-two-generations", 1, oldTwoGenerationsBlob},
		{"future", 4, []byte("future-version-placeholder")},
		{"absent", 9, []byte("unknown-version-placeholder")},
	}
	for _, want := range unchanged {
		got, err := meta.Get(want.id)
		if err != nil {
			t.Fatalf("get %s: %v", want.id, err)
		}
		if got.KekVer != want.version || !bytes.Equal(got.Blob, want.blob) {
			t.Fatalf("record %s changed: ver=%d blob=%x", want.id, got.KekVer, got.Blob)
		}
	}

	secondRun, err := job.Run(false)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if secondRun.Scanned != 0 || secondRun.Changed != 0 {
		t.Fatalf("second run result = %+v, want no pending records", secondRun)
	}
	afterSecond, err := meta.Get("previous")
	if err != nil {
		t.Fatalf("get previous after second run: %v", err)
	}
	if afterSecond.KekVer != 3 || !bytes.Equal(afterSecond.Blob, migrated.Blob) {
		t.Fatal("second pass rewrote an already current record")
	}
}
