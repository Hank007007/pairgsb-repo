package tok

import "strings"

var namedRefs = map[string]string{
	"amp":  "&",
	"apos": "'",
	"gt":   ">",
	"lt":   "<",
	"nbsp": " ",
	"quot": "\"",
}

const replacementChar = "�"

// decodeText resolves character references in a text run. A reference that
// does not name a known character is left in place.
func decodeText(s string) string {
	if !strings.ContainsRune(s, '&') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}
		if n, out, ok := DecodeReference(s[i:]); ok {
			b.WriteString(out)
			i += n
			continue
		}
		b.WriteByte('&')
		i++
	}
	return b.String()
}

// DecodeReference matches a character reference at the start of s. It returns
// the number of source bytes consumed and the text the reference denotes.
func DecodeReference(s string) (int, string, bool) {
	if len(s) < 2 || s[0] != '&' {
		return 0, "", false
	}
	if s[1] == '#' {
		return matchNumericReference(s)
	}
	end := 1
	for end < len(s) && isASCIIAlnum(s[end]) {
		end++
	}
	if end >= len(s) || s[end] != ';' {
		return 0, "", false
	}
	out, ok := namedRefs[s[1:end]]
	if !ok {
		return 0, "", false
	}
	return end + 1, out, true
}

func matchNumericReference(s string) (int, string, bool) {
	i := 2
	base := 10
	if i < len(s) && (s[i] == 'x' || s[i] == 'X') {
		base = 16
		i++
	}
	start := i
	var value rune
	for i < len(s) {
		d, ok := digitValue(s[i], base)
		if !ok {
			break
		}
		if value <= 0x10FFFF {
			value = value*rune(base) + rune(d)
		}
		i++
	}
	if i == start {
		return 0, "", false
	}
	if i < len(s) && s[i] == ';' {
		i++
	}
	if value == 0 || value > 0x10FFFF || (value >= 0xD800 && value <= 0xDFFF) {
		return i, replacementChar, true
	}
	return i, string(value), true
}

func digitValue(c byte, base int) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case base == 16 && c >= 'a' && c <= 'f':
		return int(c-'a') + 10, true
	case base == 16 && c >= 'A' && c <= 'F':
		return int(c-'A') + 10, true
	}
	return 0, false
}

func isASCIIAlpha(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isASCIIAlnum(c byte) bool {
	return isASCIIAlpha(c) || c >= '0' && c <= '9'
}

func isASCIISpace(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '\f':
		return true
	}
	return false
}
