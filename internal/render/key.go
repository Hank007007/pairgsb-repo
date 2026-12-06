package render

import (
	"errors"
	"path/filepath"
	"strconv"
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
	out := filepath.Clean(filepath.Join(root, rel))

	if !pathWithin(root, out) {
		return "", ErrOutputOutsideRoot
	}
	return out, nil
}

// DedupeKey returns the cache key for a request.
func DedupeKey(req profile.Request) string {
	fields := []string{
		req.SourceKey,
		req.Format,
		BuildFilter(req),
		req.Watermark,
		strconv.Itoa(WatermarkVersion),
		req.Bitrate,
	}

	var b strings.Builder
	for _, field := range fields {
		b.WriteString(strconv.Itoa(len(field)))
		b.WriteByte(':')
		b.WriteString(field)
		b.WriteByte(';')
	}
	return b.String()
}

func pathWithin(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	if rel == "." {
		return true
	}
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == ".." {
			return false
		}
	}
	return true
}
