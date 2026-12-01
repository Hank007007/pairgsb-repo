package policy

import "testing"

func TestAllowsSegmentAndWildcardRules(t *testing.T) {
	cases := []struct {
		name      string
		granted   []string
		wildcards []string
		needed    []string
		want      bool
	}{
		{"exact match", []string{"read:orders"}, nil, []string{"read:orders"}, true},
		{"no implicit prefix", []string{"read:orders"}, nil, []string{"read:orders:admin"}, false},
		{"single segment is not a prefix", []string{"read"}, nil, []string{"read:orders"}, false},
		{"unregistered wildcard is inert", []string{"read:orders:*"}, nil, []string{"read:orders:admin"}, false},
		{"unregistered wildcard does not cover base", []string{"read:orders:*"}, nil, []string{"read:orders"}, false},
		{"registered wildcard covers nested", []string{"read:orders:*"}, []string{"read:orders:*"}, []string{"read:orders:admin"}, true},
		{"registered wildcard covers base", []string{"read:orders:*"}, []string{"read:orders:*"}, []string{"read:orders"}, true},
		{"registered wildcard still segment bound", []string{"read:orders:*"}, []string{"read:orders:*"}, []string{"write:orders"}, false},
		{"needed set is closed", []string{"read:orders"}, nil, []string{"read:orders", "write:orders"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Allows(tc.granted, tc.wildcards, tc.needed); got != tc.want {
				t.Fatalf("Allows(%v, %v, %v) = %v, want %v", tc.granted, tc.wildcards, tc.needed, got, tc.want)
			}
		})
	}
}
