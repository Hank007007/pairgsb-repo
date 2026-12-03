package main

import (
	"context"
	"path/filepath"
	"testing"

	"filterfork-mediacmd/internal/profile"
	"filterfork-mediacmd/internal/queue"
	"filterfork-mediacmd/internal/render"
)

func TestProcessJobRendersNormalRequest(t *testing.T) {
	var calls [][]string
	run := func(ctx context.Context, args []string) error {
		calls = append(calls, args)
		return nil
	}

	root := filepath.Join("var", "out")
	cache := render.NewCache()
	job := queue.Job{Request: profile.Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "standard",
		Format:     "mp4",
		Resolution: "1280x720",
		Watermark:  "Acme Corp",
	}}

	if err := processJob(context.Background(), job, root, cache, run); err != nil {
		t.Fatalf("processJob() error = %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("renderer called %d times, want 1", len(calls))
	}

	key := render.DedupeKey(job.Request)
	if _, ok := cache.Get(key); !ok {
		t.Fatal("cache does not contain the rendered request")
	}

	if err := processJob(context.Background(), job, root, cache, run); err != nil {
		t.Fatalf("second processJob() error = %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("renderer called %d times after cache hit, want 1", len(calls))
	}
}

func TestProcessJobRejectsUnknownPreset(t *testing.T) {
	run := func(ctx context.Context, args []string) error {
		t.Fatal("renderer should not run for an unknown preset")
		return nil
	}

	job := queue.Job{Request: profile.Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "does-not-exist",
		Format:     "mp4",
		Resolution: "1280x720",
	}}

	if err := processJob(context.Background(), job, "out", render.NewCache(), run); err == nil {
		t.Fatal("processJob() = nil, want an error for an unknown preset")
	}
}
