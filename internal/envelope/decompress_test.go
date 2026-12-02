package envelope

import (
	"bytes"
	"strings"
	"testing"

	"claimthaw/internal/testenv"
)

func TestDecompressRoundTrip(t *testing.T) {
	plain := []byte(`{"sub":"alice","tenant":"acme"}`)
	compressed, err := testenv.Compress(plain)
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	got, err := Decompress(compressed, Limits{MaxCompressed: 1 << 12, MaxInflated: 1 << 12})
	if err != nil {
		t.Fatalf("Decompress: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("got %q, want %q", got, plain)
	}
}

func TestDecompressCompressedLimit(t *testing.T) {
	compressed, err := testenv.Compress([]byte(strings.Repeat("a", 256)))
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	if _, err := Decompress(compressed, Limits{MaxCompressed: len(compressed) - 1}); err == nil {
		t.Fatal("expected compressed-size limit error")
	}
}

func TestDecompressRejectsNonZlib(t *testing.T) {
	if _, err := Decompress([]byte("not a zlib stream"), DefaultLimits); err == nil {
		t.Fatal("expected error for non-zlib payload")
	}
}
