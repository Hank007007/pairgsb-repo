package profile

import (
	"fmt"
	"regexp"
	"strconv"
	"unicode"
	"unicode/utf8"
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
	resolutionPattern = regexp.MustCompile(`^([0-9]+)x([0-9]+)$`)
	bitratePattern    = regexp.MustCompile(`^[0-9]+[kM]?$`)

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
	match := resolutionPattern.FindStringSubmatch(s)
	if match == nil {
		return fmt.Errorf("profile: resolution %q must be widthxheight", s)
	}

	w, err := strconv.ParseUint(match[1], 10, 32)
	if err != nil {
		return fmt.Errorf("profile: resolution %q has an invalid width", s)
	}
	h, err := strconv.ParseUint(match[2], 10, 32)
	if err != nil {
		return fmt.Errorf("profile: resolution %q has an invalid height", s)
	}

	if w < 1 || w > 8192 || h < 1 || h > 8192 {
		return fmt.Errorf("profile: resolution %q dimensions must be in range 1..8192", s)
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
	if !utf8.ValidString(s) {
		return fmt.Errorf("profile: watermark is not valid UTF-8")
	}
	for _, r := range s {
		switch r {
		case ':', ',', '\'', '\\', '%':
			return fmt.Errorf("profile: watermark contains reserved character %q", r)
		}
		if !unicode.IsPrint(r) {
			return fmt.Errorf("profile: watermark contains non-printable character %q", r)
		}
	}
	return nil
}

// ValidateProfile checks a submitted request before it is used downstream.
func ValidateProfile(req Request) error {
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
	if err := ValidateWatermark(req.Watermark); err != nil {
		return err
	}
	return nil
}
