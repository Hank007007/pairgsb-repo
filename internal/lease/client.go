// Package lease talks to the upstream lease endpoint.
package lease

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Response is one answer from the upstream: a flat set of values plus the
// upstream's statement about how long they last and whether they can be
// renewed.
type Response struct {
	Values        map[string]string `json:"values"`
	LeaseDuration time.Duration     `json:"-"`
	Renewable     bool              `json:"renewable"`
}

type wireResponse struct {
	Values        map[string]string `json:"data"`
	LeaseDuration int               `json:"lease_duration"`
	Renewable     bool              `json:"renewable"`
}

// DecodeResponse parses an upstream payload. Durations arrive in seconds.
func DecodeResponse(body []byte) (Response, error) {
	var w wireResponse
	if err := json.Unmarshal(body, &w); err != nil {
		return Response{}, fmt.Errorf("decode lease response: %w", err)
	}
	if len(w.Values) == 0 {
		return Response{}, fmt.Errorf("decode lease response: no values")
	}
	if w.LeaseDuration <= 0 {
		return Response{}, fmt.Errorf("decode lease response: lease_duration %d", w.LeaseDuration)
	}
	values := make(map[string]string, len(w.Values))
	for k, v := range w.Values {
		values[k] = v
	}
	return Response{
		Values:        values,
		LeaseDuration: time.Duration(w.LeaseDuration) * time.Second,
		Renewable:     w.Renewable,
	}, nil
}

// Lease is the last good answer together with the deadline the agent should
// honour for it.
type Lease struct {
	Values        map[string]string
	Duration      time.Duration
	Renewable     bool
	NextRenewalAt time.Time
	ExpiresAt     time.Time
}

// Backend fetches and renews leases. Implementations are supplied by the
// caller; production talks to the upstream HTTP endpoint, tests use a fake.
type Backend interface {
	Fetch(ctx context.Context, name string) (Response, error)
	Renew(ctx context.Context, name string) (Response, error)
}

// Client turns backend responses into Leases with deadlines.
type Client struct {
	Backend Backend
	// LeadFraction sets how much of a lease elapses before the first renewal
	// attempt. A zero value defaults to one half.
	LeadFraction float64
}

// Fetch obtains a fresh lease.
func (c *Client) Fetch(ctx context.Context, name string, now time.Time) (Lease, error) {
	r, err := c.Backend.Fetch(ctx, name)
	if err != nil {
		return Lease{}, err
	}
	return c.lease(name, r, now), nil
}

// Renew asks the upstream for an extension of an existing lease.
func (c *Client) Renew(ctx context.Context, name string, now time.Time) (Lease, error) {
	r, err := c.Backend.Renew(ctx, name)
	if err != nil {
		return Lease{}, err
	}
	return c.lease(name, r, now), nil
}

func (c *Client) lease(name string, r Response, now time.Time) Lease {
	l := Lease{
		Values:    r.Values,
		Duration:  r.LeaseDuration,
		Renewable: r.Renewable,
		ExpiresAt: now.Add(r.LeaseDuration),
	}
	if r.Renewable {
		// Each response carries its own cadence, anchored to when it arrived.
		l.NextRenewalAt = now.Add(c.nextRenew(r))
	}
	return l
}

// nextRenew picks the instant of the next renewal for a response. The first
// answer for a lease sets the cadence.
func (c *Client) nextRenew(r Response) time.Duration {
	frac := c.LeadFraction
	if frac <= 0 || frac >= 1 {
		frac = 0.5
	}
	return time.Duration(float64(r.LeaseDuration) * frac)
}
