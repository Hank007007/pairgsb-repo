package scan

import (
	"sort"

	"secretgrate/internal/baseline"
	"secretgrate/internal/detector"
	"secretgrate/internal/report"
)

// EngineOptions bundles everything the pipeline needs.
type EngineOptions struct {
	Walk     Options
	Entropy  detector.EntropyConfig
	Allow    *detector.Allowlist
	Baseline *baseline.Baseline
	Rules    []detector.Rule
}

// FileResult is the outcome of scanning one file.
type FileResult struct {
	File     FileRef
	Secrets  []detector.Secret
	Findings []report.Finding
	// Display is the masked rendering of the file content.
	Display string
	// Text is the original content.
	Text string
}

// Engine wires detectors, suppression and reporting together.
type Engine struct {
	opts EngineOptions
}

// NewEngine builds an engine with the supplied options.
func NewEngine(opts EngineOptions) *Engine {
	return &Engine{opts: opts}
}

// ScanTree walks opts.Walk.Root, reads each candidate file and returns one
// result per scanned file.
func (e *Engine) ScanTree() ([]FileResult, error) {
	refs, err := Walk(e.opts.Walk)
	if err != nil {
		return nil, err
	}
	contents, err := Run(refs, e.opts.Walk)
	if err != nil {
		return nil, err
	}
	regexDet := detector.NewRegexDetector(e.opts.Rules...)
	entDet := detector.NewEntropyDetector(e.opts.Entropy)

	results := make([]FileResult, 0, len(contents))
	for _, c := range contents {
		lines := detector.NewLineIndex(c.Data)
		found := make([]detector.Secret, 0)
		found = append(found, regexDet.Scan(c.Data, lines)...)
		found = append(found, entDet.Scan(c.Data, lines)...)
		found = detector.Resolve(found)
		found = e.opts.Allow.Filter(found)
		found = e.suppressBaseline(c.File.Path, found)

		text := string(c.Data)
		display, masked := report.Redact(text, found)
		findings := report.FindingsFromSecrets(c.File.Path, c.Data, lines, found, masked)

		results = append(results, FileResult{
			File:     c.File,
			Secrets:  found,
			Findings: findings,
			Display:  display,
			Text:     text,
		})
	}
	return results, nil
}

func (e *Engine) suppressBaseline(file string, secrets []detector.Secret) []detector.Secret {
	if e.opts.Baseline == nil {
		return secrets
	}
	out := make([]detector.Secret, 0, len(secrets))
	for _, s := range secrets {
		if e.opts.Baseline.Suppressed(baseline.Finding{
			File:       file,
			DetectorID: s.DetectorID,
			RuleName:   s.RuleName,
			Value:      s.Match,
		}) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// AllFindings flattens the per-file findings.
func AllFindings(results []FileResult) []report.Finding {
	var out []report.Finding
	for _, r := range results {
		out = append(out, r.Findings...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Start < out[j].Start
	})
	return out
}
