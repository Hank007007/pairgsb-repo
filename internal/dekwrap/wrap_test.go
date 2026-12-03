package dekwrap

import (
	"errors"
	"testing"

	"kekcarousel/internal/kekring"
)

func testRing(t *testing.T) *kekring.Ring {
	t.Helper()
	r := kekring.New()
	r.Add(1, kekring.StateActive, []byte("0123456789abcdef0123456789abcdef"))
	return r
}

func TestWrapUnwrapRoundTrip(t *testing.T) {
	w := New(testRing(t))
	dek := []byte("a-32-byte-dek-for-testing-123456")

	blob, ver, err := w.Wrap("dek-1", dek, ActiveVersion)
	if err != nil {
		t.Fatalf("wrap: %v", err)
	}
	if ver != 1 {
		t.Fatalf("wrap version = %d, want 1", ver)
	}
	if len(blob) <= versionPrefixLen {
		t.Fatalf("blob too short: %d", len(blob))
	}

	got, err := w.Unwrap("dek-1", blob, ver)
	if err != nil {
		t.Fatalf("unwrap: %v", err)
	}
	if string(got) != string(dek) {
		t.Fatalf("unwrapped dek = %q, want %q", got, dek)
	}
}

func TestWrapReturnsDistinctBlobs(t *testing.T) {
	w := New(testRing(t))
	dek := []byte("same-dek")

	a, _, err := w.Wrap("dek-1", dek, ActiveVersion)
	if err != nil {
		t.Fatalf("wrap a: %v", err)
	}
	b, _, err := w.Wrap("dek-1", dek, ActiveVersion)
	if err != nil {
		t.Fatalf("wrap b: %v", err)
	}
	if string(a) == string(b) {
		t.Fatal("two wraps of the same dek produced identical blobs")
	}
}

func TestUnwrapWrongDEKIDFails(t *testing.T) {
	w := New(testRing(t))
	dek := []byte("dek-material")

	blob, ver, err := w.Wrap("dek-1", dek, ActiveVersion)
	if err != nil {
		t.Fatalf("wrap: %v", err)
	}
	if _, err := w.Unwrap("dek-2", blob, ver); err == nil {
		t.Fatal("unwrap under a different dek id succeeded")
	}
}

func TestUnwrapRejectsShortBlob(t *testing.T) {
	w := New(testRing(t))
	if _, err := w.Unwrap("dek-1", []byte{0, 0}, 1); err == nil {
		t.Fatal("unwrap of a truncated blob succeeded")
	}
}

func TestWrapWithoutActiveVersion(t *testing.T) {
	w := New(kekring.New())
	_, _, err := w.Wrap("dek-1", []byte("x"), ActiveVersion)
	if !errors.Is(err, ErrNoActiveVersion) {
		t.Fatalf("err = %v, want ErrNoActiveVersion", err)
	}
}

func TestWrapPinnedVersion(t *testing.T) {
	w := New(testRing(t))

	blob, ver, err := w.Wrap("dek-1", []byte("x"), 1)
	if err != nil {
		t.Fatalf("wrap: %v", err)
	}
	if ver != 1 {
		t.Fatalf("wrap version = %d, want 1", ver)
	}

	got, err := w.Unwrap("dek-1", blob, 1)
	if err != nil {
		t.Fatalf("unwrap: %v", err)
	}
	if string(got) != "x" {
		t.Fatalf("dek = %q", got)
	}
}

func TestWrapUnknownVersionFails(t *testing.T) {
	w := New(testRing(t))
	if _, _, err := w.Wrap("dek-1", []byte("x"), 9); err == nil {
		t.Fatal("wrap under an unknown version succeeded")
	}
}

func TestBlobCarriesVersionPrefix(t *testing.T) {
	w := New(testRing(t))
	blob, _, err := w.Wrap("dek-1", []byte("x"), ActiveVersion)
	if err != nil {
		t.Fatalf("wrap: %v", err)
	}
	_, ver, err := splitBlob(blob)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if ver != 1 {
		t.Fatalf("prefix version = %d, want 1", ver)
	}
}
