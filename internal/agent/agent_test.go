package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mintmount/internal/clock/clocktest"
	"mintmount/internal/lease"
	"mintmount/internal/lease/leasetest"
	"mintmount/internal/render"
)

func TestAgentStartRendersTarget(t *testing.T) {
	root := t.TempDir()
	backend := leasetest.New()
	backend.ScriptFetch("db", lease.Response{
		Values:        map[string]string{"user": "app", "password": "pw-1"},
		LeaseDuration: 15 * time.Minute,
		Renewable:     true,
	})

	clk := clocktest.New(time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC))
	target := render.Target{
		Name:     "db",
		Path:     filepath.Join(root, "db.conf"),
		Template: "user={{ .user }}\npassword={{ .password }}\n",
		Mode:     0o600,
	}
	a := &Agent{
		Client:  &lease.Client{Backend: backend},
		Clock:   clk,
		Root:    root,
		Targets: []Config{{Name: "db", Target: target}},
	}

	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	got, err := os.ReadFile(target.Path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	want := "user=app\npassword=pw-1\n"
	if string(got) != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

func TestRenewUpdatesFile(t *testing.T) {
	root := t.TempDir()
	backend := leasetest.New()
	backend.ScriptFetch("db", lease.Response{
		Values:        map[string]string{"user": "app", "password": "pw-1"},
		LeaseDuration: 15 * time.Minute,
		Renewable:     true,
	})
	backend.ScriptRenew("db", lease.Response{
		Values:        map[string]string{"user": "app", "password": "pw-2"},
		LeaseDuration: 15 * time.Minute,
		Renewable:     true,
	})

	clk := clocktest.New(time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC))
	target := render.Target{
		Name:     "db",
		Path:     filepath.Join(root, "db.conf"),
		Template: "user={{ .user }}\npassword={{ .password }}\n",
		Mode:     0o600,
	}
	a := &Agent{
		Client:  &lease.Client{Backend: backend},
		Clock:   clk,
		Root:    root,
		Targets: []Config{{Name: "db", Target: target}},
	}

	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := a.Renew(context.Background()); err != nil {
		t.Fatalf("Renew: %v", err)
	}
	got, err := os.ReadFile(target.Path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	want := "user=app\npassword=pw-2\n"
	if string(got) != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
	if backend.RenewCalls["db"] != 1 {
		t.Fatalf("RenewCalls = %d", backend.RenewCalls["db"])
	}
}

func TestStopRemovesInstalledFile(t *testing.T) {
	root := t.TempDir()
	backend := leasetest.New()
	backend.ScriptFetch("db", lease.Response{
		Values:        map[string]string{"user": "app", "password": "pw-1"},
		LeaseDuration: 15 * time.Minute,
		Renewable:     true,
	})
	clk := clocktest.New(time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC))
	target := render.Target{
		Name:     "db",
		Path:     filepath.Join(root, "db.conf"),
		Template: "password={{ .password }}\n",
		Mode:     0o600,
	}
	a := &Agent{
		Client:  &lease.Client{Backend: backend},
		Clock:   clk,
		Root:    root,
		Targets: []Config{{Name: "db", Target: target}},
	}

	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := os.Stat(target.Path); err != nil {
		t.Fatalf("stat before stop: %v", err)
	}
	if err := a.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := os.Stat(target.Path); !os.IsNotExist(err) {
		t.Fatalf("file still present after Stop: %v", err)
	}
}
