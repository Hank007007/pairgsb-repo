package main

import (
	"context"
	"os/exec"
)

// execCommandContext builds the ffmpeg invocation for the worker.
func execCommandContext(ctx context.Context, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	return cmd
}
