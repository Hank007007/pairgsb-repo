// Package sanitize maps a token stream onto an allow-list of elements and
// attributes and renders the surviving tokens back to markup.
package sanitize

import (
	"strings"

	"toksieve/internal/tok"
)

// allowedTags maps each permitted element to the attributes permitted on it.
// The empty attribute set admits the element but no attributes.
var allowedTags = map[string]map[string]bool{
	"a":          {"href": true, "title": true},
	"b":          {},
	"blockquote": {},
	"br":         {},
	"code":       {},
	"em":         {},
	"i":          {},
	"li":         {},
	"ol":         {},
	"p":          {},
	"pre":        {},
	"strong":     {},
	"ul":         {},
}

// allowedSchemes is the set of URL schemes permitted on link attributes.
var allowedSchemes = map[string]bool{
	"http":   true,
	"https":  true,
	"mailto": true,
}

// urlAttrs names the attributes whose values are URLs.
var urlAttrs = map[string]bool{
	"href": true,
}

// Result is the outcome of checking a single token.
type Result struct {
	// Keep is true when the token may be emitted.
	Keep bool
	// DropTag is true when the tag is rejected outright. The caller may
	// still render the content between its start and end tags.
	DropTag bool
	// Attrs is the surviving attribute list for a kept start tag. Values are
	// decoded values, not raw source text.
	Attrs []tok.Attr
}

// CheckStartTag decides whether a start tag may be rendered.
func CheckStartTag(t tok.Token) Result {
	allowed, ok := allowedTags[normalizeName(t.Name)]
	if !ok {
		return Result{DropTag: true}
	}
	attrs, attrsOK := checkAttrs(t.Attrs, allowed)
	if !attrsOK {
		return Result{DropTag: true}
	}
	return Result{Keep: true, Attrs: attrs}
}

// CheckEndTag decides whether an end tag may be rendered.
func CheckEndTag(t tok.Token) Result {
	if _, ok := allowedTags[normalizeName(t.Name)]; !ok {
		return Result{DropTag: true}
	}
	return Result{Keep: true}
}

// checkAttrs filters an attribute list against the attributes permitted on
// the element.
func checkAttrs(attrs []tok.Attr, allowed map[string]bool) ([]tok.Attr, bool) {
	seen := make(map[string]bool, len(attrs))
	out := make([]tok.Attr, 0, len(attrs))
	for _, a := range attrs {
		name := normalizeName(a.Name)
		if seen[name] {
			// A repeated attribute name rejects the whole element: the
			// tokenizer and the browser must not be free to pick
			// different values (policy section 3.6).
			return nil, false
		}
		seen[name] = true
		decoded := DecodeAttrValue(a.Value)
		if !allowed[name] {
			continue
		}
		if urlAttrs[name] && !urlAllowed(decoded) {
			return nil, false
		}
		out = append(out, tok.Attr{Name: name, Value: decoded})
	}
	return out, true
}

// urlAllowed reports whether a link value may be emitted.
func urlAllowed(value string) bool {
	scheme, ok := schemeOf(normalizeURLValue(value))
	if !ok {
		// A value without a scheme is a relative reference.
		return true
	}
	return allowedSchemes[scheme]
}

// normalizeURLValue puts a link value into the form a browser acts on
// (policy section 3.5): control characters below U+0020 are removed and
// leading whitespace is trimmed. Character references are resolved by the
// caller before this runs.
func normalizeURLValue(value string) string {
	filtered := make([]byte, 0, len(value))
	for i := 0; i < len(value); i++ {
		if value[i] >= 0x20 {
			filtered = append(filtered, value[i])
		}
	}
	return strings.TrimLeft(string(filtered), " \t\n\r\f")
}

// schemeOf extracts the scheme of a normalized link value. It reports false
// when the value does not begin with a scheme.
func schemeOf(value string) (string, bool) {
	i := 0
	for i < len(value) && isSchemeByte(value[i]) {
		i++
	}
	if i == 0 || i >= len(value) || value[i] != ':' {
		return "", false
	}
	return normalizeName(value[:i]), true
}

// DecodeAttrValue resolves the character references in an attribute value.
func DecodeAttrValue(value string) string {
	if !strings.ContainsRune(value, '&') {
		return value
	}
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); {
		if value[i] != '&' {
			b.WriteByte(value[i])
			i++
			continue
		}
		if n, out, ok := tok.DecodeReference(value[i:]); ok {
			b.WriteString(out)
			i += n
			continue
		}
		b.WriteByte('&')
		i++
	}
	return b.String()
}

func normalizeName(name string) string {
	return strings.ToLower(name)
}

func isSchemeByte(c byte) bool {
	return c >= 'a' && c <= 'z' ||
		c >= 'A' && c <= 'Z' ||
		c >= '0' && c <= '9' ||
		c == '+' || c == '-' || c == '.'
}
