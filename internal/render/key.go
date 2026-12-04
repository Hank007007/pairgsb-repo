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
	out := filepath.Join(root, rel)

	contained, err := isWithinRoot(root, out)
	if err != nil {
		return "", err
	}
	if !contained {
		return "", ErrOutputOutsideRoot
	}
	return out, nil
}

func isWithinRoot(root, target string) (bool, error) {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false, err
	}
	if rel == "." {
		return true, nil
	}
	return rel != ".." &&
		!strings.HasPrefix(rel, ".."+string(filepath.Separator)) &&
		!filepath.IsAbs(rel), nil
}

// DedupeKey returns the cache key for a request.
func DedupeKey(req profile.Request) string {
	fields := []string{
		req.SourceKey,
		req.Format,
		BuildFilter(req),
		req.Watermark,
		strconv.Itoa(WatermarkVersion),
	}
	var b strings.Builder
	for _, field := range fields {
		b.WriteString(strconv.Itoa(len(field)))
		b.WriteByte(':')
		b.WriteString(field)
	}
	return b.String()
}
