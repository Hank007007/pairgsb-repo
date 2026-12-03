package store

import (
	"errors"
	"testing"
	"time"
)

func fixedClock() time.Time {
	return time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
}

func TestCreateAndGet(t *testing.T) {
	m := NewMeta()
	m.SetClock(fixedClock)

	if err := m.Create(Record{ID: "a", Blob: []byte("blob-a"), KekVer: 1}); err != nil {
		t.Fatalf("create: %v", err)
	}

	rec, err := m.Get("a")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if string(rec.Blob) != "blob-a" {
		t.Fatalf("blob = %q", rec.Blob)
	}
	if rec.KekVer != 1 {
		t.Fatalf("kek version = %d, want 1", rec.KekVer)
	}
	if !rec.CreatedAt.Equal(fixedClock()) {
		t.Fatalf("created at = %v", rec.CreatedAt)
	}
}

func TestCreateDuplicateFails(t *testing.T) {
	m := NewMeta()
	if err := m.Create(Record{ID: "a"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Create(Record{ID: "a"}); err == nil {
		t.Fatal("duplicate create succeeded")
	}
}

func TestGetMissing(t *testing.T) {
	m := NewMeta()
	_, err := m.Get("nope")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestListSorted(t *testing.T) {
	m := NewMeta()
	for _, id := range []string{"c", "a", "b"} {
		if err := m.Create(Record{ID: id}); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	got := m.List()
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[0].ID != "a" || got[1].ID != "b" || got[2].ID != "c" {
		t.Fatalf("order = %s,%s,%s", got[0].ID, got[1].ID, got[2].ID)
	}
}

func TestGetReturnsCopy(t *testing.T) {
	m := NewMeta()
	if err := m.Create(Record{ID: "a", Blob: []byte("abc")}); err != nil {
		t.Fatalf("create: %v", err)
	}
	rec, _ := m.Get("a")
	rec.Blob[0] = 'z'

	again, _ := m.Get("a")
	if string(again.Blob) != "abc" {
		t.Fatalf("stored blob mutated through get copy: %q", again.Blob)
	}
}
