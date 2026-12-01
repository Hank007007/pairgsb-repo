package exposition

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"exposieve/internal/model"
	"exposieve/internal/registry"
)

// render writes every series deterministically. Series are ordered by series
// key; within a sample line labels are ordered by name; HELP/TYPE metadata is
// emitted at most once per metric name, immediately before its first sample.
// openMetrics switches on the OpenMetrics-only rules: a counter name suffixed
// with _total and a trailing # EOF marker.
func render(series []registry.Series, openMetrics bool) []byte {
	ordered := make([]registry.Series, len(series))
	copy(ordered, series)
	sort.SliceStable(ordered, func(i, j int) bool {
		return seriesKey(ordered[i]) < seriesKey(ordered[j])
	})

	var b strings.Builder
	emitted := make(map[string]bool, len(ordered))
	for _, s := range ordered {
		name := s.Name
		typ := metricType(s)
		if openMetrics && typ == model.TypeCounter && !strings.HasSuffix(name, "_total") {
			name += "_total"
		}

		if !emitted[name] {
			emitted[name] = true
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
			b.WriteString(typ)
			b.WriteString("\n")
		}

		labels := model.SortLabels(s.Labels)
		b.WriteString(name)
		if len(labels) > 0 {
			pairs := make([]string, 0, len(labels))
			for _, l := range labels {
				pairs = append(pairs, fmt.Sprintf(`%s="%s"`, l.Name, escapeLabelValue(l.Value)))
			}
			b.WriteString("{")
			b.WriteString(strings.Join(pairs, ","))
			b.WriteString("}")
		}
		b.WriteString(" ")
		b.WriteString(formatValue(s.Value))
		b.WriteString("\n")
	}

	if openMetrics {
		b.WriteString("# EOF\n")
	}
	return []byte(b.String())
}

func metricType(s registry.Series) string {
	if s.Type == "" {
		return model.TypeUntyped
	}
	return s.Type
}

func seriesKey(s registry.Series) string {
	if s.Key != "" {
		return s.Key
	}
	return model.SeriesKey(s.Name, s.Labels)
}

// formatValue renders the numeric part of a sample line. NaN and the
// infinities use identical spellings in both exposition formats.
func formatValue(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "+Inf"
	case math.IsInf(v, -1):
		return "-Inf"
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}
