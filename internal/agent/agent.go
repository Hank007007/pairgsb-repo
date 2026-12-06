// Package agent wires the lease client, the renderer, and the state directory
// into the sidecar's main loop.
package agent

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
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
	// RetryInterval paces retries after a failed renewal while the last
	// good lease is still valid. A zero value defaults to one second.
	RetryInterval time.Duration

	installer *render.Installer

	mu        sync.Mutex
	leases    map[string]lease.Lease // last good answer per target
	rendered  map[string]string      // lease name -> installed path
	retryAt   map[string]time.Time   // earliest next renewal retry
	withdrawn map[string]bool        // deadline reached and file removed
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
	if a.retryAt == nil {
		a.retryAt = map[string]time.Time{}
	}
	if a.withdrawn == nil {
		a.withdrawn = map[string]bool{}
	}
	if a.Interval <= 0 {
		a.Interval = time.Second
	}
}

func (a *Agent) retryDelay() time.Duration {
	if a.RetryInterval > 0 {
		return a.RetryInterval
	}
	return time.Second
}

// Start performs the first fetch and render for every target and records what
// it installed. Startup failures are loud and are returned to the caller.
func (a *Agent) Start(ctx context.Context) error {
	a.init()
	for _, c := range a.Targets {
		// Remove partial replacements left by a dead incarnation before
		// rendering; a temp name is never a valid output.
		if err := render.RemoveStaleTemps(c.Target.Path); err != nil {
			a.logger().Printf("clean stale temp for %s: %v", c.Name, err)
		}
		if err := a.fetchAndInstall(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

// Run starts the agent and then sweeps every target on the configured
// interval. Each sweep reconciles deadlines from the latest answer the
// process actually received, so a shortened duration or a non-renewable
// answer changes the cadence immediately instead of being governed by the
// first lease. The loop stops when ctx is cancelled.
func (a *Agent) Run(ctx context.Context) error {
	a.init()
	if err := a.Start(ctx); err != nil {
		return err
	}
	ticker := a.Clock.NewTicker(a.Interval)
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

// sweep evaluates every target once against the current clock. Errors are
// reported through the logger; a transient failure keeps the last good file.
func (a *Agent) sweep(ctx context.Context) {
	for _, c := range a.Targets {
		if err := a.step(ctx, c); err != nil {
			a.logger().Printf("lease %s: %v", c.Name, err)
		}
	}
}

// step runs the deadline state machine for one target.
func (a *Agent) step(ctx context.Context, c Config) error {
	a.init()
	now := a.Clock.Now()

	a.mu.Lock()
	l, haveLease := a.leases[c.Name]
	isWithdrawn := a.withdrawn[c.Name]
	nextRetry := a.retryAt[c.Name]
	a.mu.Unlock()

	if !haveLease {
		return a.fetchAndInstall(ctx, c)
	}
	if isWithdrawn {
		return nil
	}

	// The deadline carried by the last good answer governs the bytes on
	// disk; a failed renewal never extends it.
	if !now.Before(l.ExpiresAt) {
		return a.withdraw(c, l)
	}

	// A response that declares the lease non-renewable is authoritative:
	// do not keep renewing on the old schedule; wait for the deadline and
	// let the expiry path withdraw the file.
	if l.Renewable && !now.Before(l.NextRenewalAt) && !now.Before(nextRetry) {
		return a.renewAndInstall(ctx, c, now)
	}
	return nil
}

// reconcile performs one forced reconciliation of a target: the initial
// fetch when no lease is known yet, otherwise one renewal attempt.
func (a *Agent) reconcile(ctx context.Context, c Config) error {
	a.init()
	now := a.Clock.Now()
	a.mu.Lock()
	_, havePrev := a.leases[c.Name]
	a.mu.Unlock()
	if !havePrev {
		return a.fetchAndInstall(ctx, c)
	}
	return a.renewAndInstall(ctx, c, now)
}

// Renew forces one reconciliation of every target regardless of its deadline.
func (a *Agent) Renew(ctx context.Context) error {
	a.init()
	var firstErr error
	for _, c := range a.Targets {
		if err := a.reconcile(ctx, c); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (a *Agent) fetchAndInstall(ctx context.Context, c Config) error {
	now := a.Clock.Now()
	l, err := a.Client.Fetch(ctx, c.Name, now)
	if err != nil {
		return fmt.Errorf("fetch lease: %w", err)
	}
	if err := a.installer.Install(c.Target, l.Values); err != nil {
		return err
	}
	a.record(c.Name, l, c.Target.Path)
	a.mu.Lock()
	delete(a.retryAt, c.Name)
	delete(a.withdrawn, c.Name)
	a.mu.Unlock()
	return nil
}

func (a *Agent) renewAndInstall(ctx context.Context, c Config, now time.Time) error {
	l, err := a.Client.Renew(ctx, c.Name, now)
	if err != nil {
		a.scheduleRetry(c.Name, now)
		return fmt.Errorf("renew lease: %w", err)
	}
	if err := a.installer.Install(c.Target, l.Values); err != nil {
		// The new answer could not be installed (for example the template
		// now references a key the response dropped). The previous file
		// stays exactly as it was and the last good deadline still governs
		// it; retry at a reasonable pace.
		a.scheduleRetry(c.Name, now)
		return err
	}
	a.record(c.Name, l, c.Target.Path)
	a.mu.Lock()
	delete(a.retryAt, c.Name)
	delete(a.withdrawn, c.Name)
	a.mu.Unlock()
	return nil
}

func (a *Agent) scheduleRetry(name string, now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.retryAt[name] = now.Add(a.retryDelay())
}

// withdraw removes the output for a lease whose last good deadline passed.
// Removal goes through the same confined, symlink-aware guard as writes.
func (a *Agent) withdraw(c Config, l lease.Lease) error {
	if err := a.installer.Remove(c.Target); err != nil {
		return fmt.Errorf("expire lease: %w", err)
	}
	a.logger().Printf("lease %s: deadline %s reached; removed %s", c.Name, l.ExpiresAt.Format(time.RFC3339), c.Target.Path)
	a.mu.Lock()
	a.withdrawn[c.Name] = true
	delete(a.retryAt, c.Name)
	delete(a.rendered, c.Name)
	a.mu.Unlock()
	return nil
}

func (a *Agent) record(name string, l lease.Lease, path string) {
	a.init()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.leases[name] = l
	a.rendered[name] = path
}

// Stop stops the agent and removes the credentials in the state directory.
// Cleanup is driven by scanning the directory itself, so files left by an
// earlier incarnation (crash, kill, deploy) and partial temporary files are
// removed too, not only paths this process remembered writing.
func (a *Agent) Stop() error {
	a.init()

	var firstErr error
	if a.Root != "" {
		if err := removeStateDirContents(a.Root); err != nil {
			a.logger().Printf("cleanup state dir %s: %v", a.Root, err)
			firstErr = err
		}
	}

	a.mu.Lock()
	paths := make([]string, 0, len(a.rendered))
	for _, path := range a.rendered {
		paths = append(paths, path)
	}
	a.rendered = map[string]string{}
	a.leases = map[string]lease.Lease{}
	a.retryAt = map[string]time.Time{}
	a.withdrawn = map[string]bool{}
	a.mu.Unlock()

	// Belt and braces: remove recorded destinations through the guarded
	// installer; the directory scan above already covered them.
	for _, path := range paths {
		if err := a.installer.Remove(render.Target{Path: path}); err != nil && !os.IsNotExist(err) {
			a.logger().Printf("cleanup %s: %v", path, err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// removeStateDirContents removes every file and symlink beneath root and
// then removes now-empty subdirectories bottom-up. The root directory itself
// is kept. Walking does not follow symlinked directories, so a link pointing
// outside the root is removed as the link itself and never causes deletion
// outside the tree.
func removeStateDirContents(root string) error {
	root = filepath.Clean(root)
	var files []string
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if d.IsDir() {
			if p != root {
				dirs = append(dirs, p)
			}
			return nil
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return err
	}

	var firstErr error
	for _, p := range files {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) && firstErr == nil {
			firstErr = fmt.Errorf("remove %s: %w", p, err)
		}
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := os.Remove(dirs[i]); err != nil && !os.IsNotExist(err) {
			// A non-empty directory (or one with a still-open handle) is
			// left in place; its files were already removed.
		}
	}
	return firstErr
}
