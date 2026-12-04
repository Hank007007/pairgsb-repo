package render

import (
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

// BuildThumbnailArgv returns the ffmpeg argument vector used by the
// synchronous thumbnail endpoint. Like BuildArgv it returns only the
// arguments, without the program name, and ffmpeg is executed directly so
// user data is never re-parsed by a shell.
func BuildThumbnailArgv(req profile.Request, outPath string) []string {
	args := []string{
		"-y",
		"-i", req.SourceKey,
		"-vf", BuildFilter(req),
		"-frames:v", "1",
	}
	if req.Bitrate != "" {
		args = append(args, "-b:v", req.Bitrate)
	}
	args = append(args, outPath)
	return args
}
