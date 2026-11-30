package registry

import "testing"

func TestQuotaAllowsUpToLimit(t *testing.T) {
	q := NewQuota(2)
	if !q.Allow("payments", "orders_total") {
		t.Fatal("first series should be allowed")
	}
	if !q.Allow("payments", "orders_total") {
		t.Fatal("second series should be allowed")
	}
	if q.Allow("payments", "orders_total") {
		t.Fatal("third series should exceed the limit")
	}
}
