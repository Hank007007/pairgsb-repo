package leasetest

import (
	"context"
	"fmt"
	"sync"

	"mintmount/internal/lease"
)

// FakeBackend is an in-memory lease.Backend. Each call to Fetch or Renew pops
// the next scripted answer for that lease name; the last answer repeats.
type FakeBackend struct {
	mu      sync.Mutex
	fetches map[string][]lease.Response
	renews  map[string][]lease.Response
	errs    map[string]error
	// FetchCalls and RenewCalls record call counts per lease name.
	FetchCalls map[string]int
	RenewCalls map[string]int
}

// New returns an empty FakeBackend.
func New() *FakeBackend {
	return &FakeBackend{
		fetches:    map[string][]lease.Response{},
		renews:     map[string][]lease.Response{},
		errs:       map[string]error{},
		FetchCalls: map[string]int{},
		RenewCalls: map[string]int{},
	}
}

// ScriptFetch queues responses returned by successive Fetch calls.
func (f *FakeBackend) ScriptFetch(name string, rs ...lease.Response) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fetches[name] = append(f.fetches[name], rs...)
}

// ScriptRenew queues responses returned by successive Renew calls.
func (f *FakeBackend) ScriptRenew(name string, rs ...lease.Response) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.renews[name] = append(f.renews[name], rs...)
}

// FailNext makes the next call (Fetch or Renew) for name return err.
func (f *FakeBackend) FailNext(name string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.errs[name] = err
}

// Fetch implements lease.Backend.
func (f *FakeBackend) Fetch(_ context.Context, name string) (lease.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.FetchCalls[name]++
	if err := f.errs[name]; err != nil {
		delete(f.errs, name)
		return lease.Response{}, err
	}
	r, rest, ok := pop(f.fetches[name])
	if !ok {
		return lease.Response{}, fmt.Errorf("fake backend: no scripted fetch for %q", name)
	}
	f.fetches[name] = rest
	return r, nil
}

// Renew implements lease.Backend.
func (f *FakeBackend) Renew(_ context.Context, name string) (lease.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.RenewCalls[name]++
	if err := f.errs[name]; err != nil {
		delete(f.errs, name)
		return lease.Response{}, err
	}
	r, rest, ok := pop(f.renews[name])
	if !ok {
		return lease.Response{}, fmt.Errorf("fake backend: no scripted renew for %q", name)
	}
	f.renews[name] = rest
	return r, nil
}

func pop(q []lease.Response) (lease.Response, []lease.Response, bool) {
	if len(q) == 0 {
		return lease.Response{}, nil, false
	}
	return q[0], q[1:], true
}
