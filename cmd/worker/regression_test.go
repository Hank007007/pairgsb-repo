package main

import (
	"context"
	"testing"

	"filterfork-mediacmd/internal/profile"
	"filterfork-mediacmd/internal/queue"
	"filterfork-mediacmd/internal/render"
)

func TestProcessJobRejectsInvalidRequestBeforeRendering(t *testing.T) {
	run := func(ctx context.Context, args []string) error {
		t.Fatalf("renderer must not run for an invalid request, got args %v", args)
		return nil
	}

	base := profile.Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "standard",
		Format:     "mp4",
		Resolution: "1280x720",
	}
	invalid := []profile.Request{
		withRequest(base, func(r *profile.Request) { r.Preset = "nope" }),
		withRequest(base, func(r *profile.Request) { r.Format = "gif" }),
		withRequest(base, func(r *profile.Request) { r.Resolution = "abc" }),
		withRequest(base, func(r *profile.Request) { r.Resolution = "1920x1080x2" }),
		withRequest(base, func(r *profile.Request) { r.Bitrate = "8Mbit" }),
		withRequest(base, func(r *profile.Request) { r.Watermark = "x:y,z'" }),
		withRequest(base, func(r *profile.Request) { r.SourceKey = "../output/x.mov" }),
		withRequest(base, func(r *profile.Request) { r.SourceKey = "../out2/x.mp4" }),
	}

	for _, req := range invalid {
		job := queue.Job{Request: req}
		if err := processJob(context.Background(), job, "out", render.NewCache(), run); err == nil {
			t.Errorf("processJob(%+v) = nil, want a validation error", req)
		}
	}
}

func withRequest(req profile.Request, mutate func(*profile.Request)) profile.Request {
	mutate(&req)
	return req
}
