package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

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

// UnmarshalJSON decodes a sample. Value accepts a JSON number or the strings
// "NaN", "+Inf" and "-Inf"; everything else is rejected.
func (s *Sample) UnmarshalJSON(data []byte) error {
	type plain Sample
	var raw struct {
		plain
		Value json.RawMessage `json:"value"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("sample: trailing data after JSON object")
	}

	*s = Sample(raw.plain)
	if len(raw.Value) == 0 {
		return fmt.Errorf("sample: value is required")
	}
	value, err := parseSampleValue(raw.Value)
	if err != nil {
		return err
	}
	s.Value = value
	return nil
}

func parseSampleValue(data []byte) (float64, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return 0, err
		}
		switch text {
		case "NaN":
			return math.NaN(), nil
		case "+Inf":
			return math.Inf(1), nil
		case "-Inf":
			return math.Inf(-1), nil
		default:
			return 0, fmt.Errorf("sample: invalid string value %q", text)
		}
	}
	value, err := strconv.ParseFloat(string(trimmed), 64)
	if err != nil {
		return 0, fmt.Errorf("sample: value must be a number or NaN/+Inf/-Inf")
	}
	return value, nil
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
	labels = Canonicalize(labels)
	kv := make([]string, 0, len(labels))
	for _, l := range labels {
		kv = append(kv, strconv.Quote(l.Name)+"="+strconv.Quote(l.Value))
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
