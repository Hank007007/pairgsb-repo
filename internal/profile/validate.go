package profile

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Request is one submitted transcode request.
type Request struct {
	SourceKey  string `json:"source_key"`
	Preset     string `json:"preset"`
	Format     string `json:"format"`
	Resolution string `json:"resolution"`
	Bitrate    string `json:"bitrate"`
	Watermark  string `json:"watermark"`
}

var (
	bitratePattern    = regexp.MustCompile(`^[0-9]+[kM]?$`)
	resolutionPattern = regexp.MustCompile(`^[0-9]+x[0-9]+$`)

	knownPresets = map[string]struct{}{
		"standard": {},
		"promo":    {},
	}

	knownFormats = map[string]struct{}{
		"mp4":  {},
		"webm": {},
		"jpg":  {},
	}
)

const maxDimension = 8192

// ValidatePreset reports whether preset is one of the supported presets.
func ValidatePreset(preset string) error {
	if _, ok := knownPresets[preset]; !ok {
		return fmt.Errorf("profile: unknown preset %q", preset)
	}
	return nil
}

// ValidateFormat reports whether format is a supported output container.
func ValidateFormat(format string) error {
	if _, ok := knownFormats[format]; !ok {
		return fmt.Errorf("profile: unsupported output format %q", format)
	}
	return nil
}

// ValidateResolution checks the widthxheight form of a resolution. Both
// segments must be plain decimal integers in the inclusive range 1..8192;
// trailing data, exponent notation, signs and non-ASCII digits are rejected.
func ValidateResolution(s string) error {
	if !resolutionPattern.MatchString(s) {
		return fmt.Errorf("profile: resolution %q must be widthxheight", s)
	}

	parts := strings.Split(s, "x")
	width, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("profile: resolution %q must be widthxheight", s)
	}
	height, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("profile: resolution %q must be widthxheight", s)
	}

	for _, dim := range []struct {
		name  string
		value int
	}{
		{"width", width},
		{"height", height},
	} {
		if dim.value < 1 || dim.value > maxDimension {
			return fmt.Errorf("profile: resolution %q %s must be between 1 and %d", s, dim.name, maxDimension)
		}
	}
	return nil
}

// ValidateBitrate checks an optional bitrate expression.
func ValidateBitrate(s string) error {
	if s == "" {
		return nil
	}
	if !bitratePattern.MatchString(s) {
		return fmt.Errorf("profile: bitrate %q must be digits with an optional k or M suffix", s)
	}
	return nil
}

// ValidateWatermark checks the watermark text supplied by the caller. The
// text may contain only printable ASCII characters and spaces, and the
// characters that are structural in a filtergraph segment are forbidden so
// the watermark can never alter the graph's shape.
func ValidateWatermark(s string) error {
	if s == "" {
		return nil
	}
	for _, r := range s {
		if r < 0x20 || r > 0x7e {
			return fmt.Errorf("profile: watermark %q contains a non-printable or non-ASCII character", s)
		}
		switch r {
		case ':', ',', '\'', '\\', '%':
			return fmt.Errorf("profile: watermark %q contains a reserved character", s)
		}
	}
	return nil
}

// ValidateSourceKey checks the user-supplied source object key. It must be
// non-empty and must not carry control characters that could confuse the
// renderer or the filesystem layer.
func ValidateSourceKey(s string) error {
	if s == "" {
		return fmt.Errorf("profile: source key must not be empty")
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("profile: source key %q contains a control character", s)
		}
	}
	for _, segment := range strings.Split(s, "/") {
		if segment == ".." {
			return fmt.Errorf("profile: source key %q must not contain parent-directory segments", s)
		}
	}
	if path.IsAbs(s) {
		return fmt.Errorf("profile: source key %q must be relative", s)
	}
	return nil
}

// ValidateProfile checks a submitted request before it is used downstream.
func ValidateProfile(req Request) error {
	if err := ValidateSourceKey(req.SourceKey); err != nil {
		return err
	}
	if err := ValidatePreset(req.Preset); err != nil {
		return err
	}
	if err := ValidateFormat(req.Format); err != nil {
		return err
	}
	if err := ValidateResolution(req.Resolution); err != nil {
		return err
	}
	if err := ValidateBitrate(req.Bitrate); err != nil {
		return err
	}
	return ValidateWatermark(req.Watermark)
}
