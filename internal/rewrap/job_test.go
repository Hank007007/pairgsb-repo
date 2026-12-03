package rewrap

import (
	"bytes"
	"log"
	"testing"

	"kekcarousel/internal/dekwrap"
	"kekcarousel/internal/kekring"
	"kekcarousel/internal/store"
)

func singleVersionRing(t *testing.T) *kekring.Ring {
	t.Helper()
	r := kekring.New()
	r.Add(1, kekring.StateActive, []byte("0123456789abcdef0123456789abcdef"))
	return r
}

func TestRunWithNoRecords(t *testing.T) {
	ring := singleVersionRing(t)
	meta := store.NewMeta()
	job := New(meta, ring, dekwrap.New(ring), log.New(&bytes.Buffer{}, "", 0))

	res, err := job.Run(false)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Scanned != 0 || res.Changed != 0 {
		t.Fatalf("result = %+v, want zero counts", res)
	}
}

func TestRunSkipsRecordsOnActiveVersion(t *testing.T) {
	ring := singleVersionRing(t)
	meta := store.NewMeta()
	w := dekwrap.New(ring)

	for _, id := range []string{"a", "b"} {
		blob, ver, err := w.Wrap(id, []byte("dek-"+id), dekwrap.ActiveVersion)
		if err != nil {
			t.Fatalf("wrap %s: %v", id, err)
		}
		if err := meta.Create(store.Record{ID: id, Blob: blob, KekVer: ver}); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}

	job := New(meta, ring, w, log.New(&bytes.Buffer{}, "", 0))
	res, err := job.Run(false)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Scanned != 0 || res.Changed != 0 {
		t.Fatalf("result = %+v, want no work on an up-to-date record set", res)
	}
}

func TestDryRunReportsNoWrites(t *testing.T) {
	ring := singleVersionRing(t)
	meta := store.NewMeta()
	job := New(meta, ring, dekwrap.New(ring), log.New(&bytes.Buffer{}, "", 0))

	res, err := job.Run(true)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !res.DryRun {
		t.Fatal("dry run result did not set DryRun")
	}
}

func TestRunWithoutActiveVersion(t *testing.T) {
	ring := kekring.New()
	meta := store.NewMeta()
	job := New(meta, ring, dekwrap.New(ring), log.New(&bytes.Buffer{}, "", 0))

	if _, err := job.Run(false); err == nil {
		t.Fatal("run on a ring without an active version succeeded")
	}
}
