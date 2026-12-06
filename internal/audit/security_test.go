package audit

import (
	"bytes"
	"strings"
	"testing"
)

func TestRecordUnsealNeverStoresCredential(t *testing.T) {
	var buf bytes.Buffer
	sink := NewFileSink(&buf)
	if err := RecordUnseal(sink, "operator", "db-root", 1, "sup3r-secret"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "sup3r-secret") {
		t.Fatalf("audit log contains plaintext credential: %s", buf.String())
	}
}

func TestRedactRecursesIntoNestedValues(t *testing.T) {
	out := Redact(map[string]any{
		"nested": map[string]any{
			"password":   "hunter2",
			"credential": "s3cret",
		},
		"list": []any{
			map[string]any{"token": "abc"},
			"visible",
		},
	})
	raw := toJSON(t, out)
	for _, secret := range []string{"hunter2", "s3cret", "abc"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("secret %q survived redaction: %s", secret, raw)
		}
	}
	if !strings.Contains(raw, "visible") {
		t.Fatalf("non-secret nested value was altered: %s", raw)
	}
}
