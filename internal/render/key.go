package render

import (
	"errors"
	"path/filepath"
	"strings"

	"filterfork-mediacmd/internal/profile"
)

// ErrOutputOutsideRoot is returned when a destination would leave the output root.
var ErrOutputOutsideRoot = errors.New("render: output path is outside the output root")

// OutputPath maps a source key to a destination beneath outRoot.
func OutputPath(outRoot, sourceKey, format string) (string, error) {
	root := filepath.Clean(outRoot)
	ext := filepath.Ext(sourceKey)
	rel := strings.TrimSuffix(sourceKey, ext) + "." + format
	out := filepath.Join(root, rel)

	if !strings.HasPrefix(out, root) {
		return "", ErrOutputOutsideRoot
	}
	return out, nil
}

// DedupeKey returns the cache key for a request.
func DedupeKey(req profile.Request) string {
	return strings.Join([]string{
		req.SourceKey,
		req.Format,
		req.Resolution,
		req.Watermark,
	}, "|")
}
