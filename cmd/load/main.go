// Command load reads a ServiceManifest, runs admission and applies the
// environment overlays.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"yamlgrit/internal/decode"
	"yamlgrit/internal/overlay"
	"yamlgrit/internal/policy"
	"yamlgrit/internal/spec"
	"yamlgrit/internal/tree"
)

func main() {
	var overlays stringList
	manifest := flag.String("manifest", "", "path to the base ServiceManifest (required)")
	strict := flag.Bool("strict", false, "reject unknown manifest fields")
	asJSON := flag.Bool("json", false, "print the resulting WorkloadSpec as JSON")
	flag.Var(&overlays, "overlay", "path to an overlay manifest; may be repeated")
	flag.Parse()

	if *manifest == "" {
		fmt.Fprintln(os.Stderr, "yamlgrit: -manifest is required")
		flag.Usage()
		os.Exit(2)
	}

	result, err := run(*manifest, options{strictFields: *strict, overlays: overlays})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result.spec); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	fmt.Printf("workload %s/%s accepted (%d containers)\n",
		result.spec.Namespace, result.spec.Name, len(result.spec.Containers))
}

type options struct {
	strictFields bool
	overlays     []string
}

type result struct {
	manifest *tree.Node
	spec     *spec.WorkloadSpec
}

// run loads the base manifest, checks admission and applies the overlays.
func run(basePath string, opts options) (*result, error) {
	loader := decode.NewLoader(decode.LoaderOptions{}).WithStrictFields(opts.strictFields)

	base, err := loader.LoadFile(basePath)
	if err != nil {
		return nil, fmt.Errorf("yamlgrit: load base manifest: %w", err)
	}

	var overlays []*tree.Node
	for i, path := range opts.overlays {
		ov, err := loader.LoadFile(path)
		if err != nil {
			return nil, fmt.Errorf("yamlgrit: load overlay %d (%s): %w", i+1, path, err)
		}
		overlays = append(overlays, ov)
	}

	merged, err := overlay.ApplyOverlays(base, overlays)
	if err != nil {
		return nil, err
	}

	final, err := decode.DecodeSpec(merged)
	if err != nil {
		return nil, err
	}

	// Admission runs on the merged document, which is exactly what dispatch
	// receives (docs/admission-policy.md 7.1).
	if err := policy.Check(final); err != nil {
		return nil, err
	}

	return &result{manifest: merged, spec: final}, nil
}

type stringList []string

func (s *stringList) String() string { return fmt.Sprint([]string(*s)) }

func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}
