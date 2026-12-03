// Command mintmount is the sidecar entry point: it fetches short-lived
// credentials, renders them into application-readable files, and renews them.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"mintmount/internal/agent"
	"mintmount/internal/clock"
	"mintmount/internal/lease"
	"mintmount/internal/render"
)

// targetConfig is one entry of the -config file.
type targetConfig struct {
	Lease    string `json:"lease"`
	Path     string `json:"path"`
	Template string `json:"template"`
	Mode     uint32 `json:"mode"`
}

type fileConfig struct {
	Backend struct {
		URL string `json:"url"`
	} `json:"backend"`
	Root     string         `json:"root"`
	Interval string         `json:"interval"`
	Targets  []targetConfig `json:"targets"`
}

func main() {
	var (
		configPath = flag.String("config", "", "path to the JSON config file")
		root       = flag.String("root", "", "state directory (overrides config)")
		interval   = flag.Duration("interval", 0, "renewal sweep interval (overrides config)")
	)
	flag.Parse()

	if err := run(*configPath, *root, *interval); err != nil {
		fmt.Fprintf(os.Stderr, "mintmount: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath, rootOverride string, intervalOverride time.Duration) error {
	if configPath == "" {
		return fmt.Errorf("-config is required")
	}
	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}
	if rootOverride != "" {
		cfg.Root = rootOverride
	}
	if cfg.Root == "" {
		return fmt.Errorf("no root configured")
	}
	interval := 250 * time.Millisecond
	if cfg.Interval != "" {
		d, err := time.ParseDuration(cfg.Interval)
		if err != nil {
			return fmt.Errorf("interval: %w", err)
		}
		interval = d
	}
	if intervalOverride > 0 {
		interval = intervalOverride
	}

	if err := os.MkdirAll(cfg.Root, 0o700); err != nil {
		return fmt.Errorf("create root: %w", err)
	}

	targets := make([]agent.Config, 0, len(cfg.Targets))
	for _, t := range cfg.Targets {
		mode := os.FileMode(t.Mode)
		if mode == 0 {
			mode = 0o400
		}
		targets = append(targets, agent.Config{
			Name: t.Lease,
			Target: render.Target{
				Name:     t.Lease,
				Path:     filepath.Join(cfg.Root, t.Path),
				Template: t.Template,
				Mode:     mode,
			},
		})
	}

	a := &agent.Agent{
		Client:   &lease.Client{Backend: &httpBackend{base: cfg.Backend.URL}},
		Clock:    clock.System{},
		Root:     cfg.Root,
		Targets:  targets,
		Interval: interval,
		Logger:   log.New(os.Stderr, "mintmount: ", log.LstdFlags),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	runErr := a.Run(ctx)
	stopErr := a.Stop()
	if runErr != nil {
		return runErr
	}
	return stopErr
}

func loadConfig(path string) (fileConfig, error) {
	var cfg fileConfig
	body, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(body, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

// httpBackend talks to the upstream lease endpoint.
type httpBackend struct {
	base string
}

func (b *httpBackend) Fetch(ctx context.Context, name string) (lease.Response, error) {
	return b.call(ctx, http.MethodGet, "/v1/leases/"+name)
}

func (b *httpBackend) Renew(ctx context.Context, name string) (lease.Response, error) {
	return b.call(ctx, http.MethodPost, "/v1/leases/"+name+"/renew")
}

func (b *httpBackend) call(ctx context.Context, method, path string) (lease.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, b.base+path, nil)
	if err != nil {
		return lease.Response{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return lease.Response{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return lease.Response{}, fmt.Errorf("upstream %s: %s", path, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return lease.Response{}, fmt.Errorf("read upstream %s: %w", path, err)
	}
	return lease.DecodeResponse(body)
}
