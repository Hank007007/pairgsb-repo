package sanitize

import (
	"strings"

	"toksieve/internal/tok"
)

// Sanitize tokenizes src and renders the tokens that the policy admits.
func Sanitize(src string) string {
	var b strings.Builder
	b.Grow(len(src))

	for _, t := range tok.Tokenize(src) {
		switch t.Kind {
		case tok.Text:
			writeText(&b, t.Text)
		case tok.StartTag:
			allowed, ok := allowedTags[normalizeName(t.Name)]
			if !ok {
				continue
			}
			writeStartTag(&b, t, allowed)
		case tok.EndTag:
			if _, ok := allowedTags[normalizeName(t.Name)]; !ok {
				continue
			}
			b.WriteString("</")
			b.WriteString(normalizeName(t.Name))
			b.WriteString(">")
		case tok.Comment:
			writeComment(&b, t.Text)
		}
	}

	return b.String()
}

func writeText(b *strings.Builder, s string) {
	b.WriteString(s)
}

func writeComment(b *strings.Builder, body string) {
	b.WriteString("<!--")
	b.WriteString(body)
	b.WriteString("-->")
}

func writeStartTag(b *strings.Builder, t tok.Token, allowed map[string]bool) {
	b.WriteString("<")
	b.WriteString(normalizeName(t.Name))
	for _, a := range t.Attrs {
		if !allowed[normalizeName(a.Name)] {
			continue
		}
		writeAttr(b, a)
	}
	if t.SelfClosing {
		b.WriteString(" /")
	}
	b.WriteString(">")
}

func writeAttr(b *strings.Builder, a tok.Attr) {
	name := normalizeName(a.Name)
	value := DecodeAttrValue(a.Value)
	if urlAttrs[name] && strings.HasPrefix(a.Value, "javascript:") {
		value = "#"
	}
	b.WriteString(" ")
	b.WriteString(name)
	b.WriteString(`="`)
	writeAttrValue(b, value)
	b.WriteString(`"`)
}

func writeAttrValue(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteByte(s[i])
		}
	}
}
