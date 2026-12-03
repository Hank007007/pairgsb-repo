package profile

import "testing"

func TestValidatePresetAcceptsKnownPresets(t *testing.T) {
	for _, preset := range []string{"standard", "promo"} {
		if err := ValidatePreset(preset); err != nil {
			t.Errorf("ValidatePreset(%q) = %v, want nil", preset, err)
		}
	}
}

func TestValidateResolutionAcceptsWellFormedValues(t *testing.T) {
	for _, resolution := range []string{"1920x1080", "1280x720", "640x480"} {
		if err := ValidateResolution(resolution); err != nil {
			t.Errorf("ValidateResolution(%q) = %v, want nil", resolution, err)
		}
	}
}

func TestValidateWatermarkAcceptsPlainText(t *testing.T) {
	for _, watermark := range []string{"", "Acme Corp", "live 2026"} {
		if err := ValidateWatermark(watermark); err != nil {
			t.Errorf("ValidateWatermark(%q) = %v, want nil", watermark, err)
		}
	}
}

func TestValidateProfileAcceptsNormalRequest(t *testing.T) {
	req := Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "standard",
		Format:     "mp4",
		Resolution: "1280x720",
		Watermark:  "Acme Corp",
	}
	if err := ValidateProfile(req); err != nil {
		t.Fatalf("ValidateProfile() = %v, want nil", err)
	}
}

func TestValidateFormatAcceptsSupportedContainers(t *testing.T) {
	for _, format := range []string{"mp4", "webm", "jpg"} {
		if err := ValidateFormat(format); err != nil {
			t.Errorf("ValidateFormat(%q) = %v, want nil", format, err)
		}
	}
}
