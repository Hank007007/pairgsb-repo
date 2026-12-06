package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"breakseal/internal/approval"
	"breakseal/internal/audit"
)

func (h *harness) tokenAt(approver, requestID, id string, version int, issued time.Time) string {
	h.t.Helper()
	a := approval.Sign(approval.Approval{
		Approver:     approver,
		RequestID:    requestID,
		CredentialID: id,
		Version:      version,
		IssuedAt:     issued,
	}, h.keys[approver])
	tok, err := approval.Encode(a)
	if err != nil {
		h.t.Fatal(err)
	}
	return tok
}

func (h *harness) submitToken(token, id string, version int, client string) *httptest.ResponseRecorder {
	h.t.Helper()
	body, _ := json.Marshal(map[string]any{
		"token":         token,
		"credential_id": id,
		"version":       version,
	})
	return h.do(withCert(nil, client), http.MethodPost, "/v1/approvals", body)
}

func TestSubmitRejectsTokenWithChangedBinding(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	h.seal("db-root", "root-secret")
	h.seal("db-backup", "backup-secret")

	base := h.token("alice", "r-1", "db-root", 1)

	changedCredential, err := approval.Decode(base)
	if err != nil {
		t.Fatal(err)
	}
	changedCredential.CredentialID = "db-backup"
	tok, err := approval.Encode(changedCredential)
	if err != nil {
		t.Fatal(err)
	}
	if rec := h.submitToken(tok, "db-backup", 1, "alice"); rec.Code != http.StatusForbidden {
		t.Fatalf("changed credential: status = %d body = %s; want %d", rec.Code, rec.Body.String(), http.StatusForbidden)
	}
	if got := h.srv.cfg.Approvals.List("db-backup", 1); len(got) != 0 {
		t.Fatalf("changed credential was recorded: %+v", got)
	}

	changedVersion, err := approval.Decode(base)
	if err != nil {
		t.Fatal(err)
	}
	changedVersion.Version = 2
	tok, err = approval.Encode(changedVersion)
	if err != nil {
		t.Fatal(err)
	}
	if rec := h.submitToken(tok, "db-root", 2, "alice"); rec.Code != http.StatusForbidden {
		t.Fatalf("changed version: status = %d body = %s; want %d", rec.Code, rec.Body.String(), http.StatusForbidden)
	}
}

func TestSubmitRejectsBodyBindingMismatch(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	h.seal("db-root", "root-secret")
	h.seal("db-backup", "backup-secret")

	tok := h.token("alice", "r-1", "db-root", 1)
	if rec := h.submitToken(tok, "db-backup", 1, "alice"); rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body = %s; want %d", rec.Code, rec.Body.String(), http.StatusBadRequest)
	}
	if got := h.srv.cfg.Approvals.List("db-backup", 1); len(got) != 0 {
		t.Fatalf("mismatched binding was recorded: %+v", got)
	}
}

func TestSubmitRejectsIdentityMismatch(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "root-secret")

	tok := h.token("alice", "r-1", "db-root", version)
	if rec := h.submitToken(tok, "db-root", version, "bob"); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body = %s; want %d", rec.Code, rec.Body.String(), http.StatusForbidden)
	}
	if got := h.srv.cfg.Approvals.List("db-root", version); len(got) != 0 {
		t.Fatalf("identity mismatch was recorded: %+v", got)
	}
}

func TestSubmitRejectsExpiredApproval(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "root-secret")

	tok := h.tokenAt("alice", "r-1", "db-root", version, h.now.Add(-31*time.Minute))
	if rec := h.submitToken(tok, "db-root", version, "alice"); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body = %s; want %d", rec.Code, rec.Body.String(), http.StatusForbidden)
	}
	if got := h.srv.cfg.Approvals.List("db-root", version); len(got) != 0 {
		t.Fatalf("expired approval was recorded: %+v", got)
	}
}

func TestQuorumIgnoresDuplicateApproverSubmissions(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "root-secret")

	if rec := h.approve("alice", "r-1", "db-root", version); rec.Code != http.StatusCreated {
		t.Fatalf("first approval: status = %d body = %s", rec.Code, rec.Body.String())
	}
	if rec := h.approve("alice", "r-2", "db-root", version); rec.Code != http.StatusCreated {
		t.Fatalf("second approval: status = %d body = %s", rec.Code, rec.Body.String())
	}
	if rec := h.unseal("db-root", version, "", "operator"); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusForbidden)
	}
}

