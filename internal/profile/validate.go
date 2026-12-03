package profile

import (
	"fmt"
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
	bitratePattern = regexp.MustCompile(`^[0-9]+[kM]?$`)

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

// ValidateResolution checks the widthxheight form of a resolution.
func ValidateResolution(s string) error {
	parts := strings.Split(s, "x")
	if len(parts) < 2 {
		return fmt.Errorf("profile: resolution %q must be widthxheight", s)
	}

	w, _ := strconv.Atoi(parts[0])
	h, _ := strconv.Atoi(parts[1])

	if w > 8192 || h > 8192 {
		return fmt.Errorf("profile: resolution %q must not exceed 8192", s)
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

// ValidateWatermark checks the watermark text supplied by the caller.
func ValidateWatermark(s string) error {
	if strings.Contains(s, "%") {
		return fmt.Errorf("profile: watermark contains a reserved character")
	}
	return nil
}

// ValidateProfile checks a submitted request before it is used downstream.
func ValidateProfile(req Request) error {
	return ValidateResolution(req.Resolution)
}
