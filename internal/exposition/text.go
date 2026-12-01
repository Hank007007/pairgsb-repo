// Package exposition renders the registry contents in the exposition formats
// understood by Prometheus.
package exposition

import (
	"strings"

	"exposieve/internal/registry"
)

// RenderText writes every series in the Prometheus text exposition format
// 0.0.4.
func RenderText(series []registry.Series) []byte {
	return render(series, false)
}

// escapeLabelValue renders a label value so that it stays inside its quoted
// position on a sample line.
func escapeLabelValue(v string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"\n", `\n`,
	)
	return replacer.Replace(v)
}

// escapeHelp renders the text of a HELP comment so that it stays on one line.
func escapeHelp(h string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		"\n", `\n`,
	)
	return replacer.Replace(h)
}
