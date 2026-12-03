// Package agent wires the lease client, the renderer, and the state directory
// into the sidecar's main loop.
package agent

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"mintmount/internal/clock"
	"mintmount/internal/lease"
	"mintmount/internal/render"
)

// Config is one lease bound to one output file.
type Config struct {
	// Name identifies the lease with the upstream backend.
	Name string
	// Target describes the file to produce.
	Target render.Target
}

// Agent owns the renewal loop and the files it produced.
type Agent struct {
	Client   *lease.Client
	Clock    clock.Clock
	Root     string
	Targets  []Config
	Logger   *log.Logger
	Interval time.Duration

	installer *render.Installer

	mu       sync.Mutex
	leases   map[string]lease.Lease
	rendered map[string]string // lease name -> installed path
}

func (a *Agent) logger() *log.Logger {
	if a.Logger != nil {
		return a.Logger
	}
	return log.New(os.Stderr, "mintmount: ", log.LstdFlags)
}

func (a *Agent) init() {
	if a.installer == nil {
		a.installer = &render.Installer{Root: a.Root}
	}
	if a.leases == nil {
		a.leases = map[string]lease.Lease{}
	}
	if a.rendered == nil {
		a.rendered = map[string]string{}
	}
	if a.Interval <= 0 {
		a.Interval = time.Second
	}
}

// Start performs the first fetch and render for every target and records what
// it installed.
func (a *Agent) Start(ctx context.Context) error {
	a.init()
	for _, c := range a.Targets {
		if err := a.reconcile(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

// Run starts the agent and then renews until ctx is cancelled. The renewal
// cadence is sized from the leases obtained at startup.
func (a *Agent) Run(ctx context.Context) error {
	start := a.Clock.Now()
	if err := a.Start(ctx); err != nil {
		return err
	}
	ticker := a.Clock.NewTicker(a.renewInterval(start))
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C():
			a.sweep(ctx)
		}
	}
}

// renewInterval sizes the renewal ticker from the first lease obtained at
// startup.
func (a *Agent) renewInterval(start time.Time) time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.Targets {
		if l, ok := a.leases[c.Name]; ok {
			return l.NextRenewalAt.Sub(start)
		}
	}
	return a.Interval
}

// sweep renews every target.
func (a *Agent) sweep(ctx context.Context) {
	for _, c := range a.Targets {
		_ = a.reconcile(ctx, c)
	}
}

// reconcile brings one target up to date: fetch or renew its lease, render,
// and install the result.
func (a *Agent) reconcile(ctx context.Context, c Config) error {
	a.init()
	now := a.Clock.Now()

	a.mu.Lock()
	_, havePrev := a.leases[c.Name]
	a.mu.Unlock()

	var l lease.Lease
	var err error
	if !havePrev {
		l, err = a.Client.Fetch(ctx, c.Name, now)
	} else {
		l, err = a.Client.Renew(ctx, c.Name, now)
	}
	if err != nil {
		a.logger().Printf("lease %s: %v", c.Name, err)
		return nil
	}

	if err := a.installer.Install(c.Target, l.Values); err != nil {
		return err
	}

	a.record(c.Name, l, c.Target.Path)
	return nil
}

func (a *Agent) record(name string, l lease.Lease, path string) {
	a.init()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.leases[name] = l
	a.rendered[name] = path
}

// Renew forces one reconciliation of every target regardless of its deadline.
func (a *Agent) Renew(ctx context.Context) error {
	var firstErr error
	for _, c := range a.Targets {
		if err := a.reconcile(ctx, c); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Stop removes every file this process installed.
func (a *Agent) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.rendered == nil {
		return nil
	}
	var firstErr error
	for name, path := range a.rendered {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			a.logger().Printf("cleanup %s: %v", name, err)
			if firstErr == nil {
				firstErr = err
			}
		}
		delete(a.rendered, name)
	}
	return firstErr
}
