package report

import (
	"encoding/json"
	"fmt"

	"secretgrate/internal/detector"
)

// Finding is one scan result destined for a report.
type Finding struct {
	File       string
	DetectorID string
	RuleName   string
	Start      int
	End        int
	Line       int
	Column     int
	EndLine    int
	EndColumn  int
	Masked     string
	Entropy    float64
}

// normalizeSpan translates an original byte offset into the coordinate space
// of the displayed (masked) text.
//
// The caller passes the ordered list of masked spans and the offset to map.
// Because masking replaces a span with text of a different length, everything
// after a span shifts by the accumulated delta of the spans that end before
// it. Positions inside a span collapse to the start of that span's mask.
func normalizeSpan(entries []Redacted, offset int) int {
	delta := 0
	for _, e := range entries {
		if offset >= e.End {
			delta += len(e.Masked) - (e.End - e.Start)
			continue
		}
		if offset > e.Start {
			return e.Start + delta
		}
		break
	}
	return offset + delta
}

// NormalizeLineCol maps a finding's original line/column to the coordinate
// space of the masked display text. Lines are unchanged by masking because
// masks never contain newlines; only the column may shift.
func NormalizeLineCol(f Finding, entries []Redacted, text string) (int, int) {
	offset := offsetOfLineCol(text, f.Line, f.Column)
	mapped := normalizeSpan(entries, offset)
	line, col := lineColOf(text, mapped)
	return line, col
}

// offsetOfLineCol converts 1-based line/column back to a byte offset.
func offsetOfLineCol(text string, line, col int) int {
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	curLine, idx := 1, 0
	for i := 0; i < len(text); i++ {
		if curLine == line {
			idx = i
			break
		}
		if text[i] == '\n' {
			curLine++
		}
	}
	if curLine != line {
		return len(text)
	}
	off := idx + col - 1
	if off > len(text) {
		return len(text)
	}
	return off
}

// lineColOf is the inverse of offsetOfLineCol.
func lineColOf(text string, offset int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(text) {
		offset = len(text)
	}
	line, col := 1, 1
	for i := 0; i < offset; i++ {
		if text[i] == '\n' {
			line++
			col = 1
			continue
		}
		col++
	}
	return line, col
}

// sarifLog is the subset of the SARIF 2.1.0 schema this tool emits.
type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool      sarifTool     `json:"tool"`
	Results   []sarifResult `json:"results"`
	Artifacts []artifact    `json:"artifacts"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	InformationURI string      `json:"informationUri,omitempty"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	ShortDescription msg        `json:"shortDescription"`
	DefaultConfig    ruleConfig `json:"defaultConfiguration"`
}

type ruleConfig struct {
	Level string `json:"level"`
}

type msg struct {
	Text string `json:"text"`
}

type artifact struct {
	Location artifactLocation `json:"location"`
}

type artifactLocation struct {
	URI string `json:"uri"`
}

type sarifResult struct {
	RuleID     string           `json:"ruleId"`
	Level      string           `json:"level"`
	Message    msg              `json:"message"`
	Locations  []resultLocation `json:"locations"`
	Properties resultProps      `json:"properties,omitempty"`
}

type resultLocation struct {
	PhysicalLocation physicalLocation `json:"physicalLocation"`
}

type physicalLocation struct {
	ArtifactLocation artifactLocation `json:"artifactLocation"`
	Region           region           `json:"region"`
}

type region struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn"`
	EndLine     int `json:"endLine"`
	EndColumn   int `json:"endColumn"`
}

type resultProps struct {
	DetectorID string  `json:"detectorId,omitempty"`
	Entropy    float64 `json:"entropy,omitempty"`
}

// BuildSARIF assembles a SARIF document from findings. Rule metadata is
// derived from the first finding seen for each rule identifier. Each result
// is located against the original source using the finding's own line and
// column.
func BuildSARIF(findings []Finding, toolName string) ([]byte, error) {
	if toolName == "" {
		toolName = "secretgrate"
	}
	rules := make([]sarifRule, 0)
	seen := make(map[string]bool)
	results := make([]sarifResult, 0, len(findings))
	artifacts := make([]artifact, 0)
	seenArtifact := make(map[string]bool)

	for _, f := range findings {
		if !seen[f.DetectorID] {
			seen[f.DetectorID] = true
			rules = append(rules, sarifRule{
				ID:               f.DetectorID,
				Name:             ruleNameFor(f),
				ShortDescription: msg{Text: f.RuleName},
				DefaultConfig:    ruleConfig{Level: "error"},
			})
		}
		if !seenArtifact[f.File] {
			seenArtifact[f.File] = true
			artifacts = append(artifacts, artifact{Location: artifactLocation{URI: slash(f.File)}})
		}
		results = append(results, sarifResult{
			RuleID:  f.DetectorID,
			Level:   "error",
			Message: msg{Text: fmt.Sprintf("Potential secret detected: %s", f.Masked)},
			Locations: []resultLocation{{
				PhysicalLocation: physicalLocation{
					ArtifactLocation: artifactLocation{URI: slash(f.File)},
					Region: region{
						StartLine:   f.Line,
						StartColumn: f.Column,
						EndLine:     f.EndLine,
						EndColumn:   f.EndColumn,
					},
				},
			}},
			Properties: resultProps{DetectorID: f.DetectorID, Entropy: f.Entropy},
		})
	}

	log := sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{{
			Tool: sarifTool{Driver: sarifDriver{
				Name:           toolName,
				InformationURI: "https://example.invalid/secretgrate",
				Rules:          rules,
			}},
			Results:   results,
			Artifacts: artifacts,
		}},
	}
	return json.MarshalIndent(log, "", "  ")
}

func ruleNameFor(f Finding) string {
	if f.RuleName != "" {
		return f.RuleName
	}
	return f.DetectorID
}

func slash(p string) string {
	b := []byte(p)
	for i := range b {
		if b[i] == '\\' {
			b[i] = '/'
		}
	}
	return string(b)
}

// FindingsFromSecrets converts detector output plus a LineIndex into report
// findings.
func FindingsFromSecrets(file string, data []byte, lines detector.LineIndex, secrets []detector.Secret, masked []Redacted) []Finding {
	out := make([]Finding, 0, len(secrets))
	for i, s := range secrets {
		displayStart := s.Start
		displayEnd := s.End
		if len(masked) > 0 {
			displayStart = normalizeSpan(masked, s.Start)
			displayEnd = normalizeSpan(masked, s.End)
		}
		line, col := lineColOf(string(data), displayStart)
		endLine, endCol := lineColOf(string(data), displayEnd)
		m := ""
		if i < len(masked) {
			m = masked[i].Masked
		}
		out = append(out, Finding{
			File:       file,
			DetectorID: s.DetectorID,
			RuleName:   s.RuleName,
			Start:      s.Start,
			End:        s.End,
			Line:       line,
			Column:     col,
			EndLine:    endLine,
			EndColumn:  endCol,
			Masked:     m,
			Entropy:    s.Entropy,
		})
	}
	return out
}
