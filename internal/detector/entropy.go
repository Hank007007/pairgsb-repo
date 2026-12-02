package detector

import (
	"encoding/base64"
	"math"
	"regexp"
	"strings"
)

// EntropyConfig controls the high-entropy candidate rule.
type EntropyConfig struct {
	// MinLength is the shortest candidate, in characters, that may be tested.
	MinLength int
	// Threshold is the minimum entropy, in bits per character, required to
	// report a candidate.
	Threshold float64
	// Prefixes are well-known credential prefixes that carry no information
	// about the random portion of a candidate.
	Prefixes []string
}

// DefaultEntropyConfig returns the values described in the design note.
func DefaultEntropyConfig() EntropyConfig {
	return EntropyConfig{
		MinLength: 16,
		Threshold: 3.5,
		Prefixes:  []string{"AKIA", "ASIA", "xoxb", "xoxp", "ghp_"},
	}
}

var base64Candidate = regexp.MustCompile(`[A-Za-z0-9+/_-]+={0,2}`)

// ShannonBits reports the Shannon entropy of data in bits per byte.
//
// The value is normalized per byte so that candidates of different lengths
// can be compared against a single threshold. An empty input scores zero.
func ShannonBits(data []byte) float64 {
	if len(data) == 0 {
		return 0
	}
	var freq [256]int
	for _, b := range data {
		freq[b]++
	}
	total := float64(len(data))
	var h float64
	for _, n := range freq {
		if n == 0 {
			continue
		}
		p := float64(n) / total
		h -= p * math.Log2(p)
	}
	return h
}

// entropyCandidate describes one substring considered by the entropy rule.
type entropyCandidate struct {
	start int
	end   int
	text  string
}

// candidates extracts base64-like runs from the buffer that are long enough to
// be worth scoring.
//
// A run of alphanumerics shorter than 24 characters is only treated as a
// candidate when it also contains a base64 symbol; this keeps short
// identifier-shaped tokens out of the heuristic.
func candidates(data []byte, cfg EntropyConfig, _ LineIndex) []entropyCandidate {
	var out []entropyCandidate
	for _, loc := range base64Candidate.FindAllIndex(data, -1) {
		start, end := loc[0], loc[1]
		n := end - start
		if n < cfg.MinLength {
			continue
		}
		run := data[start:end]
		if n < 24 && !hasBase64Symbol(run) {
			continue
		}
		out = append(out, entropyCandidate{
			start: start,
			end:   end,
			text:  string(run),
		})
	}
	return out
}

// hasBase64Symbol reports whether the run contains a character that is not a
// plain letter or digit.
func hasBase64Symbol(run []byte) bool {
	for _, b := range run {
		if !((b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')) {
			return true
		}
	}
	return false
}

// EntropyDetector flags substrings whose information density suggests a
// randomly generated credential.
type EntropyDetector struct {
	cfg EntropyConfig
}

// NewEntropyDetector builds an entropy detector, filling defaults for any
// unset numeric field.
func NewEntropyDetector(cfg EntropyConfig) *EntropyDetector {
	if cfg.MinLength <= 0 {
		cfg.MinLength = DefaultEntropyConfig().MinLength
	}
	if cfg.Threshold <= 0 {
		cfg.Threshold = DefaultEntropyConfig().Threshold
	}
	if len(cfg.Prefixes) == 0 {
		cfg.Prefixes = DefaultEntropyConfig().Prefixes
	}
	return &EntropyDetector{cfg: cfg}
}

// ID returns the detector identifier.
func (d *EntropyDetector) ID() string { return "high-entropy" }

// Config returns the effective configuration.
func (d *EntropyDetector) Config() EntropyConfig { return d.cfg }

// Scan scores each base64-like run and reports those above the threshold.
func (d *EntropyDetector) Scan(data []byte, lines LineIndex) []Secret {
	var out []Secret
	for _, c := range candidates(data, d.cfg, lines) {
		decoded, ok := decodeEntropyInput(c.text, d.cfg.Prefixes)
		if !ok {
			continue
		}
		score := ShannonBits(decoded)
		if score < d.cfg.Threshold {
			continue
		}
		out = append(out, Secret{
			DetectorID: d.ID(),
			RuleName:   "High Entropy String",
			Start:      c.start,
			End:        c.end,
			Match:      c.text,
			Entropy:    score,
		})
	}
	return out
}

// decodeEntropyInput strips a known credential prefix from the candidate and
// base64-decodes the remainder. Entropy is measured over the decoded bytes,
// not over the base64 text itself, so a 64-symbol alphabet cannot make a
// genuinely random value look less random than it is.
func decodeEntropyInput(text string, prefixes []string) ([]byte, bool) {
	rest := text
	best := ""
	for _, p := range prefixes {
		if p == "" {
			continue
		}
		if strings.HasPrefix(rest, p) && len(p) > len(best) {
			best = p
		}
	}
	if best != "" {
		rest = rest[len(best):]
	}
	return decodeBase64(rest)
}

// decodeBase64 accepts the standard, URL-safe, padded and unpadded base64
// forms used by credentials. It returns false when the remainder is not valid
// base64; invalid candidates must not produce entropy findings.
func decodeBase64(s string) ([]byte, bool) {
	if s == "" {
		return nil, false
	}
	candidates := []string{s}
	if normalized := strings.NewReplacer("-", "+", "_", "/").Replace(s); normalized != s {
		candidates = append(candidates, normalized)
	}
	for _, c := range candidates {
		if b, err := base64.StdEncoding.DecodeString(c); err == nil {
			return b, true
		}
		if b, err := base64.RawStdEncoding.DecodeString(c); err == nil {
			return b, true
		}
	}
	return nil, false
}
