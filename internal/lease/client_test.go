package lease

import (
	"context"
	"testing"
	"time"
)

type staticBackend struct {
	resp Response
}

func (b *staticBackend) Fetch(context.Context, string) (Response, error) {
	return b.resp, nil
}

func (b *staticBackend) Renew(context.Context, string) (Response, error) {
	return b.resp, nil
}

func TestFetchSetsDeadlines(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	resp := Response{
		Values:        map[string]string{"password": "abc"},
		LeaseDuration: 15 * time.Minute,
		Renewable:     true,
	}
	c := &Client{Backend: &staticBackend{resp: resp}}
	l, err := c.Fetch(context.Background(), "db", now)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if !l.ExpiresAt.Equal(now.Add(15 * time.Minute)) {
		t.Fatalf("ExpiresAt = %v", l.ExpiresAt)
	}
	if !l.NextRenewalAt.Equal(now.Add(7*time.Minute + 30*time.Second)) {
		t.Fatalf("NextRenewalAt = %v, want half of the lease", l.NextRenewalAt)
	}
	if !l.Renewable {
		t.Fatalf("Renewable = false")
	}
}

func TestDecodeResponse(t *testing.T) {
	body := []byte(`{"data":{"password":"abc","user":"app"},"lease_duration":900,"renewable":true}`)
	r, err := DecodeResponse(body)
	if err != nil {
		t.Fatalf("DecodeResponse: %v", err)
	}
	if r.Values["password"] != "abc" || r.Values["user"] != "app" {
		t.Fatalf("values = %v", r.Values)
	}
	if r.LeaseDuration != 15*time.Minute {
		t.Fatalf("duration = %v", r.LeaseDuration)
	}
	if !r.Renewable {
		t.Fatalf("Renewable = false")
	}
}
