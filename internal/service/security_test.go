package service

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"breakseal/internal/approval"
	"breakseal/internal/audit"
)

// bufferSink collects audit events in memory for inspection.
type bufferSink struct {
	mu     sync.Mutex
	events []audit.Event
}

func (b *bufferSink) WriteEvent(ev audit.Event) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, ev)
	return nil
}

func (b *bufferSink) snapshot() []audit.Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]audit.Event, len(b.events))
	copy(out, b.events)
	return out
}

func newAuditedHarness(t *testing.T, approvers ...string) (*harness, *bufferSink) {
	t.Helper()
	h := newHarness(t, approvers...)
	sink := &bufferSink{}
	h.srv.cfg.Audit = sink
	return h, sink
}

// tamperedToken decodes a valid token, rewrites the credential binding, and
// re-encodes it without re-signing, reproducing the retargeting attack.
func tamperedToken(t *testing.T, token, credentialID string, version int) string {
	t.Helper()
	a, err := approval.Decode(token)
	if err != nil {
		t.Fatal(err)
	}
	a.CredentialID = credentialID
	a.Version = version
	raw, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func TestRetargetedTokenRejected(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	root := h.seal("db-root", "root-secret")
	backup := h.seal("db-backup", "backup-secret")

	token := h.token("alice", "req-1", "db-root", root)
	body, _ := json.Marshal(map[string]any{
		"token":         tamperedToken(t, token, "db-backup", backup),
		"credential_id": "db-backup",
		"version":       backup,
	})
	rec := h.do(withCert(nil, "alice"), http.MethodPost, "/v1/approvals", body)
	if rec.Code < http.StatusBadRequest || rec.Code >= http.StatusInternalServerError {
		t.Fatalf("retargeted token status = %d; want 4xx", rec.Code)
	}
	if got := h.srv.cfg.Approvals.List("db-backup", backup); len(got) != 0 {
		t.Fatalf("retargeted approval was recorded: %+v", got)
	}
}

func TestBodyBindingMismatchRejected(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	root := h.seal("db-root", "root-secret")

	body, _ := json.Marshal(map[string]any{
		"token":         h.token("alice", "req-1", "db-root", root),
		"credential_id": "db-backup",
		"version":       root,
	})
	rec := h.do(withCert(nil, "alice"), http.MethodPost, "/v1/approvals", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusBadRequest)
	}
	if got := h.srv.cfg.Approvals.List("db-root", root); len(got) != 0 {
		t.Fatalf("mismatched approval was recorded: %+v", got)
	}
}

func TestExpiredApprovalRejected(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")

	issued := h.now.Add(-2 * approval.ValidationWindow)
	a := approval.Sign(approval.Approval{
		Approver:     "alice",
		RequestID:    "old-req",
		CredentialID: "db-root",
		Version:      version,
		IssuedAt:     issued,
	}, h.keys["alice"])
	token, err := approval.Encode(a)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{
		"token":         token,
		"credential_id": "db-root",
		"version":       version,
	})
	rec := h.do(withCert(nil, "alice"), http.MethodPost, "/v1/approvals", body)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusForbidden)
	}
	if got := h.srv.cfg.Approvals.List("db-root", version); len(got) != 0 {
		t.Fatalf("expired approval was recorded: %+v", got)
	}
}

func TestSameApproverWithDifferentRequestsCountsOnce(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")

	if rec := h.approve("alice", "req-1", "db-root", version); rec.Code != http.StatusCreated {
		t.Fatalf("first approval status = %d", rec.Code)
	}
	if rec := h.approve("alice", "req-2", "db-root", version); rec.Code != http.StatusCreated {
		t.Fatalf("second approval status = %d", rec.Code)
	}

	rec := h.unseal("db-root", version, "", "operator")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("unseal status = %d; want %d", rec.Code, http.StatusForbidden)
	}
}

