package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPutStoresContentAndDigest(t *testing.T) {
	dir := t.TempDir()
	b := &Blobs{Root: dir}
	key, n, digest, err := b.Put("acme", "a.txt", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("n = %d", n)
	}
	if digest == "" {
		t.Fatal("empty digest")
	}
	if key != "acme/a.txt" {
		t.Fatalf("key = %q", key)
	}
	data, err := os.ReadFile(filepath.Join(dir, "acme", "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Fatalf("data = %q", data)
	}
}

func TestOpenReadsStoredBlob(t *testing.T) {
	dir := t.TempDir()
	b := &Blobs{Root: dir}
	key, _, _, err := b.Put("acme", "a.txt", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := b.Open("acme", key)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	buf := make([]byte, 5)
	if _, err := f.Read(buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "hello" {
		t.Fatalf("buf = %q", buf)
	}
}

func TestMetaRoundTrip(t *testing.T) {
	dir := t.TempDir()
	m := &Meta{Root: dir}
	rec := Record{Tenant: "acme", Key: "acme/a.txt", Name: "a.txt", Size: 5, Digest: "abc"}
	if err := m.Write(rec); err != nil {
		t.Fatal(err)
	}
	got, err := m.Load("acme", "acme/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "a.txt" || got.Size != 5 || got.Digest != "abc" {
		t.Fatalf("rec = %+v", got)
	}
}

func TestMetaMissing(t *testing.T) {
	m := &Meta{Root: t.TempDir()}
	if _, err := m.Load("acme", "nope"); err != ErrRecordNotFound {
		t.Fatalf("err = %v", err)
	}
}
