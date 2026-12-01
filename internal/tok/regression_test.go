package tok

import "testing"

func TestTokenizeRawTextCaseInsensitiveEndTag(t *testing.T) {
	src := `<SCRIPT>alert(1)</script><b>ok</b>`
	toks := Tokenize(src)

	want := []Kind{StartTag, RawText, StartTag, Text, EndTag}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %#v", len(toks), len(want), toks)
	}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Fatalf("token %d: got kind %s, want %s: %#v", i, toks[i].Kind, k, toks)
		}
	}
	if toks[1].Text != "alert(1)" {
		t.Errorf("raw text body: got %q, want %q", toks[1].Text, "alert(1)")
	}
	if toks[2].Name != "b" {
		t.Errorf("token after raw text: got tag %q, want %q", toks[2].Name, "b")
	}
}

func TestTokenizeSelfClosingRawTextOpensNoRegion(t *testing.T) {
	toks := Tokenize(`<script/>hello<b>ok</b>`)

	want := []Kind{StartTag, Text, StartTag, Text, EndTag}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %#v", len(toks), len(want), toks)
	}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Fatalf("token %d: got kind %s, want %s: %#v", i, toks[i].Kind, k, toks)
		}
	}
	if !toks[0].SelfClosing {
		t.Errorf("script tag should be self-closing: %#v", toks[0])
	}
	if toks[1].Text != "hello" {
		t.Errorf("text after self-closing script: got %q, want %q", toks[1].Text, "hello")
	}
}

func TestTokenizeRawTextEndTagWithWhitespaceAndSlash(t *testing.T) {
	toks := Tokenize(`<script>body</script />after`)
	if len(toks) != 3 {
		t.Fatalf("got %d tokens, want 3: %#v", len(toks), toks)
	}
	if toks[0].Kind != StartTag || toks[1].Kind != RawText || toks[2].Kind != Text {
		t.Fatalf("unexpected tokens: %#v", toks)
	}
	if toks[1].Text != "body" {
		t.Errorf("raw text body: got %q, want %q", toks[1].Text, "body")
	}
	if toks[2].Text != "after" {
		t.Errorf("trailing text: got %q, want %q", toks[2].Text, "after")
	}
}

func TestTokenizeRawTextRejectsPartialAndMismatchedEndTag(t *testing.T) {
	src := `<script>a</scrip>b</script>done`
	toks := Tokenize(src)
	if len(toks) != 3 {
		t.Fatalf("got %d tokens, want 3: %#v", len(toks), toks)
	}
	if toks[1].Kind != RawText {
		t.Fatalf("second token: got %s, want raw-text", toks[1].Kind)
	}
	if want := "a</scrip>b"; toks[1].Text != want {
		t.Errorf("raw text body: got %q, want %q", toks[1].Text, want)
	}
	if toks[2].Text != "done" {
		t.Errorf("trailing text: got %q, want %q", toks[2].Text, "done")
	}
}

func TestTokenizeCommentTerminatesAtBangTerminator(t *testing.T) {
	toks := Tokenize(`<!-- note --!>after`)
	if len(toks) != 2 {
		t.Fatalf("got %d tokens, want 2: %#v", len(toks), toks)
	}
	if toks[0].Kind != Comment || toks[0].Text != " note " {
		t.Errorf("unexpected comment token: %#v", toks[0])
	}
	if toks[1].Kind != Text || toks[1].Text != "after" {
		t.Errorf("unexpected trailing token: %#v", toks[1])
	}
}

func TestTokenizeCommentUsesFirstTerminator(t *testing.T) {
	toks := Tokenize(`<!-- a --!> b --> c`)
	if len(toks) != 2 {
		t.Fatalf("got %d tokens, want 2: %#v", len(toks), toks)
	}
	if toks[0].Kind != Comment || toks[0].Text != " a " {
		t.Errorf("unexpected comment token: %#v", toks[0])
	}
	if toks[1].Kind != Text || toks[1].Text != " b --> c" {
		t.Errorf("unexpected trailing text: %#v", toks[1])
	}
}
