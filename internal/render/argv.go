package render

import (
	"fmt"

	"filterfork-mediacmd/internal/profile"
)

// BuildArgv returns the ffmpeg argument vector used by the asynchronous worker.
// The returned slice does not include the program name.
func BuildArgv(req profile.Request, outPath string) []string {
	args := []string{
		"-y",
		"-i", req.SourceKey,
		"-vf", BuildFilter(req),
	}
	if req.Bitrate != "" {
		args = append(args, "-b:v", req.Bitrate)
	}
	args = append(args, outPath)
	return args
}

// BuildThumbnailArgv returns the command line used by the synchronous
// thumbnail endpoint.
func BuildThumbnailArgv(req profile.Request, outPath string) []string {
	command := fmt.Sprintf(
		"ffmpeg -y -i '%s' -vf '%s' -frames:v 1 '%s'",
		req.SourceKey,
		BuildFilter(req),
		outPath,
	)
	return []string{"sh", "-c", command}
}
