package tok

import "testing"

func TestTokenizeSimpleMarkup(t *testing.T) {
	src := `<p>hello <strong>world</strong></p>`
	toks := Tokenize(src)

	want := []Kind{StartTag, Text, StartTag, Text, EndTag, EndTag}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %#v", len(toks), len(want), toks)
	}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Errorf("token %d: got kind %s, want %s", i, toks[i].Kind, k)
		}
	}

	if toks[0].Name != "p" {
		t.Errorf("first tag name: got %q, want %q", toks[0].Name, "p")
	}
	if toks[1].Text != "hello " {
		t.Errorf("first text: got %q, want %q", toks[1].Text, "hello ")
	}
	if toks[2].Name != "strong" {
		t.Errorf("second tag name: got %q, want %q", toks[2].Name, "strong")
	}
	if toks[4].Name != "strong" {
		t.Errorf("first end tag name: got %q, want %q", toks[4].Name, "strong")
	}
}

func TestTokenizeAttributes(t *testing.T) {
	src := `<a href="https://example.com/" title='note'>link</a>`
	toks := Tokenize(src)
	if len(toks) != 3 {
		t.Fatalf("got %d tokens, want 3: %#v", len(toks), toks)
	}

	tag := toks[0]
	if tag.Kind != StartTag || tag.Name != "a" {
		t.Fatalf("unexpected first token: %#v", tag)
	}
	if len(tag.Attrs) != 2 {
		t.Fatalf("got %d attributes, want 2: %#v", len(tag.Attrs), tag.Attrs)
	}
	if tag.Attrs[0].Name != "href" || tag.Attrs[0].Value != "https://example.com/" {
		t.Errorf("unexpected href attribute: %#v", tag.Attrs[0])
	}
	if tag.Attrs[1].Name != "title" || tag.Attrs[1].Value != "note" {
		t.Errorf("unexpected title attribute: %#v", tag.Attrs[1])
	}
}

func TestTokenizeUnquotedAttribute(t *testing.T) {
	toks := Tokenize(`<a href=/docs>docs</a>`)
	if len(toks) == 0 || len(toks[0].Attrs) != 1 {
		t.Fatalf("unexpected tokens: %#v", toks)
	}
	if toks[0].Attrs[0].Value != "/docs" {
		t.Errorf("got value %q, want %q", toks[0].Attrs[0].Value, "/docs")
	}
}

func TestTokenizeSelfClosing(t *testing.T) {
	toks := Tokenize(`<br />`)
	if len(toks) != 1 {
		t.Fatalf("got %d tokens, want 1: %#v", len(toks), toks)
	}
	if !toks[0].SelfClosing {
		t.Errorf("br tag should be self-closing: %#v", toks[0])
	}
	if toks[0].Name != "br" {
		t.Errorf("got tag name %q, want %q", toks[0].Name, "br")
	}
}

func TestTokenizeComment(t *testing.T) {
	toks := Tokenize(`<!-- a note -->after`)
	if len(toks) != 2 {
		t.Fatalf("got %d tokens, want 2: %#v", len(toks), toks)
	}
	if toks[0].Kind != Comment {
		t.Fatalf("first token: got kind %s, want comment", toks[0].Kind)
	}
	if toks[0].Text != " a note " {
		t.Errorf("comment body: got %q, want %q", toks[0].Text, " a note ")
	}
	if toks[1].Kind != Text || toks[1].Text != "after" {
		t.Errorf("unexpected trailing token: %#v", toks[1])
	}
}

func TestTokenizeRawText(t *testing.T) {
	toks := Tokenize(`<script>if (a < b) { x(); }</script>done`)
	if len(toks) != 3 {
		t.Fatalf("got %d tokens, want 3: %#v", len(toks), toks)
	}
	if toks[0].Kind != StartTag || toks[0].Name != "script" {
		t.Errorf("unexpected first token: %#v", toks[0])
	}
	if toks[1].Kind != RawText {
		t.Fatalf("second token: got kind %s, want raw-text", toks[1].Kind)
	}
	if toks[1].Text != "if (a < b) { x(); }" {
		t.Errorf("raw text body: got %q", toks[1].Text)
	}
	if toks[2].Kind != Text || toks[2].Text != "done" {
		t.Errorf("unexpected trailing token: %#v", toks[2])
	}
}

func TestDecodeText(t *testing.T) {
	if got, want := decodeText("a &amp; b"), "a & b"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := decodeText("&#65;&#x42;"), "AB"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := decodeText("&unknown;"), "&unknown;"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
