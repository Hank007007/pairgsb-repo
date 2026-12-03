package filter

import "testing"

func mustDecode(t *testing.T, src string) *Value {
	t.Helper()
	v, err := DecodeFilter([]byte(src))
	if err != nil {
		t.Fatalf("DecodeFilter(%q): %v", src, err)
	}
	return v
}

func TestDecodeFilterPreservesKeyOrder(t *testing.T) {
	v := mustDecode(t, `{"region":"eu","status":{"$eq":"active"}}`)
	if v.Kind != Object || len(v.Members) != 2 {
		t.Fatalf("unexpected shape: %+v", v)
	}
	if v.Members[0].Key != "region" || v.Members[1].Key != "status" {
		t.Fatalf("key order not preserved: %q, %q", v.Members[0].Key, v.Members[1].Key)
	}
}

func TestDecodeFilterScalarKinds(t *testing.T) {
	v := mustDecode(t, `{"n":null,"b":true,"f":false,"i":42,"s":"hi"}`)
	cases := []struct {
		key  string
		kind Kind
	}{
		{"n", Null},
		{"b", Bool},
		{"f", Bool},
		{"i", Number},
		{"s", String},
	}
	for _, c := range cases {
		got, ok := v.Get(c.key)
		if !ok {
			t.Fatalf("missing key %q", c.key)
		}
		if got.Kind != c.kind {
			t.Fatalf("%q: kind = %v, want %v", c.key, got.Kind, c.kind)
		}
	}
}

func TestDecodeFilterStringEscapes(t *testing.T) {
	v := mustDecode(t, `{"s":"a\"b\\c\té"}`)
	s, ok := v.Get("s")
	if !ok {
		t.Fatal("missing key s")
	}
	str, _ := s.StringValue()
	if want := "a\"b\\c\té"; str != want {
		t.Fatalf("string = %q, want %q", str, want)
	}
}

func TestDecodeFilterNestedArrays(t *testing.T) {
	v := mustDecode(t, `{"$and":[{"a":1},{"b":[1,2,{"c":3}]}]}`)
	and, ok := v.Get("$and")
	if !ok {
		t.Fatal("missing $and")
	}
	if and.Kind != Array || len(and.Items) != 2 {
		t.Fatalf("unexpected $and shape: %+v", and)
	}
}

func TestDecodeFilterRejectsMalformed(t *testing.T) {
	for _, src := range []string{
		``,
		`{`,
		`{"a":}`,
		`{"a" 1}`,
		`[1,2`,
		`{"a": "unterminated}`,
	} {
		if _, err := DecodeFilter([]byte(src)); err == nil {
			t.Errorf("DecodeFilter(%q) succeeded, want error", src)
		}
	}
}

func TestCanonicalOrdersKeysDeterministically(t *testing.T) {
	a := Canonical(mustDecode(t, `{"b":1,"a":2}`))
	b := Canonical(mustDecode(t, `{"a":2,"b":1}`))
	if Format(a) != Format(b) {
		t.Fatalf("canonical forms differ: %s vs %s", Format(a), Format(b))
	}
	if got, want := Format(a), `{"a":2,"b":1}`; got != want {
		t.Fatalf("canonical = %s, want %s", got, want)
	}
}

func TestCanonicalNestedEq(t *testing.T) {
	short := Canonical(mustDecode(t, `{"status":"active"}`))
	long := Canonical(mustDecode(t, `{"status":{"$eq":"active"}}`))
	if Format(short) != Format(long) {
		t.Fatalf("nested $eq not folded: %s vs %s", Format(short), Format(long))
	}
}

func TestCanonicalNumberLiterals(t *testing.T) {
	v := Canonical(mustDecode(t, `{"n":1.50}`))
	if got, want := Format(v), `{"n":1.50}`; got != want {
		t.Fatalf("canonical = %s, want %s", got, want)
	}
}

func TestFormatEscapesControlCharacters(t *testing.T) {
	v := Canonical(mustDecode(t, `{"s":"tab\there"}`))
	if got, want := Format(v), `{"s":"tab\u0009here"}`; got != want {
		t.Fatalf("Format = %s, want %s", got, want)
	}
}

func TestCheckAllowsOrdinaryOperators(t *testing.T) {
	v := mustDecode(t, `{"$and":[{"age":{"$gt":21}},{"status":{"$in":["active","new"]}}]}`)
	if err := Check(v, Policy{}); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestCheckStrictRejectsWhereAtRoot(t *testing.T) {
	v := mustDecode(t, `{"$where":"true"}`)
	err := Check(v, Policy{Strict: true})
	if err == nil {
		t.Fatal("Check succeeded, want error")
	}
	opErr, ok := err.(*OperatorError)
	if !ok {
		t.Fatalf("error = %T, want *OperatorError", err)
	}
	if opErr.Operator != "$where" {
		t.Fatalf("operator = %q, want $where", opErr.Operator)
	}
}

func TestCheckAllowsRegexAtDepth(t *testing.T) {
	v := mustDecode(t, `{"$or":[{"name":{"$regex":"^a"}},{"age":3}]}`)
	if err := Check(v, Policy{}); err != nil {
		t.Fatalf("Check: %v", err)
	}
}
