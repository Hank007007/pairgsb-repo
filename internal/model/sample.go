package model

import "strings"

// Metric type names understood by the renderers.
const (
	TypeCounter   = "counter"
	TypeGauge     = "gauge"
	TypeHistogram = "histogram"
	TypeSummary   = "summary"
	TypeUntyped   = "untyped"
)

// Sample is one measurement pushed by a tenant SDK.
type Sample struct {
	Name      string  `json:"name"`
	Type      string  `json:"type,omitempty"`
	Help      string  `json:"help,omitempty"`
	Labels    Labels  `json:"labels,omitempty"`
	Value     float64 `json:"value"`
	Timestamp int64   `json:"timestamp"`
}

// NormalizedType returns the metric type with defaults applied.
func (s Sample) NormalizedType() string {
	if s.Type == "" {
		return TypeUntyped
	}
	return s.Type
}

// SeriesKey builds the identifier used to tell samples apart inside a
// registry. Two samples with the same key describe the same series.
func SeriesKey(name string, labels Labels) string {
	kv := make([]string, 0, len(labels))
	for _, l := range labels {
		kv = append(kv, l.Name+"="+l.Value)
	}
	return name + "|" + strings.Join(kv, ",")
}

// Clone returns a deep copy of the sample.
func (s Sample) Clone() Sample {
	cp := s
	if s.Labels != nil {
		cp.Labels = make(Labels, len(s.Labels))
		copy(cp.Labels, s.Labels)
	}
	return cp
}
