package sanitize

import (
	"testing"

	"toksieve/internal/tok"
)

func TestSanitizeAllowedMarkup(t *testing.T) {
	src := `<p>hello <b>world</b></p>`
	if got, want := Sanitize(src), src; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeNormalizesTagNames(t *testing.T) {
	if got, want := Sanitize(`<P>hi</P>`), `<p>hi</p>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeDropsDisallowedElement(t *testing.T) {
	if got, want := Sanitize(`<div>hi</div>`), `hi`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeKeepsHTTPSLink(t *testing.T) {
	src := `<a href="https://example.com/page">page</a>`
	if got, want := Sanitize(src), src; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeKeepsMailtoLink(t *testing.T) {
	src := `<a href="mailto:someone@example.com">mail</a>`
	if got, want := Sanitize(src), src; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeKeepsRelativeLink(t *testing.T) {
	src := `<a href="/docs/start">start</a>`
	if got, want := Sanitize(src), src; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeDropsScriptElement(t *testing.T) {
	if got, want := Sanitize(`<script>step()</script><b>ok</b>`), `<b>ok</b>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeComment(t *testing.T) {
	src := `<!-- a note -->after`
	if got, want := Sanitize(src), src; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeKeepsAllowedAttributesOnly(t *testing.T) {
	src := `<a href="/docs" title="start">start</a>`
	if got, want := Sanitize(src), src; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeDropsUnknownAttribute(t *testing.T) {
	if got, want := Sanitize(`<a href="/docs" onclick="x()">go</a>`), `<a href="/docs">go</a>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeEscapesAttributeValue(t *testing.T) {
	got := Sanitize(`<a href="/search?q=a&amp;b">q</a>`)
	want := `<a href="/search?q=a&amp;b">q</a>`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSchemeOf(t *testing.T) {
	cases := []struct {
		value  string
		scheme string
		ok     bool
	}{
		{"https://example.com/", "https", true},
		{"mailto:someone@example.com", "mailto", true},
		{"/docs/start", "", false},
		{"#anchor", "", false},
	}
	for _, c := range cases {
		scheme, ok := schemeOf(c.value)
		if scheme != c.scheme || ok != c.ok {
			t.Errorf("schemeOf(%q) = %q, %v; want %q, %v", c.value, scheme, ok, c.scheme, c.ok)
		}
	}
}

func TestCheckStartTag(t *testing.T) {
	r := CheckStartTag(tok.Token{
		Kind:  tok.StartTag,
		Name:  "a",
		Attrs: []tok.Attr{{Name: "href", Value: "https://example.com/"}},
	})
	if !r.Keep {
		t.Fatalf("expected tag to be kept: %#v", r)
	}
	if len(r.Attrs) != 1 || r.Attrs[0].Value != "https://example.com/" {
		t.Errorf("unexpected attributes: %#v", r.Attrs)
	}
}

func TestCheckEndTagRejectsUnknownElement(t *testing.T) {
	r := CheckEndTag(tok.Token{Kind: tok.EndTag, Name: "iframe"})
	if r.Keep {
		t.Errorf("expected end tag to be rejected: %#v", r)
	}
}

func TestCheckEndTagKeepsKnownElement(t *testing.T) {
	r := CheckEndTag(tok.Token{Kind: tok.EndTag, Name: "em"})
	if !r.Keep {
		t.Errorf("expected end tag to be kept: %#v", r)
	}
}

func TestDecodeAttrValue(t *testing.T) {
	if got, want := DecodeAttrValue("a&amp;b"), "a&b"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := DecodeAttrValue("&#47;docs"), "/docs"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
