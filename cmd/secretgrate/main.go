// Command secretgrate scans a working tree for credentials and emits either
// human-readable findings or a SARIF document.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"secretgrate/internal/baseline"
	"secretgrate/internal/config"
	"secretgrate/internal/detector"
	"secretgrate/internal/report"
	"secretgrate/internal/scan"
)

func main() {
	flag.Parse()
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "secretgrate:", err)
		os.Exit(2)
	}
}

var (
	root          = flag.String("root", ".", "directory to scan")
	configPath    = flag.String("config", "", "path to the JSON configuration file")
	baselinePath  = flag.String("baseline", "", "path to a baseline file")
	writeBaseline = flag.Bool("write-baseline", false, "record current findings in the baseline file")
	format        = flag.String("format", "text", "output format: text or sarif")
	outPath       = flag.String("out", "", "write the report to this file instead of stdout")
)

func run() error {
	if *format != "text" && *format != "sarif" {
		return fmt.Errorf("unknown format %q (want text or sarif)", *format)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	opts := scan.DefaultOptions(*root)
	opts.Exclude = append(opts.Exclude, cfg.Exclude...)
	if cfg.MaxFileBytes > 0 {
		opts.MaxBytes = cfg.MaxFileBytes
	}

	entCfg := detector.DefaultEntropyConfig()
	if cfg.Entropy.MinLength > 0 {
		entCfg.MinLength = cfg.Entropy.MinLength
	}
	if cfg.Entropy.Threshold > 0 {
		entCfg.Threshold = cfg.Entropy.Threshold
	}
	if len(cfg.Entropy.Prefixes) > 0 {
		entCfg.Prefixes = cfg.Entropy.Prefixes
	}

	basePath := *baselinePath
	if basePath == "" && cfg.Baseline != "" {
		basePath = cfg.Baseline
		if !filepath.IsAbs(basePath) {
			basePath = filepath.Join(*root, basePath)
		}
	}
	base, err := baseline.Load(basePath)
	if err != nil {
		return fmt.Errorf("load baseline: %w", err)
	}

	// The scanner's own control files contain digests and reports, not user
	// credentials. Do not re-scan them when they live under the scan root.
	for _, p := range []string{*configPath, basePath, *outPath} {
		if p != "" {
			opts.Exclude = appendExcludeForPath(opts.Exclude, *root, p)
		}
	}

	engine := scan.NewEngine(scan.EngineOptions{
		Walk:     opts,
		Entropy:  entCfg,
		Allow:    detector.NewAllowlist(cfg.Allowlist),
		Baseline: base,
		Rules:    detector.DefaultRules(),
	})

	results, err := engine.ScanTree()
	if err != nil {
		return err
	}
	findings := scan.AllFindings(results)

	if *writeBaseline {
		if basePath == "" {
			return fmt.Errorf("-write-baseline requires -baseline or a config baseline path")
		}
		entryFindings := make([]baseline.Finding, 0, len(findings))
		byKey := make(map[string]string)
		for _, r := range results {
			for _, sec := range r.Secrets {
				key := r.File.Path + "\x00" + sec.DetectorID + "\x00" + strconv.Itoa(sec.Start)
				byKey[key] = sec.Match
			}
		}
		for _, f := range findings {
			value, ok := byKey[f.File+"\x00"+f.DetectorID+"\x00"+strconv.Itoa(f.Start)]
			if !ok {
				continue
			}
			entryFindings = append(entryFindings, baseline.Finding{
				File:       f.File,
				DetectorID: f.DetectorID,
				RuleName:   f.RuleName,
				Value:      value,
			})
		}
		base.Add(entryFindings)
		if err := baseline.Save(basePath, base); err != nil {
			return fmt.Errorf("save baseline: %w", err)
		}
	}

	var payload []byte
	if *format == "sarif" {
		payload, err = report.BuildSARIF(findings, "secretgrate")
		if err != nil {
			return err
		}
		payload = append(payload, '\n')
	} else {
		payload = []byte(renderText(results, findings))
	}

	if *outPath != "" {
		if err := os.WriteFile(*outPath, payload, 0o644); err != nil {
			return err
		}
	} else if _, err := os.Stdout.Write(payload); err != nil {
		return err
	}

	if len(findings) > 0 {
		os.Exit(1)
	}
	return nil
}

// appendExcludeForPath adds the scan-root-relative path for p to excludes when
// p is located inside the scan root.
func appendExcludeForPath(excludes []string, root, p string) []string {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return excludes
	}
	absPath, err := filepath.Abs(p)
	if err != nil {
		return excludes
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return excludes
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || strings.HasPrefix(rel, "../") || filepath.IsAbs(rel) {
		return excludes
	}
	return append(excludes, rel)
}

// renderText produces the terminal report: a line per finding followed by the
// masked source excerpts.
func renderText(results []scan.FileResult, findings []report.Finding) string {
	var b []byte
	for _, f := range findings {
		line := report.DisplayLine(f.File, f.Line, f.Column, f.RuleName, f.Masked)
		b = append(b, line...)
		b = append(b, '\n')
	}
	for _, r := range results {
		if len(r.Findings) == 0 {
			continue
		}
		b = append(b, '\n')
		b = append(b, "--- "...)
		b = append(b, r.File.Path...)
		b = append(b, " ---\n"...)
		b = append(b, r.Display...)
		if len(r.Display) > 0 && r.Display[len(r.Display)-1] != '\n' {
			b = append(b, '\n')
		}
	}
	return string(b)
}
