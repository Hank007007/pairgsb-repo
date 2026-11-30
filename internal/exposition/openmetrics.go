package exposition

import (
	"fmt"
	"strings"

	"exposieve/internal/model"
	"exposieve/internal/registry"
)

// RenderOpenMetrics writes every series in the OpenMetrics text format.
func RenderOpenMetrics(series []registry.Series) []byte {
	var b strings.Builder
	for _, s := range series {
		name := s.Name
		if s.Type == model.TypeCounter {
			name = name + "_total"
		}
		if s.Help != "" {
			b.WriteString("# HELP ")
			b.WriteString(name)
			b.WriteString(" ")
			b.WriteString(escapeHelp(s.Help))
			b.WriteString("\n")
		}
		b.WriteString("# TYPE ")
		b.WriteString(name)
		b.WriteString(" ")
		b.WriteString(s.Type)
		b.WriteString("\n")

		pairs := make([]string, 0, len(s.Labels))
		for _, l := range s.Labels {
			pairs = append(pairs, fmt.Sprintf(`%s="%s"`, l.Name, l.Value))
		}
		b.WriteString(fmt.Sprintf("%s{%s} %v\n", name, strings.Join(pairs, ","), s.Value))
	}
	return []byte(b.String())
}