func TestSubmitterIdentityMustMatchSigner(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")

	body, _ := json.Marshal(map[string]any{
		"token":         h.token("alice", "req-1", "db-root", version),
		"credential_id": "db-root",
		"version":       version,
	})
	rec := h.do(withCert(nil, "bob"), http.MethodPost, "/v1/approvals", body)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusForbidden)
	}
	if got := h.srv.cfg.Approvals.List("db-root", version); len(got) != 0 {
		t.Fatalf("foreign-submitted approval was recorded: %+v", got)
	}
}

func TestRemovedApproverNoLongerCounts(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")
	h.approve("alice", "req-1", "db-root", version)
	h.approve("bob", "req-2", "db-root", version)

	h.roster.Remove("bob")

	rec := h.unseal("db-root", version, "", "operator")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("unseal after roster change status = %d; want %d", rec.Code, http.StatusForbidden)
	}
	if strings.Contains(rec.Body.String(), "s3cret") {
		t.Fatal("denied response leaked the credential")
	}
}

func TestUnsealIsOneShotWithoutConsumeFlag(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")
	h.approve("alice", "req-1", "db-root", version)
	h.approve("bob", "req-2", "db-root", version)

	first := h.unseal("db-root", version, "", "operator")
	if first.Code != http.StatusOK || !strings.Contains(first.Body.String(), "s3cret") {
		t.Fatalf("first unseal = %d %s", first.Code, first.Body.String())
	}
	second := h.unseal("db-root", version, "", "operator")
	if second.Code != http.StatusConflict {
		t.Fatalf("second unseal status = %d; want %d", second.Code, http.StatusConflict)
	}
	if strings.Contains(second.Body.String(), "s3cret") {
		t.Fatal("second unseal leaked the credential")
	}
}

func TestConcurrentUnsealHasSingleWinner(t *testing.T) {
	h, _ := newAuditedHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")
	h.approve("alice", "req-1", "db-root", version)
	h.approve("bob", "req-2", "db-root", version)

	const n = 16
	var wg sync.WaitGroup
	codes := make(chan int, n)
	secrets := make(chan bool, n)
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			rec := h.unseal("db-root", version, "?consume=1", "operator")
			codes <- rec.Code
			secrets <- strings.Contains(rec.Body.String(), "s3cret")
		}()
	}
	wg.Wait()
	close(codes)
	close(secrets)

	ok, conflicts, leaked := 0, 0, 0
	for code := range codes {
		switch code {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("unexpected status %d", code)
		}
	}
	for hasSecret := range secrets {
		if hasSecret {
			leaked++
		}
	}
	if ok != 1 || conflicts != n-1 || leaked != 1 {
		t.Fatalf("ok = %d, conflicts = %d, leaked = %d; want 1, %d, 1", ok, conflicts, leaked, n-1)
	}
}

func TestAuditNeverContainsSecretAndLogsDenials(t *testing.T) {
	h, sink := newAuditedHarness(t, "alice", "bob")
	version := h.seal("db-root", "s3cret")

	denied := h.unseal("db-root", version, "", "operator")
	if denied.Code != http.StatusForbidden {
		t.Fatalf("denied unseal status = %d; want %d", denied.Code, http.StatusForbidden)
	}

	h.approve("alice", "req-1", "db-root", version)
	h.approve("bob", "req-2", "db-root", version)
	allowed := h.unseal("db-root", version, "", "operator")
	if allowed.Code != http.StatusOK {
		t.Fatalf("allowed unseal status = %d", allowed.Code)
	}

	var sawDenied, sawOK bool
	for _, ev := range sink.snapshot() {
		if ev.Action != "escrow.unseal" {
			continue
		}
		if ev.Result == "denied" {
			sawDenied = true
			if ev.Reason == "" || ev.Target != "db-root" || ev.Version != version || ev.Actor != "operator" {
				t.Fatalf("denied event missing metadata: %+v", ev)
			}
		}
		if ev.Result == "ok" {
			sawOK = true
		}
		raw, err := json.Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(raw, []byte("s3cret")) {
			t.Fatalf("audit event leaked credential: %s", raw)
		}
	}
	if !sawDenied || !sawOK {
		t.Fatalf("audit events = %+v; want both denied and ok unseal records", sink.snapshot())
	}
}
