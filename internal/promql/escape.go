package promql

import (
	"fmt"
	"regexp"
	"strings"
)

// metricNameGrammar is the metric name grammar from docs/selector-spec.md
// §2.4.
const metricNameGrammar = `[a-zA-Z_:][a-zA-Z0-9_:]*`

var metricNamePattern = regexp.MustCompile(`^` + metricNameGrammar + `$`)

// escapeLabelValue renders a raw label filter value as the contents of a
// double-quoted PromQL string literal. The replacements are applied in the
// order fixed by docs/selector-spec.md §2.2: backslash first so the
// backslashes introduced by the later replacements are never doubled again.
// Applying the matching unescaping rules to the quoted result recovers the
// original value exactly.
func escapeLabelValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, "\r", `\r`)
	value = strings.ReplaceAll(value, "\t", `\t`)
	return value
}

// validateMetricName rejects names outside the grammar in
// docs/selector-spec.md §2.4 before anything is rendered.
func validateMetricName(name string) error {
	if !metricNamePattern.MatchString(name) {
		return fmt.Errorf("invalid metric name %q: must match %s", name, metricNameGrammar)
	}
	return nil
}

// escapeMetricName prepares a metric name for placement in front of a
// selector's opening brace. The name has already passed validateMetricName, so
// the validated name is copied verbatim.
func escapeMetricName(name string) string {
	return name
}
