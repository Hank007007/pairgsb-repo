// Package arn parses resource ARNs and exposes their segments.
package arn

import (
	"fmt"
	"strings"
)

// ARN is a parsed resource ARN. Resource holds the sixth segment in full;
// slashes inside it are not separators.
type ARN struct {
	Raw       string
	Partition string
	Service   string
	Region    string
	Account   string
	Resource  string
}

// Parse splits raw into ARN segments. The first segment must be "arn".
// Fields that are not present in raw are returned empty.
func Parse(raw string) (ARN, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ARN{}, fmt.Errorf("arn: empty value")
	}
	fields := strings.Split(raw, ":")
	if fields[0] != "arn" {
		return ARN{}, fmt.Errorf("arn: %q does not start with \"arn\"", raw)
	}
	segment := func(i int) string {
		if i < len(fields) {
			return fields[i]
		}
		return ""
	}
	var resource string
	if len(fields) > 5 {
		resource = strings.Join(fields[5:], ":")
	}
	return ARN{
		Raw:       raw,
		Partition: segment(1),
		Service:   segment(2),
		Region:    segment(3),
		Account:   segment(4),
		Resource:  resource,
	}, nil
}

// ResourceParts validates that raw has the shape of a resource ARN and
// returns its segments.
func ResourceParts(raw string) (ARN, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ARN{}, fmt.Errorf("arn: empty value")
	}
	fields := strings.Split(raw, ":")
	if len(fields) != 6 {
		return ARN{}, fmt.Errorf("arn: %q has %d segments, want 6", raw, len(fields))
	}
	if fields[0] != "arn" {
		return ARN{}, fmt.Errorf("arn: %q does not start with \"arn\"", raw)
	}
	return ARN{
		Raw:       raw,
		Partition: fields[1],
		Service:   fields[2],
		Region:    fields[3],
		Account:   fields[4],
		Resource:  fields[5],
	}, nil
}
