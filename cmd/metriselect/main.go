// Command metriselect renders a selector from a JSON request read on stdin and
// prints the resulting query plan.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"metriselect"
	"metriselect/internal/policy"
	"metriselect/internal/promql"
)

func defaultPolicy() *policy.Policy {
	return &policy.Policy{
		Version: "v1",
		MetricAllowlist: map[string]bool{
			"http_requests_total":           true,
			"http_request_duration_seconds": true,
			"node_cpu_seconds":              true,
		},
		LabelAllowlist: map[string]bool{
			"job":      true,
			"instance": true,
			"method":   true,
			"zone":     true,
			"le":       true,
		},
		RegexAllowlist: map[string]bool{
			"job":    true,
			"method": true,
		},
		MatcherLimit:      8,
		RegexByteLimit:    64,
		SelectorByteLimit: 256,
	}
}

func main() {
	file := flag.String("in", "", "path to a JSON request file (default: stdin)")
	flag.Parse()

	in := os.Stdin
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "metriselect: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}

	var req promql.Request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		fmt.Fprintf(os.Stderr, "metriselect: invalid request: %v\n", err)
		os.Exit(1)
	}

	engine := metriselect.New(defaultPolicy())
	plan, err := engine.Build(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metriselect: %v\n", err)
		os.Exit(2)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(plan); err != nil {
		fmt.Fprintf(os.Stderr, "metriselect: %v\n", err)
		os.Exit(1)
	}
}
