package promql

import "strings"

// escapeLabelValue renders a raw label filter value as the contents of a
// double-quoted PromQL string literal.
func escapeLabelValue(value string) string {
	return strings.ReplaceAll(value, `"`, `\"`)
}

// escapeMetricName prepares a metric name for placement in front of a
// selector's opening brace.
func escapeMetricName(name string) string {
	return name
}
