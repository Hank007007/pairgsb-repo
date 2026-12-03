package bus

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"tagloom/internal/envelope"
)

var testSecret = []byte("test-secret")

// signEnvelope fills the `"sig":""` placeholder of an envelope literal.
func signEnvelope(t *testing.T, unsigned string) []byte {
	t.Helper()
	sig := macHex(t, []byte(unsigned))
	return []byte(strings.Replace(unsigned, `"sig":""`, `"sig":"`+sig+`"`, 1))
}

func macHex(t *testing.T, unsigned []byte) string {
	t.Helper()
	body, err := stripMember(unsigned, "sig")
	if err != nil {
		t.Fatalf("stripMember: %v", err)
	}
	canon, err := envelope.Canonicalize(body)
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	mac := hmac.New(sha256.New, testSecret)
	mac.Write(canon)
	return hex.EncodeToString(mac.Sum(nil))
}

func orderCreatedEnvelope(t *testing.T, id, customer string) []byte {
	t.Helper()
	unsigned := `{"id":"` + id + `","kind":"order.created","schema":"order.created/v1","ts":1700000000000,"body":{"order_id":1001,"customer_id":"` + customer + `","amount_uunits":2499,"currency":"USD"},"sig":""}`
	return signEnvelope(t, unsigned)
}

func TestSubmitAcceptsSignedEnvelope(t *testing.T) {
	b := New(Options{MaxDepth: 8, MaxNodes: 256, MaxBodyBytes: 4096}, testSecret, nil)
	receipt, err := b.Submit(orderCreatedEnvelope(t, "evt-1", "cus-1"))
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if receipt.Duplicate {
		t.Fatalf("first submission reported duplicate")
	}
	if receipt.Kind != "order.created" {
		t.Errorf("Kind = %q", receipt.Kind)
	}
	if len(receipt.Digest) != 64 {
		t.Errorf("Digest = %q, want 64 hex chars", receipt.Digest)
	}
}

func TestSubmitRejectsTamperedBody(t *testing.T) {
	b := New(Options{MaxBodyBytes: 4096}, testSecret, nil)
	raw := orderCreatedEnvelope(t, "evt-2", "cus-1")
	for i := range raw {
		if i+5 <= len(raw) && string(raw[i:i+5]) == "cus-1" {
			raw[i+4] = '2'
			break
		}
	}
	if _, err := b.Submit(raw); err == nil {
		t.Fatal("Submit accepted a tampered envelope")
	}
}

func TestSubmitRejectsMissingSecret(t *testing.T) {
	b := New(Options{}, nil, nil)
	if _, err := b.Submit(orderCreatedEnvelope(t, "evt-3", "cus-1")); err != ErrMissingSecret {
		t.Fatalf("err = %v, want ErrMissingSecret", err)
	}
}

func TestSubmitRejectsOversizedEnvelope(t *testing.T) {
	b := New(Options{MaxBodyBytes: 40}, testSecret, nil)
	if _, err := b.Submit(orderCreatedEnvelope(t, "evt-4", "cus-1")); err == nil {
		t.Fatal("Submit accepted an envelope over max_body_bytes")
	}
}

func TestSeenReportsRepeat(t *testing.T) {
	b := New(Options{MaxBodyBytes: 1 << 20}, testSecret, nil)
	raw := orderCreatedEnvelope(t, "evt-5", "cus-1")

	first, err := b.Submit(raw)
	if err != nil {
		t.Fatalf("first Submit: %v", err)
	}
	if first.Duplicate {
		t.Fatal("first Submit reported duplicate")
	}
	second, err := b.Submit(raw)
	if err != nil {
		t.Fatalf("second Submit: %v", err)
	}
	if !second.Duplicate {
		t.Fatal("repeated Submit was not reported duplicate")
	}
	if b.Dedup().Len() != 1 {
		t.Fatalf("window length = %d, want 1", b.Dedup().Len())
	}
}

func TestDedupEvictsOldest(t *testing.T) {
	d := NewDedup(2)
	d.Seen(&EnvelopeRef{ID: "a", Digest: "digest-a"})
	d.Seen(&EnvelopeRef{ID: "b", Digest: "digest-b"})
	d.Seen(&EnvelopeRef{ID: "c", Digest: "digest-c"})
	if got := d.Len(); got != 2 {
		t.Fatalf("Len = %d, want 2", got)
	}

	// The newest key is held; the oldest key was evicted.
	if !d.Seen(&EnvelopeRef{ID: "c", Digest: "digest-c"}) {
		t.Fatal("newest key was evicted")
	}
	if d.Seen(&EnvelopeRef{ID: "a", Digest: "digest-a"}) {
		t.Fatal("oldest key was still held")
	}
}

func TestParseConfig(t *testing.T) {
	cfg, err := ParseConfig([]byte(`intake:
  max_depth: 6
  max_nodes: 512
  max_body_bytes: 2048
  dedup_window: 32
  hmac_secret_env: TAGLOOM_SECRET
`))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	want := Options{MaxDepth: 6, MaxNodes: 512, MaxBodyBytes: 2048, DedupWindow: 32}
	if cfg.Intake.Options() != want {
		t.Fatalf("options = %+v, want %+v", cfg.Intake.Options(), want)
	}
	if cfg.Intake.HMACSecretEnv != "TAGLOOM_SECRET" {
		t.Errorf("HMACSecretEnv = %q", cfg.Intake.HMACSecretEnv)
	}
}

func TestParseConfigTreatsZeroAsUnset(t *testing.T) {
	cfg, err := ParseConfig([]byte("intake:\n  max_depth: 0\n  max_nodes: -3\n"))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if cfg.Intake.MaxDepth != 0 || cfg.Intake.MaxNodes != 0 {
		t.Fatalf("zero/negative limits not normalized: %+v", cfg.Intake)
	}
}
