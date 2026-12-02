package detector

import (
	"regexp"
	"strings"
)

// Rule describes a fixed-format credential pattern. Patterns are matched
// against the whole buffer; the first submatch group is the credential when
// the pattern defines one, otherwise the whole match is the credential.
type Rule struct {
	ID      string
	Name    string
	Pattern *regexp.Regexp
	// Group selects which submatch index to report. 0 means the whole match.
	Group int
	// TrimWhitespace shrinks the reported span to the trimmed value. It is
	// used by assignment-style rules whose capture may include padding.
	TrimWhitespace bool
}

func (r Rule) IDValue() string { return r.ID }

// RegexDetector applies one or more fixed-format rules.
type RegexDetector struct {
	rules []Rule
}

// NewRegexDetector builds a detector from a rule list. Rules with a nil
// pattern are skipped.
func NewRegexDetector(rules ...Rule) *RegexDetector {
	kept := make([]Rule, 0, len(rules))
	for _, r := range rules {
		if r.Pattern != nil {
			kept = append(kept, r)
		}
	}
	return &RegexDetector{rules: kept}
}

// ID returns the detector identifier.
func (d *RegexDetector) ID() string { return "regex" }

// Rules exposes the configured rules.
func (d *RegexDetector) Rules() []Rule { return d.rules }

// Scan applies every rule to the buffer and returns all matches. Matches are
// not deduplicated here; the pipeline is responsible for conflict handling.
func (d *RegexDetector) Scan(data []byte, _ LineIndex) []Secret {
	var out []Secret
	for _, r := range d.rules {
		for _, loc := range r.Pattern.FindAllSubmatchIndex(data, -1) {
			start, end := spanForGroup(loc, r.Group)
			if r.TrimWhitespace {
				start, end = trimSpan(data, start, end)
			}
			if start < 0 || end <= start {
				continue
			}
			out = append(out, Secret{
				DetectorID: r.ID,
				RuleName:   r.Name,
				Start:      start,
				End:        end,
				Match:      string(data[start:end]),
			})
		}
	}
	return out
}

// trimSpan removes surrounding whitespace from a byte span and returns the
// adjusted offsets.
func trimSpan(data []byte, start, end int) (int, int) {
	if start < 0 || end > len(data) || start >= end {
		return -1, -1
	}
	raw := data[start:end]
	trimmed := bytesTrimSpace(raw)
	if len(trimmed) == 0 {
		return -1, -1
	}
	off := strings.Index(string(raw), string(trimmed))
	if off < 0 {
		return start, end
	}
	return start + off, start + off + len(trimmed)
}

// bytesTrimSpace trims Unicode whitespace at both ends of a byte slice.
func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}

// spanForGroup picks the byte range for group g from a FindAllSubmatchIndex
// result. Index 0 holds the whole match; subsequent pairs hold groups.
func spanForGroup(loc []int, g int) (int, int) {
	i := g * 2
	if i+1 >= len(loc) {
		return -1, -1
	}
	return loc[i], loc[i+1]
}

// DefaultRules is the fixed-format rule set that ships with the scanner.
//
// The private-key rule matches only the armor header, which is stable across
// PEM/PKCS#8/OpenSSH exports. The Slack rule covers the token families that
// begin with xox. AWS access-key IDs are the classic AKIA/ASIA prefixes
// followed by sixteen upper-case alphanumerics.
func DefaultRules() []Rule {
	return []Rule{
		{
			ID:      "aws-access-key",
			Name:    "AWS Access Key ID",
			Pattern: regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`),
		},
		{
			ID:      "private-key",
			Name:    "Private Key Header",
			Pattern: regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH |PGP )?PRIVATE KEY-----`),
		},
		{
			ID:      "slack-token",
			Name:    "Slack Token",
			Pattern: regexp.MustCompile(`xox[baprs]-[0-9A-Za-z-]{10,72}`),
		},
		{
			ID:      "github-token",
			Name:    "GitHub Token",
			Pattern: regexp.MustCompile(`gh[pousr]_[0-9A-Za-z]{36,}`),
		},
		{
			ID:             "generic-credential",
			Name:           "Credential Assignment",
			Pattern:        regexp.MustCompile(`(?im)^[ \t]*(?:api[_-]?key|apikey|secret|token|password|passwd)[ \t]*[:=](.*)$`),
			Group:          1,
			TrimWhitespace: true,
		},
	}
}

// RuleByID returns the first rule whose ID matches, or false.
func RuleByID(rules []Rule, id string) (Rule, bool) {
	for _, r := range rules {
		if r.ID == id {
			return r, true
		}
	}
	return Rule{}, false
}

// IsWordChar reports whether c can be part of an identifier-like token. It is
// used by callers that need to reject matches embedded in longer tokens.
func IsWordChar(c byte) bool {
	return c == '_' ||
		(c >= '0' && c <= '9') ||
		(c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z')
}

// TrimCandidate normalizes a candidate credential for comparison purposes:
// surrounding whitespace is not part of the secret.
func TrimCandidate(s string) string {
	return strings.TrimSpace(s)
}
