package cbor

import (
	"bytes"
	"testing"
)

func TestRoundTripIntKeys(t *testing.T) {
	in := map[int64]any{
		1:  int64(2),
		3:  int64(-7),
		-1: int64(1),
		-2: []byte{0x01, 0x02, 0x03, 0x04},
		-3: []byte{0x05, 0x06, 0x07, 0x08},
	}
	raw, err := Marshal(in)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	out, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	got, ok := out.(map[int64]any)
	if !ok {
		t.Fatalf("decoded to %T, want map[int64]any", out)
	}
	for k, want := range in {
		gv, present := got[k]
		if !present {
			t.Fatalf("key %d missing", k)
		}
		switch w := want.(type) {
		case int64:
			if gv != w {
				t.Fatalf("key %d: got %v want %v", k, gv, w)
			}
		case []byte:
			if !bytes.Equal(gv.([]byte), w) {
				t.Fatalf("key %d: byte mismatch", k)
			}
		}
	}
}

func TestUnmarshalRejectsIndefinite(t *testing.T) {
	if _, err := Unmarshal([]byte{0x7f}); err == nil {
		t.Fatal("expected error for indefinite-length text string")
	}
}

func TestUnmarshalRejectsTrailing(t *testing.T) {
	if _, err := Unmarshal([]byte{0x01, 0x7f}); err == nil {
		t.Fatal("expected error for trailing bytes")
	}
}

func TestMarshalArray(t *testing.T) {
	raw, err := Marshal([]any{int64(1), "a", []byte{0xff}})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	out, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	arr, ok := out.([]any)
	if !ok || len(arr) != 3 {
		t.Fatalf("decoded to %T, want []any of length 3", out)
	}
	if arr[1] != "a" {
		t.Fatalf("second element = %v, want \"a\"", arr[1])
	}
}
