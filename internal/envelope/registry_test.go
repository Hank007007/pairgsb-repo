package envelope

import (
	"errors"
	"testing"
)

type testCodec struct {
	kind string
}

func (c testCodec) Kind() string { return c.kind }

func (c testCodec) Decode(raw []byte) (any, error) {
	var v map[string]any
	if err := decodeJSONObject(raw, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func TestRegisterAndLookup(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(testCodec{kind: "user.signup"}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	codec, ok := reg.Lookup("user.signup")
	if !ok {
		t.Fatalf("Lookup(user.signup) not found")
	}
	if codec.Kind() != "user.signup" {
		t.Errorf("Kind = %q", codec.Kind())
	}
	if reg.Len() != 1 {
		t.Errorf("Len = %d, want 1", reg.Len())
	}
}

func TestRegisterRejectsEmptyKind(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(testCodec{kind: "  "}); !errors.Is(err, ErrEmptyKind) {
		t.Fatalf("err = %v, want ErrEmptyKind", err)
	}
}

func TestRegisterRejectsNilCodec(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(nil); !errors.Is(err, ErrNilCodec) {
		t.Fatalf("err = %v, want ErrNilCodec", err)
	}
}

func TestDefaultRegistryHasBuiltins(t *testing.T) {
	reg := NewDefaultRegistry()
	for _, kind := range []string{"order.created", "payment.settled"} {
		if _, ok := reg.Lookup(kind); !ok {
			t.Errorf("default registry missing %q", kind)
		}
	}
}

func TestLookupUnknown(t *testing.T) {
	reg := NewDefaultRegistry()
	if _, ok := reg.Lookup("nothing.here"); ok {
		t.Fatalf("Lookup(nothing.here) unexpectedly found")
	}
}
