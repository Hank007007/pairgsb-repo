package audit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func decodeLines(t *testing.T, raw []byte) []Event {
	t.Helper()
	var out []Event
	for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var ev Event
		if err := json.Unmarshal(line, &ev); err != nil {
			t.Fatalf("bad audit line %q: %v", line, err)
		}
		out = append(out, ev)
	}
	return out
}

func TestRecordSealWritesOneLine(t *testing.T) {
	var buf bytes.Buffer
	sink := NewFileSink(&buf)
	if err := RecordSeal(sink, "operator", "db-root", 1); err != nil {
		t.Fatal(err)
	}
	events := decodeLines(t, buf.Bytes())
	if len(events) != 1 {
		t.Fatalf("got %d events; want 1", len(events))
	}
	ev := events[0]
	if ev.Action != "escrow.seal" || ev.Actor != "operator" || ev.Target != "db-root" || ev.Version != 1 {
		t.Fatalf("unexpected event: %+v", ev)
	}
}

func TestRecordApprovalCarriesRequestID(t *testing.T) {
	var buf bytes.Buffer
	sink := NewFileSink(&buf)
	if err := RecordApproval(sink, "alice", "db-root", 2, "req-9"); err != nil {
		t.Fatal(err)
	}
	events := decodeLines(t, buf.Bytes())
	if len(events) != 1 {
		t.Fatalf("got %d events; want 1", len(events))
	}
	if got, _ := events[0].Details["request_id"].(string); got != "req-9" {
		t.Fatalf("request_id = %q; want %q", got, "req-9")
	}
}

func TestRecordUnsealWritesOneLine(t *testing.T) {
	var buf bytes.Buffer
	sink := NewFileSink(&buf)
	if err := RecordUnseal(sink, "operator", "db-root", 1, "value"); err != nil {
		t.Fatal(err)
	}
	events := decodeLines(t, buf.Bytes())
	if len(events) != 1 {
		t.Fatalf("got %d events; want 1", len(events))
	}
	ev := events[0]
	if ev.Action != "escrow.unseal" || ev.Result != "ok" {
		t.Fatalf("unexpected event: %+v", ev)
	}
}

func TestRedactTopLevelSecrets(t *testing.T) {
	out := Redact(map[string]any{
		"password": "hunter2",
		"token":    "abc",
		"user":     "root",
	})
	if strings.Contains(toJSON(t, out), "hunter2") || strings.Contains(toJSON(t, out), "abc") {
		t.Fatalf("secret survived redaction: %v", out)
	}
	if out["user"] != "root" {
		t.Fatalf("non-secret key was altered: %v", out)
	}
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
