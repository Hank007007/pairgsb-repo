package profile

import "testing"

func TestValidateResolutionRejectsMalformedValues(t *testing.T) {
	for _, resolution := range []string{
		"1920x1080x2",
		"0x1080",
		"1080x0",
		"1e3x100",
		"1920X1080",
		"1920x",
		"x1080",
		"",
		" ",
		"1920 x1080",
		"-1x1080",
		"+1920x1080",
		"1920.0x1080",
		"8193x1080",
		"1920x8193",
		"abc",
		"abcxdef",
		"\u0661\u0669\u0662\u0660x1080",
	} {
		if err := ValidateResolution(resolution); err == nil {
			t.Errorf("ValidateResolution(%q) = nil, want an error", resolution)
		}
	}
}

func TestValidateResolutionAcceptsBoundaryValues(t *testing.T) {
	for _, resolution := range []string{"1x1", "8192x8192", "1x8192", "8192x1"} {
		if err := ValidateResolution(resolution); err != nil {
			t.Errorf("ValidateResolution(%q) = %v, want nil", resolution, err)
		}
	}
}

func TestValidateWatermarkRejectsReservedCharacters(t *testing.T) {
	for _, watermark := range []string{
		"a,b",
		"a:b",
		"a'b",
		`a\b`,
		"a%b",
		"line\nbreak",
		"line\rbreak",
		"tab\there",
		"x:y,z'",
	} {
		if err := ValidateWatermark(watermark); err == nil {
			t.Errorf("ValidateWatermark(%q) = nil, want an error", watermark)
		}
	}
}

func TestValidateBitrateRejectsMalformedValues(t *testing.T) {
	for _, bitrate := range []string{
		"8Mbit",
		"800K",
		"-1",
		"1.5M",
		"M",
		"k",
		" 800",
		"800 ",
	} {
		if err := ValidateBitrate(bitrate); err == nil {
			t.Errorf("ValidateBitrate(%q) = nil, want an error", bitrate)
		}
	}
}

func TestValidateBitrateAcceptsDocumentedValues(t *testing.T) {
	for _, bitrate := range []string{"", "800", "800k", "5M"} {
		if err := ValidateBitrate(bitrate); err != nil {
			t.Errorf("ValidateBitrate(%q) = %v, want nil", bitrate, err)
		}
	}
}

func TestValidateProfileRejectsBadRequest(t *testing.T) {
	req := Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "nope",
		Format:     "gif",
		Resolution: "1280x720",
		Bitrate:    "8Mbit",
	}
	if err := ValidateProfile(req); err == nil {
		t.Fatal("ValidateProfile() = nil, want an error for unknown preset/format and bad bitrate")
	}
}

func TestValidateProfileChecksEveryField(t *testing.T) {
	good := Request{
		SourceKey:  "uploads/clip.mov",
		Preset:     "standard",
		Format:     "mp4",
		Resolution: "1280x720",
		Bitrate:    "5M",
		Watermark:  "Acme Corp",
	}
	broken := good
	broken.Preset = "nope"
	if err := ValidateProfile(broken); err == nil {
		t.Error("ValidateProfile() accepted an unknown preset")
	}

	broken = good
	broken.Format = "gif"
	if err := ValidateProfile(broken); err == nil {
		t.Error("ValidateProfile() accepted an unsupported format")
	}

	broken = good
	broken.Resolution = "1920x1080x2"
	if err := ValidateProfile(broken); err == nil {
		t.Error("ValidateProfile() accepted a malformed resolution")
	}

	broken = good
	broken.Bitrate = "8Mbit"
	if err := ValidateProfile(broken); err == nil {
		t.Error("ValidateProfile() accepted a malformed bitrate")
	}

	broken = good
	broken.Watermark = "a,b'c"
	if err := ValidateProfile(broken); err == nil {
		t.Error("ValidateProfile() accepted a reserved-character watermark")
	}

	broken = good
	broken.SourceKey = ""
	if err := ValidateProfile(broken); err == nil {
		t.Error("ValidateProfile() accepted an empty source key")
	}

	broken = good
	broken.SourceKey = "uploads/clip\n.mov"
	if err := ValidateProfile(broken); err == nil {
		t.Error("ValidateProfile() accepted a source key with a newline")
	}
}

func TestValidateSourceKeyRejectsTraversal(t *testing.T) {
	for _, sourceKey := range []string{
		"",
		"../out2/x.mp4",
		"../output/x.mp4",
		"uploads/../../x.mov",
		"/etc/passwd",
		"uploads/clip\n.mov",
	} {
		if err := ValidateSourceKey(sourceKey); err == nil {
			t.Errorf("ValidateSourceKey(%q) = nil, want an error", sourceKey)
		}
	}
}

func TestValidateSourceKeyAcceptsRelativeKeys(t *testing.T) {
	for _, sourceKey := range []string{
		"uploads/clip.mov",
		"x.mp4",
		"a/b/c.webm",
		"uploads/2026/clip-1.mov",
	} {
		if err := ValidateSourceKey(sourceKey); err != nil {
			t.Errorf("ValidateSourceKey(%q) = %v, want nil", sourceKey, err)
		}
	}
}
