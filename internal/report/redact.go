package report

import (
	"strings"

	"secretgrate/internal/detector"
)

// Mask is the fixed placeholder appended after a secret's leading bytes.
const Mask = "****"

// Redacted pairs a finding with the text that should replace it in displayed
// output. Start and End are byte offsets into the original buffer.
type Redacted struct {
	DetectorID string
	RuleName   string
	Start      int
	End        int
	Masked     string
}

// Redact replaces every span in secrets and returns the resulting text
// together with one entry per rewritten span.
//
// The first four bytes of a span are preserved so that a reader can tell which
// kind of credential matched; the remainder is replaced with Mask. Spans are
// rewritten in the order given, each at its recorded offset.
func Redact(text string, secrets []detector.Secret) (string, []Redacted) {
	out := text
	entries := make([]Redacted, 0, len(secrets))
	for _, s := range secrets {
		if s.Start < 0 || s.Start >= s.End {
			continue
		}
		if s.Start >= len(out) {
			continue
		}
		end := s.End
		if end > len(out) {
			end = len(out)
		}
		replacement := maskFor(s.Match)
		out = out[:s.Start] + replacement + out[end:]
		entries = append(entries, Redacted{
			DetectorID: s.DetectorID,
			RuleName:   s.RuleName,
			Start:      s.Start,
			End:        s.End,
			Masked:     replacement,
		})
	}
	return out, entries
}

// maskFor keeps up to four leading bytes of the matched text and replaces the
// remainder with Mask. Very short matches are fully masked.
func maskFor(match string) string {
	const keep = 4
	if len(match) <= keep {
		return Mask
	}
	return match[:keep] + Mask
}

// RedactText is the convenience form used by the CLI: it discards the span
// bookkeeping and returns only the rewritten buffer.
func RedactText(text string, secrets []detector.Secret) string {
	out, _ := Redact(text, secrets)
	return out
}

// DisplayLine renders one finding for terminal output. The location is
// expressed against the original buffer, so a finding on the sixth byte of a
// line reads the same whether or not earlier findings were masked.
func DisplayLine(path string, line, col int, rule string, masked string) string {
	var b strings.Builder
	b.WriteString(path)
	b.WriteString(":")
	b.WriteString(itoa(line))
	b.WriteString(":")
	b.WriteString(itoa(col))
	b.WriteString("  ")
	b.WriteString(rule)
	b.WriteString("  ")
	b.WriteString(masked)
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
