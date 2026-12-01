package sanitize

import (
	"testing"

	"toksieve/internal/tok"
)

func TestSanitizeUppercaseScriptKeepsFollowingMarkup(t *testing.T) {
	if got, want := Sanitize(`<SCRIPT>alert(1)</script><b>ok</b>`), `<b>ok</b>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeSelfClosingScriptKeepsFollowingContent(t *testing.T) {
	if got, want := Sanitize(`<script/>hello<b>ok</b>`), `hello<b>ok</b>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeRejectsEncodedJavaScriptScheme(t *testing.T) {
	if got, want := Sanitize(`<a href="java&#115;cript:alert(1)">点我</a>`), `点我</a>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeRejectsTabObfuscatedJavaScriptScheme(t *testing.T) {
	if got, want := Sanitize("<a href=\"jav\tascript:alert(1)\">x</a>"), `x</a>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeRejectsMixedCaseJavaScriptScheme(t *testing.T) {
	if got, want := Sanitize(`<a href="JaVaScRiPt:alert(1)">x</a>`), `x</a>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeRejectsLeadingControlCharactersBeforeScheme(t *testing.T) {
	if got, want := Sanitize("<a href=\"\njavascript:alert(1)\">x</a>"), `x</a>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeRejectsDuplicateAttributes(t *testing.T) {
	if got, want := Sanitize(`<a href="/ok" href="/spoof">x</a>`), `x</a>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeRejectsDuplicateAttributesEvenWhenNotEmitted(t *testing.T) {
	if got, want := Sanitize(`<b onclick="a" onclick="b">x</b>`), `x</b>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeEscapedInputStaysEscaped(t *testing.T) {
	src := `&lt;script&gt;alert(1)&lt;/script&gt;`
	if got := Sanitize(src); got != src {
		t.Errorf("got %q, want %q", got, src)
	}
}

func TestSanitizeCommentBangTerminator(t *testing.T) {
	if got, want := Sanitize(`<!-- note --!>after`), `<!-- note -->after`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeWritesDecodedAttributeValue(t *testing.T) {
	if got, want := Sanitize(`<a href="/search?q=a&amp;b">q</a>`), `<a href="/search?q=a&amp;b">q</a>`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeEscapesRawAmpersandInText(t *testing.T) {
	if got, want := Sanitize(`a & b`), `a &amp; b`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCheckStartTagRejectsEncodedJavaScript(t *testing.T) {
	r := CheckStartTag(tok.Token{
		Kind:  tok.StartTag,
		Name:  "a",
		Attrs: []tok.Attr{{Name: "href", Value: "java&#115;cript:alert(1)"}},
	})
	if r.Keep || !r.DropTag {
		t.Fatalf("expected tag to be rejected: %#v", r)
	}
}

func TestCheckStartTagReturnsDecodedAttrValue(t *testing.T) {
	r := CheckStartTag(tok.Token{
		Kind:  tok.StartTag,
		Name:  "a",
		Attrs: []tok.Attr{{Name: "href", Value: "/search?q=a&amp;b"}},
	})
	if !r.Keep {
		t.Fatalf("expected tag to be kept: %#v", r)
	}
	if len(r.Attrs) != 1 || r.Attrs[0].Value != "/search?q=a&b" {
		t.Fatalf("unexpected attributes: %#v", r.Attrs)
	}
}

func TestSchemeOfAfterNormalization(t *testing.T) {
	cases := []struct {
		value  string
		scheme string
		ok     bool
	}{
		{"JaVaScRiPt:alert(1)", "javascript", true},
		{"jav\tascript:alert(1)", "javascript", true},
		{"  https://example.com/", "https", true},
		{"/relative/path", "", false},
	}
	for _, c := range cases {
		scheme, ok := schemeOf(normalizeURLValue(c.value))
		if scheme != c.scheme || ok != c.ok {
			t.Errorf("schemeOf(normalizeURLValue(%q)) = %q, %v; want %q, %v",
				c.value, scheme, ok, c.scheme, c.ok)
		}
	}
}
