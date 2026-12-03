package filter

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func mustDecodeFilter(t *testing.T, src string) *Value {
	t.Helper()
	v, err := DecodeFilter([]byte(src))
	if err != nil {
		t.Fatalf("DecodeFilter(%q) unexpected error: %v", src, err)
	}
	return v
}

func decodeFilterExpectError(t *testing.T, src string) error {
	t.Helper()
	_, err := DecodeFilter([]byte(src))
	if err == nil {
		t.Fatalf("DecodeFilter(%q) succeeded, want error", src)
	}
	return err
}

func TestDecodeRejectsTrailingContent(t *testing.T) {
	if _, err := DecodeFilter([]byte(`{"a":1}   `)); err != nil {
		t.Fatalf("trailing whitespace must be accepted: %v", err)
	}
	for _, src := range []string{
		`{"a":1}{"$where":"sleep(1)"}`,
		`{"a":1} {"b":2}`,
		`{"a":1} trailing`,
		`{"a":1} // comment`,
		`[1,2] {"x":1}`,
	} {
		err := decodeFilterExpectError(t, src)
		var se *SyntaxError
		if !asSyntaxError(err, &se) {
			t.Errorf("DecodeFilter(%q) error %T is not *SyntaxError: %v", src, err, err)
		}
	}
}

