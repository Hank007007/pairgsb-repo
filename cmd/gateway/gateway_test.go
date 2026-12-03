package main

import (
	"bytes"
	"strings"
	"testing"

	"dollarveil/internal/audit"
	"dollarveil/internal/cache"
	"dollarveil/internal/filter"
)

type countingDriver struct {
	calls int
}

func (d *countingDriver) Compile(_ *filter.Value) (string, error) {
	d.calls++
	return "COMPILED", nil
}

func newTestGateway() (*Gateway, *bytes.Buffer, *countingDriver) {
	var sink bytes.Buffer
	driver := &countingDriver{}
	gw := &Gateway{
		Policy: filter.Policy{},
		Driver: driver,
		Cache:  cache.NewStore(),
		Audit:  audit.NewWriter(&sink),
	}
	return gw, &sink, driver
}

func auditLineCount(t *testing.T, sink *bytes.Buffer) int {
	t.Helper()
	lines := strings.Count(sink.String(), "\n")
	if strings.Contains(sink.String(), "\r") {
		t.Errorf("audit sink contains raw CR: %q", sink.String())
	}
	return lines
}

func TestHandleTenantIsolationAndEqCacheSharing(t *testing.T) {
	gw, sink, driver := newTestGateway()

	out, err := gw.Handle("acme", "users", []byte(`{"$or":[{"status":"active"}]}`))
	if err != nil || out != "COMPILED" {
		t.Fatalf("first Handle = %q, %v", out, err)
	}
	if driver.calls != 1 {
		t.Fatalf("driver calls = %d, want 1", driver.calls)
	}
	if got := auditLineCount(t, sink); got != 1 {
		t.Fatalf("audit lines = %d, want 1", got)
	}

	// The nested explicit-$eq form canonicalizes to the same key inside the
	// $or array, so it is a cache hit within the same tenant/collection.
	out, err = gw.Handle("acme", "users", []byte(`{"$or":[{"status":{"$eq":"active"}}]}`))
	if err != nil || out != "COMPILED" {
		t.Fatalf("equivalent Handle = %q, %v", out, err)
	}
	if driver.calls != 1 {
		t.Fatalf("equivalent $eq form recompiled: driver calls = %d, want 1", driver.calls)
	}
	if got := auditLineCount(t, sink); got != 2 {
		t.Fatalf("audit lines after hit = %d, want 2 (hit still audits)", got)
	}

	// Another tenant with the identical collection/filter must not share the
	// entry: the driver compiles again and the audit gets its own line.
	out, err = gw.Handle("beta", "users", []byte(`{"$or":[{"status":"active"}]}`))
	if err != nil || out != "COMPILED" {
		t.Fatalf("tenant beta Handle = %q, %v", out, err)
	}
	if driver.calls != 2 {
		t.Fatalf("cross-tenant query reused the cache: driver calls = %d, want 2", driver.calls)
	}
	if got := auditLineCount(t, sink); got != 3 {
		t.Fatalf("audit lines = %d, want 3", got)
	}

	// A genuinely different filter is a miss for the first tenant.
	if _, err := gw.Handle("acme", "users", []byte(`{"status":"blocked"}`)); err != nil {
		t.Fatalf("different filter Handle: %v", err)
	}
	if driver.calls != 3 {
		t.Fatalf("driver calls = %d, want 3", driver.calls)
	}
}

func TestHandleRejectedQueryWritesNoAuditAndDoesNotCompile(t *testing.T) {
	gw, sink, driver := newTestGateway()

	if _, err := gw.Handle("acme", "users", []byte(`{"a":1}`)); err != nil {
		t.Fatalf("baseline Handle: %v", err)
	}
	beforeLines := auditLineCount(t, sink)
	beforeCalls := driver.calls

	rejected := []string{
		`{"$or":[{"age":{"$gt":3}},{"$where":"sleep(1000)"}]}`,
		`{"a":1,"$where":"sleep(1)"}`,
		`{"$schema":1,"name":"x"}`,
		`{"a":1}{"$where":"sleep(1)"}`,
		`{"a\u0000b":1}`,
	}
	for _, src := range rejected {
		_, err := gw.Handle("acme", "users", []byte(src))
		if err == nil {
			t.Errorf("Handle(%s) succeeded, want rejection", src)
		}
	}

	if driver.calls != beforeCalls {
		t.Errorf("rejected filters reached the driver: calls %d -> %d", beforeCalls, driver.calls)
	}
	if got := auditLineCount(t, sink); got != beforeLines {
		t.Errorf("rejected queries wrote audit lines: %d -> %d", beforeLines, got)
	}
}

func TestHandleStrictStillRejectsWhere(t *testing.T) {
	gw, _, driver := newTestGateway()
	gw.Policy = filter.Policy{Strict: true}
	_, err := gw.Handle("acme", "users", []byte(`{"a":1,"$where":"sleep(1)"}`))
	if err == nil || !strings.Contains(err.Error(), `$where`) {
		t.Fatalf("strict Handle error = %v, want $where rejection", err)
	}
	if driver.calls != 0 {
		t.Fatalf("forbidden operator reached driver: calls = %d", driver.calls)
	}
}

func TestHandleAuditLineIsOnePhysicalLineForControlValues(t *testing.T) {
	gw, sink, _ := newTestGateway()
	if _, err := gw.Handle("acme", "users", []byte(`{"s":"line\nnext"}`)); err != nil {
		t.Fatalf("Handle newline value: %v", err)
	}
	line := sink.String()
	if strings.Count(line, "\n") != 1 {
		t.Fatalf("audit output has %d newlines: %q", strings.Count(line, "\n"), line)
	}
	if !strings.Contains(line, `\u000a`) || strings.Contains(line, "line\nnext") {
		t.Fatalf("newline not JSON-escaped on audit line: %q", line)
	}
}

func TestHandleValidatesScopeNames(t *testing.T) {
	gw, _, _ := newTestGateway()
	if _, err := gw.Handle("bad tenant", "users", []byte(`{"a":1}`)); err == nil {
		t.Error("invalid tenant id accepted")
	}
	if _, err := gw.Handle("acme", "bad/collection", []byte(`{"a":1}`)); err == nil {
		t.Error("invalid collection name accepted")
	}
	if _, err := gw.Handle("", "users", []byte(`{"a":1}`)); err == nil {
		t.Error("empty tenant id accepted")
	}
}
