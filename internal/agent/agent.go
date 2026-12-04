// Package agent wires the lease client, the renderer, and the state directory
// into the sidecar's main loop.
package agent

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mintmount/internal/clock"
	"mintmount/internal/fsguard"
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

// state is what the loop currently knows about one configured lease.
type state struct {
	lease lease.Lease
	have  bool
	// retryAt bounds the wait between attempts while a renewal keeps
	// failing; it never moves the lease's own expiry.
	retryAt time.Time
	// done means the file has been withdrawn after expiry; the target is
	// left alone from then on.
	done bool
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

	mu     sync.Mutex
	states map[string]*state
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
	if a.states == nil {
		a.states = map[string]*state{}
	}
	if a.Interval <= 0 {
		a.Interval = time.Second
	}
}

func (a *Agent) getState(name string) *state {
	s, ok := a.states[name]
	if !ok {
		s = &state{}
		a.states[name] = s
	}
	return s
}

// Start performs the first fetch and render for every target and records what
// it installed. A failure aborts startup before any later target is touched.
func (a *Agent) Start(ctx context.Context) error {
	a.init()
	for _, c := range a.Targets {
		if err := a.reconcile(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

// Run starts the agent and then services each lease on the cadence its latest
// response dictates. Every deadline is anchored to a response the process
// actually received; a shorter lease or a non-renewable answer takes effect
// immediately, and an expired lease is withdrawn.
func (a *Agent) Run(ctx context.Context) error {
	if err := a.Start(ctx); err != nil {
		return err
	}
	for {
		wait := a.nextWake()
		if wait <= 0 {
			wait = a.Interval
		}
		ticker := a.Clock.NewTicker(wait)
		select {
		case <-ctx.Done():
			ticker.Stop()
			return nil
		case <-ticker.C():
			ticker.Stop()
			for _, c := range a.Targets {
				if err := a.processDue(ctx, c); err != nil {
					return err
				}
			}
		}
	}
}

// nextWake returns the time until the nearest renewal, expiry, or retry.
func (a *Agent) nextWake() time.Duration {
	now := a.Clock.Now()
	var next time.Time
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.Targets {
		s, ok := a.states[c.Name]
		if !ok || !s.have || s.done {
			continue
		}
		candidates := []time.Time{s.lease.ExpiresAt}
		if s.lease.Renewable && !s.lease.NextRenewalAt.IsZero() {
			candidates = append(candidates, s.lease.NextRenewalAt)
		}
		if !s.retryAt.IsZero() {
			candidates = append(candidates, s.retryAt)
		}
		for _, at := range candidates {
			if next.IsZero() || at.Before(next) {
				next = at
			}
		}
	}
	if next.IsZero() {
		return a.Interval
	}
	return next.Sub(now)
}

// processDue handles one target if its renewal, retry, or expiry is due.
func (a *Agent) processDue(ctx context.Context, c Config) error {
	now := a.Clock.Now()
	a.mu.Lock()
	s := a.getState(c.Name)
	if s.done || !s.have {
		a.mu.Unlock()
		return nil
	}
	expired := !now.Before(s.lease.ExpiresAt)
	renewDue := s.lease.Renewable && (now.Equal(s.lease.NextRenewalAt) || now.After(s.lease.NextRenewalAt))
	a.mu.Unlock()

	if expired {
		// No upstream answer stands behind these values any longer.
		if err := a.installer.Remove(c.Target); err != nil {
			return err
		}
		a.mu.Lock()
		s.done = true
		a.mu.Unlock()
		a.logger().Printf("lease %s: expired at %s, removed %q", c.Name, s.lease.ExpiresAt.Format(time.RFC3339), c.Target.Path)
		return nil
	}
	if !renewDue {
		return nil
	}
	// The retry throttle only paces renewal attempts; it must never postpone
	// an expiry that has already come due.
	if !s.retryAt.IsZero() && now.Before(s.retryAt) {
		return nil
	}

	if err := a.reconcile(ctx, c); err != nil {
		if isBackendError(err) {
			// The last good answer stays valid until its own deadline; keep
			// retrying at a steady pace without extending anything.
			a.logger().Printf("lease %s: %v", c.Name, err)
			a.mu.Lock()
			s.retryAt = now.Add(a.Interval)
			a.mu.Unlock()
			return nil
		}
		return err
	}
	return nil
}

// backendError marks a failure that did not produce a new lease, so the loop
// can retry instead of tearing the process down.
type backendError struct{ err error }

func (e *backendError) Error() string { return e.err.Error() }
func (e *backendError) Unwrap() error { return e.err }

func isBackendError(err error) bool {
	_, ok := err.(*backendError)
	return ok
}

// reconcile brings one target up to date: fetch or renew its lease, render,
// and install the result. An upstream failure leaves the previous file and
// lease untouched; a render or install failure is returned to the caller.
func (a *Agent) reconcile(ctx context.Context, c Config) error {
	a.init()
	now := a.Clock.Now()

	a.mu.Lock()
	s := a.getState(c.Name)
	havePrev := s.have
	a.mu.Unlock()

	var l lease.Lease
	var err error
	if !havePrev {
		l, err = a.Client.Fetch(ctx, c.Name, now)
	} else {
		l, err = a.Client.Renew(ctx, c.Name, now)
	}
	if err != nil {
		return &backendError{err}
	}

	if err := a.installer.Install(c.Target, l.Values); err != nil {
		return err
	}

	a.record(c.Name, l)
	return nil
}

func (a *Agent) record(name string, l lease.Lease) {
	a.init()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.states[name] = &state{lease: l, have: true}
}

// Renew forces one reconciliation of every target regardless of its deadline.
// Upstream failures are returned alongside any local failure.
func (a *Agent) Renew(ctx context.Context) error {
	var firstErr error
	for _, c := range a.Targets {
		if err := a.reconcile(ctx, c); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Stop removes mintmount's files from the state directory. The set of files is
// discovered by scanning, not from what this incarnation remembers, so files
// and partial replacements left by an earlier process are removed as well.
func (a *Agent) Stop() error {
	a.init()
	targets := map[string]bool{}
	for _, c := range a.Targets {
		safe, err := fsguard.CheckPath(a.Root, c.Target.Path)
		if err != nil {
			return err
		}
		targets[safe] = true
	}

	var files, dirs []string
	walkErr := filepath.Walk(a.Root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if path == a.Root {
			return nil
		}
		// Every entry must still resolve beneath the root at removal time.
		if safe, checkErr := fsguard.CheckPath(a.Root, path); checkErr != nil {
			return checkErr
		} else if safe != path && info.Mode()&os.ModeSymlink == 0 {
			path = safe
		}
		mode := info.Mode()
		switch {
		case mode.IsRegular() && (targets[path] || isTempName(filepath.Base(path))):
			files = append(files, path)
		case mode&os.ModeSymlink != 0 && (targets[path] || isTempName(filepath.Base(path))):
			// Remove the link itself, never whatever it points at.
			files = append(files, path)
		case mode.IsDir():
			dirs = append(dirs, path)
		}
		return nil
	})
	if walkErr != nil && !os.IsNotExist(walkErr) {
		return walkErr
	}

	var firstErr error
	for _, path := range files {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			a.logger().Printf("cleanup %s: %v", path, err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	// Empty subdirectories come out after their contents; remove deepest first.
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := os.Remove(dirs[i]); err != nil && !os.IsNotExist(err) {
			if !os.IsExist(err) {
				a.logger().Printf("cleanup %s: %v", dirs[i], err)
			}
		}
	}
	a.mu.Lock()
	a.states = map[string]*state{}
	a.mu.Unlock()
	return firstErr
}

// isTempName reports whether name looks like a Swap intermediate file
// (".<base>.tmp-<pid>-<seq>"). Such names cannot collide with outputs.
func isTempName(name string) bool {
	return strings.HasPrefix(name, ".") && strings.Contains(name, ".tmp-")
}