func asSyntaxError(err error, target **SyntaxError) bool {
	for err != nil {
		if se, ok := err.(*SyntaxError); ok {
			*target = se
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func TestDecodeDepthBoundary(t *testing.T) {
	accepted := strings.Repeat(`{"a":`, MaxNestingDepth) + "1" + strings.Repeat(`}`, MaxNestingDepth)
	mustDecodeFilter(t, accepted)

	tooDeep := strings.Repeat(`{"a":`, MaxNestingDepth+1) + "1" + strings.Repeat(`}`, MaxNestingDepth+1)
	decodeFilterExpectError(t, tooDeep)

	acceptedArrays := strings.Repeat(`[`, MaxNestingDepth) + "1" + strings.Repeat(`]`, MaxNestingDepth)
	mustDecodeFilter(t, acceptedArrays)

	tooDeepArrays := strings.Repeat(`[`, MaxNestingDepth+1) + "1" + strings.Repeat(`]`, MaxNestingDepth+1)
	decodeFilterExpectError(t, tooDeepArrays)
}

func TestDecodeObjectKeyCountBoundary(t *testing.T) {
	build := func(n int) string {
		var b strings.Builder
		b.WriteByte('{')
		for i := 0; i < n; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(`"k`)
			b.WriteString(strconv.Itoa(i))
			b.WriteString(`":`)
			b.WriteString(strconv.Itoa(i))
		}
		b.WriteByte('}')
		return b.String()
	}
	mustDecodeFilter(t, build(MaxTotalObjectKeys))
	decodeFilterExpectError(t, build(MaxTotalObjectKeys+1))

	// Keys are summed across every object, including nested ones: the outer
	// object contributes one key, so the inner object may hold 511 more.
	nestedAccepted := `{"outer":{` + strings.Repeat(`"k":1,`, MaxTotalObjectKeys-2) + `"last":1}}`
	mustDecodeFilter(t, nestedAccepted)

	nestedTooMany := `{"outer":{` + strings.Repeat(`"k":1,`, MaxTotalObjectKeys-1) + `"last":1}}`
	decodeFilterExpectError(t, nestedTooMany)
}

func TestDecodeKeyNameRules(t *testing.T) {
	decodeFilterExpectError(t, `{"$schema":1,"name":"x"}`)
	decodeFilterExpectError(t, `$`)
	decodeFilterExpectError(t, `{"a\u0000b":1}`)

	// The three code-execution operators are defined names: they parse and
	// are rejected later by Check with an operator error.
	for _, op := range []string{"$where", "$function", "$accumulator"} {
		mustDecodeFilter(t, `{`+`"`+op+`":"x"}`)
	}

	// A NUL must never survive in a key, even when delivered as \u0000.
	_, err := DecodeFilter([]byte("{\"a\":1,\"x\\u0000y\":2}"))
	if err == nil || !strings.Contains(err.Error(), "NUL") {
		t.Fatalf("NUL key error = %v, want NUL rejection", err)
	}

	// Other control characters in keys are parseable but must be escaped by
	// the canonical renderer (covered by TestCanonicalEscapesKeyControls).
	mustDecodeFilter(t, `{"a\nb":1}`)
}

func TestCheckRejectsForbiddenOperatorsAtAnyDepth(t *testing.T) {
	cases := []struct {
		src      string
		op       string
		pathWant string
	}{
		{`{"$where":"sleep(1)"}`, "$where", "$.$where"},
		{`{"a":1,"$where":"sleep(1)"}`, "$where", "$.$where"},
		{`{"$or":[{"age":{"$gt":3}},{"$where":"sleep(1000)"}]}`, "$where", "$.$or[1].$where"},
		{`{"$or":[{"$where":"x"}]}`, "$where", "$.$or[0].$where"},
		{`{"$and":[{"x":{"$function":"f"}}]}`, "$function", "$.$and[0].x.$function"},
		{`{"$nor":[{"$accumulator":"x"}]}`, "$accumulator", "$.$nor[0].$accumulator"},
	}
	for _, strict := range []bool{false, true} {
		for _, tc := range cases {
			v := mustDecodeFilter(t, tc.src)
			err := Check(v, Policy{Strict: strict})
			if err == nil {
				t.Errorf("strict=%v Check(%s) succeeded, want %s rejection", strict, tc.src, tc.op)
				continue
			}
			opErr, ok := err.(*OperatorError)
			if !ok {
				t.Errorf("strict=%v Check(%s) error %T = %v, want *OperatorError", strict, tc.src, err, err)
				continue
			}
			if opErr.Operator != tc.op || opErr.Path != tc.pathWant {
				t.Errorf("strict=%v Check(%s) = op %q path %q, want op %q path %q",
					strict, tc.src, opErr.Operator, opErr.Path, tc.op, tc.pathWant)
			}
		}
	}
}

func TestCheckAcceptsAllowlistedTreeAtDepth(t *testing.T) {
	v := mustDecodeFilter(t, `{"$or":[{"name":{"$regex":"^a"}},{"age":{"$gt":3},"tags":{"$in":["x","y"]}}]}`)
	if err := Check(v, Policy{}); err != nil {
		t.Fatalf("Check ordinary operators: %v", err)
	}
}

func TestCanonicalPreservesAllMembers(t *testing.T) {
	v := mustDecodeFilter(t, `{"$or":[{"$where":"sleep(1)"}]}`)
	got := Format(Canonical(v))
	if !strings.Contains(got, `"$where"`) || !strings.Contains(got, "sleep(1)") {
		t.Fatalf("canonical dropped a safety-relevant member: %s", got)
	}
}

func TestCanonicalFoldsNestedEqEverywhere(t *testing.T) {
	pairs := [][2]string{
		{`{"status":"active"}`, `{"status":{"$eq":"active"}}`},
		{`{"$or":[{"status":"active"}]}`, `{"$or":[{"status":{"$eq":"active"}}]}`},
		{`{"$and":[{"a":1},{"b":[1,{"c":2}]}]}`,
			`{"$and":[{"a":{"$eq":1}},{"b":[1,{"c":{"$eq":2}}]}]}`},
		{`{"$nor":[{"x":"y"}]}`, `{"$nor":[{"x":{"$eq":"y"}}]}`},
	}
	for _, p := range pairs {
		a := Format(Canonical(mustDecodeFilter(t, p[0])))
		b := Format(Canonical(mustDecodeFilter(t, p[1])))
		if a != b {
			t.Errorf("canonical forms differ for equivalent pair:\n short=%s\n long =%s", a, b)
		}
	}
}

func TestCanonicalPreservesNumberLiterals(t *testing.T) {
	for _, src := range []string{`{"n":1}`, `{"n":1.0}`, `{"n":1e0}`, `{"n":-0.50}`} {
		want := strings.TrimPrefix(strings.TrimSuffix(src, "}"), `{"n":`)
		got := Format(Canonical(mustDecodeFilter(t, src)))
		if !strings.Contains(got, want) {
			t.Errorf("number literal not preserved: src=%s canonical=%s", src, got)
		}
	}
}

func TestCanonicalEscapesControlCharsInKeysAndValues(t *testing.T) {
	src := `{"s":"line\nnext","nul":"a\u0000b","q":"a\"b","bs":"a\\b","k\ny":1}`
	got := Format(Canonical(mustDecodeFilter(t, src)))
	for _, want := range []string{`\u000a`, `\u0000`, `\"`, `\\`} {
		if !strings.Contains(got, want) {
			t.Errorf("canonical %s missing escape %q: %s", src, want, got)
		}
	}
	for _, r := range got {
		if r < 0x20 {
			t.Fatalf("canonical output contains raw control char U+%04x: %s", r, got)
		}
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("canonical is not valid JSON: %v (%s)", err, got)
	}
	if decoded["s"] != "line\nnext" || decoded["nul"] != "a\x00b" ||
		decoded["q"] != `a"b` || decoded["bs"] != `a\b` || decoded["k\ny"] != float64(1) {
		t.Fatalf("lossy round trip: %#v", decoded)
	}
}