func TestUnsealRevalidatesCurrentRoster(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "root-secret")
	h.approve("alice", "r-1", "db-root", version)
	h.approve("bob", "r-2", "db-root", version)

	h.roster.Remove("bob")
	if rec := h.unseal("db-root", version, "", "operator"); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body = %s; want %d", rec.Code, rec.Body.String(), http.StatusForbidden)
	}
}

func TestUnsealIsOneShotWithoutConsumeParameter(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "root-secret")
	h.approve("alice", "r-1", "db-root", version)
	h.approve("bob", "r-2", "db-root", version)

	if rec := h.unseal("db-root", version, "", "operator"); rec.Code != http.StatusOK {
		t.Fatalf("first unseal: status = %d body = %s", rec.Code, rec.Body.String())
	}
	if rec := h.unseal("db-root", version, "", "operator"); rec.Code != http.StatusConflict {
		t.Fatalf("second unseal: status = %d; want %d", rec.Code, http.StatusConflict)
	}
}

func TestConcurrentUnsealOnlyOneSucceeds(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	version := h.seal("db-root", "root-secret")
	h.approve("alice", "r-1", "db-root", version)
	h.approve("bob", "r-2", "db-root", version)

	const workers = 16
	body, _ := json.Marshal(map[string]any{"id": "db-root", "version": version})
	start := make(chan struct{})
	statuses := make(chan int, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			r := httptest.NewRequest(http.MethodPost, "/v1/escrows/unseal", bytes.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			r = withCert(r, "operator")
			rec := httptest.NewRecorder()
			h.srv.Handler().ServeHTTP(rec, r)
			statuses <- rec.Code
		}()
	}
	close(start)
	wg.Wait()
	close(statuses)

	ok := 0
	for status := range statuses {
		switch status {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
		default:
			t.Fatalf("unexpected unseal status %d", status)
		}
	}
	if ok != 1 {
		t.Fatalf("successful unseals = %d; want 1", ok)
	}
}

func TestUnsealAuditsRejectionsAndNeverLogsPlaintext(t *testing.T) {
	h := newHarness(t, "alice", "bob")
	var buf bytes.Buffer
	h.srv.cfg.Audit = audit.NewFileSink(&buf)

	const secret = "sup3r-secret"
	version := h.seal("db-root", secret)
	h.approve("alice", "r-1", "db-root", version)

	if rec := h.unseal("db-root", version, "", "operator"); rec.Code != http.StatusForbidden {
		t.Fatalf("unseal without quorum: status = %d", rec.Code)
	}
	events := parseAuditEvents(t, buf.Bytes())
	if !hasUnsealEvent(events, version, "rejected", "quorum not met") {
		t.Fatalf("missing rejected unseal audit event: %+v", events)
	}
	if bytes.Contains(buf.Bytes(), []byte(secret)) {
		t.Fatalf("audit log leaked plaintext before success: %s", buf.String())
	}

	h.approve("bob", "r-2", "db-root", version)
	if rec := h.unseal("db-root", version, "", "operator"); rec.Code != http.StatusOK {
		t.Fatalf("unseal with quorum: status = %d body = %s", rec.Code, rec.Body.String())
	}
	if rec := h.unseal("db-root", version, "", "operator"); rec.Code != http.StatusConflict {
		t.Fatalf("repeat unseal: status = %d; want %d", rec.Code, http.StatusConflict)
	}

	events = parseAuditEvents(t, buf.Bytes())
	if !hasUnsealEvent(events, version, "ok", "") {
		t.Fatalf("missing successful unseal audit event: %+v", events)
	}
	if !hasUnsealEvent(events, version, "rejected", "version already used") {
		t.Fatalf("missing used-version audit event: %+v", events)
	}
	if bytes.Contains(buf.Bytes(), []byte(secret)) {
		t.Fatalf("audit log leaked plaintext: %s", buf.String())
	}
}

func parseAuditEvents(t *testing.T, raw []byte) []audit.Event {
	t.Helper()
	var events []audit.Event
	for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var ev audit.Event
		if err := json.Unmarshal(line, &ev); err != nil {
			t.Fatalf("bad audit line %q: %v", line, err)
		}
		events = append(events, ev)
	}
	return events
}

func hasUnsealEvent(events []audit.Event, version int, result, reason string) bool {
	for _, ev := range events {
		if ev.Action == "escrow.unseal" && ev.Target == "db-root" && ev.Version == version &&
			ev.Result == result && ev.Reason == reason {
			return true
		}
	}
	return false
}
