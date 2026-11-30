// Package exposition renders the registry contents in the exposition formats
// understood by Prometheus.
package exposition

import (
	"fmt"
	"math"
	"strings"

	"exposieve/internal/registry"
)

// RenderText writes every series in the Prometheus text exposition format
// 0.0.4.
func RenderText(series []registry.Series) []byte {
	var b strings.Builder
	for _, s := range series {
		if s.Help != "" {
			b.WriteString("# HELP ")
			b.WriteString(s.Name)
			b.WriteString(" ")
			b.WriteString(s.Help)
			b.WriteString("\n")
		}
		b.WriteString("# TYPE ")
		b.WriteString(s.Name)
		b.WriteString(" ")
		b.WriteString(s.Type)
		b.WriteString("\n")

		pairs := make([]string, 0, len(s.Labels))
		for _, l := range s.Labels {
			pairs = append(pairs, fmt.Sprintf(`%s="%s"`, l.Name, l.Value))
		}
		b.WriteString(fmt.Sprintf("%s{%s} %s\n", s.Name, strings.Join(pairs, ","), textValue(s.Value)))
	}
	return []byte(b.String())
}

// textValue renders the numeric part of a text format sample line.
func textValue(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "Inf"
	case math.IsInf(v, -1):
		return "-Inf"
	}
	return fmt.Sprintf("%v", v)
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
