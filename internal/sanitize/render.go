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
			result := CheckStartTag(t)
			if !result.Keep {
				continue
			}
			writeStartTag(&b, t, result.Attrs)
		case tok.EndTag:
			if !CheckEndTag(t).Keep {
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
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteByte(s[i])
		}
	}
}

func writeComment(b *strings.Builder, body string) {
	b.WriteString("<!--")
	b.WriteString(body)
	b.WriteString("-->")
}

func writeStartTag(b *strings.Builder, t tok.Token, attrs []tok.Attr) {
	b.WriteString("<")
	b.WriteString(normalizeName(t.Name))
	for _, a := range attrs {
		writeAttr(b, a)
	}
	if t.SelfClosing {
		b.WriteString(" /")
	}
	b.WriteString(">")
}

func writeAttr(b *strings.Builder, a tok.Attr) {
	b.WriteString(" ")
	b.WriteString(a.Name)
	b.WriteString(`="`)
	writeAttrValue(b, a.Value)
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
