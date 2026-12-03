// Command collector runs the multipart upload intake and download service.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"boundarylatch/internal/service"
	"boundarylatch/internal/store"
	"boundarylatch/internal/upload"
)

type tenantConfig struct {
	Parts    int   `json:"parts"`
	PartSize int64 `json:"part_size"`
	Total    int64 `json:"total"`
}

type config struct {
	Listen   string                  `json:"listen"`
	BlobRoot string                  `json:"blob_root"`
	MetaRoot string                  `json:"meta_root"`
	Tenants  map[string]tenantConfig `json:"tenants"`
}

func loadConfig(path string) (config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return config{}, err
	}
	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return config{}, err
	}
	if cfg.Listen == "" {
		cfg.Listen = ":8080"
	}
	if cfg.BlobRoot == "" {
		cfg.BlobRoot = "data/blobs"
	}
	if cfg.MetaRoot == "" {
		cfg.MetaRoot = "data/meta"
	}
	for tenant, t := range cfg.Tenants {
		if t.Parts < 0 || t.PartSize < 0 || t.Total < 0 {
			return config{}, fmt.Errorf("tenant %q: negative limit", tenant)
		}
	}
	return cfg, nil
}

func limitsFrom(cfg config) upload.Limits {
	limits := upload.Limits{Tenants: make(map[string]upload.Override, len(cfg.Tenants))}
	for tenant, t := range cfg.Tenants {
		limits.Tenants[tenant] = upload.Override{
			Parts:    t.Parts,
			PartSize: t.PartSize,
			Total:    t.Total,
		}
	}
	return limits
}

func main() {
	configPath := flag.String("config", "config.json", "path to the service configuration")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	blobs := &store.Blobs{Root: filepath.Clean(cfg.BlobRoot)}
	meta := &store.Meta{Root: filepath.Clean(cfg.MetaRoot)}
	intake := &service.Intake{
		Blobs:  blobs,
		Meta:   meta,
		Limits: limitsFrom(cfg),
	}
	download := &service.Download{Blobs: blobs, Meta: meta}

	mux := http.NewServeMux()
	mux.Handle("/upload", intake)
	mux.Handle("/download", download)

	log.Printf("collector listening on %s", cfg.Listen)
	if err := http.ListenAndServe(cfg.Listen, mux); err != nil {
		log.Fatal(err)
	}
}
