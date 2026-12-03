package render

import (
	"fmt"
	"strings"

	"filterfork-mediacmd/internal/profile"
)

// WatermarkVersion identifies the watermark layout used by the renderer.
const WatermarkVersion = 1

func fontSize(preset string) int {
	switch preset {
	case "promo":
		return 48
	default:
		return 28
	}
}

// BuildFilter returns the filtergraph for a request.
func BuildFilter(req profile.Request) string {
	segments := make([]string, 0, 2)
	if req.Watermark != "" {
		segments = append(segments, fmt.Sprintf(
			"drawtext=text='%s':fontsize=%d:fontcolor=white:x=10:y=10",
			req.Watermark,
			fontSize(req.Preset),
		))
	}
	segments = append(segments, fmt.Sprintf("scale=%s", req.Resolution))
	return strings.Join(segments, ",")
}
