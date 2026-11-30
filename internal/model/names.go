// Package model holds the value types and naming rules shared by the ingest
// API, the registry and the exposition renderers.
package model

import (
	"errors"
	"fmt"
	"regexp"
)

// MaxLabelValueLen bounds the length, in bytes, of a single label value.
const MaxLabelValueLen = 4096

var (
	metricNamePattern = regexp.MustCompile(`^[a-zA-Z_:][a-zA-Z0-9_:.\-]*$`)
	labelNamePattern  = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
)

// Errors reported by the naming validators.
var (
	ErrInvalidMetricName = errors.New("invalid metric name")
	ErrInvalidLabelName  = errors.New("invalid label name")
	ErrInvalidLabelValue = errors.New("invalid label value")
)

// ValidateMetricName reports whether name may be used as the name of a series.
func ValidateMetricName(name string) error {
	if name == "" {
		return fmt.Errorf("%w: empty", ErrInvalidMetricName)
	}
	if !metricNamePattern.MatchString(name) {
		return fmt.Errorf("%w", ErrInvalidMetricName)
	}
	return nil
}

// ValidateLabelName reports whether name may be used as a label name on a
// series submitted by a tenant.
func ValidateLabelName(name string) error {
	if name == "" {
		return fmt.Errorf("%w: empty", ErrInvalidLabelName)
	}
	if !labelNamePattern.MatchString(name) {
		return fmt.Errorf("%w", ErrInvalidLabelName)
	}
	return nil
}

// ValidateLabelValue reports whether value may be stored as a label value.
func ValidateLabelValue(value string) error {
	if len(value) > MaxLabelValueLen {
		return fmt.Errorf("%w: %d bytes exceeds %d", ErrInvalidLabelValue, len(value), MaxLabelValueLen)
	}
	return nil
}
