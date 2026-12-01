package exposition

import "exposieve/internal/registry"

// RenderOpenMetrics writes every series in the OpenMetrics text format.
func RenderOpenMetrics(series []registry.Series) []byte {
	return render(series, true)
}
