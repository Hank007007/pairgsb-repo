package store

import (
	"bytes"
	"errors"
	"testing"
)

func TestUpdateMovesBlobAndRecordedVersionTogether(t *testing.T) {
	meta := NewMeta()
	oldBlob := []byte("old-wrapped-blob")
	if err := meta.Create(Record{ID: "d1", Blob: oldBlob, KekVer: 1}); err != nil {
		t.Fatalf("create: %v", err)
	}

	newBlob := []byte("new-wrapped-blob")
	if err := meta.Update("d1", newBlob, 2); err != nil {
		t.Fatalf("update: %v", err)
	}

	rec, err := meta.Get("d1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !bytes.Equal(rec.Blob, newBlob) {
		t.Fatalf("blob = %q, want %q", rec.Blob, newBlob)
	}
	if rec.KekVer != 2 {
		t.Fatalf("KekVer = %d, want 2", rec.KekVer)
	}

	newBlob[0] = 'X'
	again, err := meta.Get("d1")
	if err != nil {
		t.Fatalf("get after mutating caller blob: %v", err)
	}
	if string(again.Blob) != "new-wrapped-blob" {
		t.Fatalf("stored blob aliased caller slice: %q", again.Blob)
	}
}

func TestUpdateMissingRecordReturnsNotFound(t *testing.T) {
	meta := NewMeta()
	if err := meta.Update("missing", []byte("blob"), 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing error = %v, want ErrNotFound", err)
	}
}
