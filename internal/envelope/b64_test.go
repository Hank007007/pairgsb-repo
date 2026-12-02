package envelope

import (
	"bytes"
	"testing"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	for size := 1; size <= 64; size++ {
		in := make([]byte, size)
		for i := range in {
			in[i] = byte(i*7 + size)
		}
		enc := Encode(in)
		got, err := DecodeSegment(enc)
		if err != nil {
			t.Fatalf("size %d: DecodeSegment(%q): %v", size, enc, err)
		}
		if !bytes.Equal(got, in) {
			t.Fatalf("size %d: got %x, want %x", size, got, in)
		}
		if Encode(got) != enc {
			t.Fatalf("size %d: re-encoding %q produced %q", size, enc, Encode(got))
		}
	}
}

func TestDecodeSegmentRejectsEmpty(t *testing.T) {
	if _, err := DecodeSegment(""); err == nil {
		t.Fatal("DecodeSegment(\"\") returned no error")
	}
}

func TestIsCanonical(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"AQID", true},
		{"AQI", true},
		{"-_8", true},
		{"AQID=", false},
		{"AQ+D", false},
		{"AQ/D", false},
		{"", false},
		{"AQID ", false},
	}
	for _, tc := range cases {
		if got := isCanonical(tc.in); got != tc.want {
			t.Errorf("isCanonical(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
