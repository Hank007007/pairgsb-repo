// Package model holds the value types and naming rules shared by the ingest
// API, the registry and the exposition renderers.
package model

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

// MaxLabelValueLen bounds the length, in bytes, of a single label value.
const MaxLabelValueLen = 4096

var (
	metricNamePattern = regexp.MustCompile(`^[a-zA-Z_:][a-zA-Z0-9_:]*$`)
	labelNamePattern  = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
)

// TenantLabel is the label name every stored sample carries. Its value is the
// tenant the sample was pushed for.
const TenantLabel = "tenant"

// Errors reported by the naming validators.
var (
	ErrInvalidMetricName     = errors.New("invalid metric name")
	ErrInvalidLabelName      = errors.New("invalid label name")
	ErrInvalidLabelValue     = errors.New("invalid label value")
	ErrInvalidTimestamp      = errors.New("invalid timestamp: millisecond Unix time required")
	ErrDuplicateLabel        = errors.New("duplicate label name")
	ErrTenantLabelNotAllowed = errors.New("tenant label is assigned by the gateway")
)

// ValidateMetricName reports whether name may be used as the name of a series.
func ValidateMetricName(name string) error {
	if name == "" {
		return fmt.Errorf("%w: empty", ErrInvalidMetricName)
	}
	if !utf8.ValidString(name) {
		return ErrInvalidMetricName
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
	if !utf8.ValidString(name) {
		return ErrInvalidLabelName
	}
	if !labelNamePattern.MatchString(name) {
		return fmt.Errorf("%w", ErrInvalidLabelName)
	}
	// Names with a double-underscore prefix are reserved by the scraping and
	// storage layers (e.g. __name__, __address__) and must not be pushed.
	if len(name) >= 2 && name[0] == '_' && name[1] == '_' {
		return ErrInvalidLabelName
	}
	return nil
}

// ValidateLabelValue reports whether value may be stored as a label value.
func ValidateLabelValue(value string) error {
	if !utf8.ValidString(value) {
		return ErrInvalidLabelValue
	}
	if len(value) > MaxLabelValueLen {
		return fmt.Errorf("%w: %d bytes exceeds %d", ErrInvalidLabelValue, len(value), MaxLabelValueLen)
	}
	return nil
}

// MinTimestamp is the smallest accepted millisecond timestamp. A 10-digit
// (second granularity) timestamp is below this threshold and rejected.
const MinTimestamp int64 = 1_000_000_000_000

// ValidateTimestamp reports whether ts is a legal millisecond Unix timestamp.
// A zero timestamp means "not supplied" and is filled in by the receiver.
func ValidateTimestamp(ts int64) error {
	if ts != 0 && ts < MinTimestamp {
		return ErrInvalidTimestamp
	}
	return nil
}

// ValidateSample runs every field-level check applied to one pushed sample.
// Caller-supplied tenant labels are rejected here; the registry stamps the
// authoritative tenant label itself.
func ValidateSample(s Sample) error {
	if err := ValidateMetricName(s.Name); err != nil {
		return err
	}
	if err := ValidateTimestamp(s.Timestamp); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(s.Labels))
	for _, l := range s.Labels {
		if l.Name == TenantLabel {
			return ErrTenantLabelNotAllowed
		}
		if err := ValidateLabelName(l.Name); err != nil {
			return err
		}
		if err := ValidateLabelValue(l.Value); err != nil {
			return err
		}
		if _, dup := seen[l.Name]; dup {
			return ErrDuplicateLabel
		}
		seen[l.Name] = struct{}{}
	}
	return nil
}
