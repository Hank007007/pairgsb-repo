package tok

import "strings"

// rawTextElements are the elements whose content is not markup: everything
// between the start tag and the matching end tag is character data.
var rawTextElements = map[string]bool{
	"script": true,
	"style":  true,
}

// Tokenize splits src into tokens. It is the only place that reads the source
// text; every token it returns has already been separated from its markup.
func Tokenize(src string) []Token {
	var toks []Token
	i := 0
	for i < len(src) {
		if src[i] == '<' {
			if strings.HasPrefix(src[i:], "<!--") {
				body, next := readComment(src, i+4)
				toks = append(toks, Token{Kind: Comment, Text: body})
				i = next
				continue
			}
			if startsTag(src, i) {
				t, next, ok := parseTag(src, i)
				if ok {
					toks = append(toks, t)
					i = next
					if t.Kind == StartTag && !t.SelfClosing && rawTextElements[strings.ToLower(t.Name)] {
						body, after := readRawText(src, i, t.Name)
						toks = append(toks, Token{Kind: RawText, Name: t.Name, Text: body})
						i = after
					}
					continue
				}
			}
		}

		start := i
		for i < len(src) && src[i] != '<' {
			i++
		}
		if i == start {
			i++
		}
		toks = append(toks, Token{Kind: Text, Text: decodeText(src[start:i])})
	}
	return toks
}

// startsTag reports whether a tag begins at src[i].
func startsTag(src string, i int) bool {
	if i+1 >= len(src) {
		return false
	}
	if isASCIIAlpha(src[i+1]) {
		return true
	}
	return src[i+1] == '/' && i+2 < len(src) && isASCIIAlpha(src[i+2])
}

// readRawText returns the body of a raw text element and the index just past
// its end tag. If the element is not closed, the body runs to the end of src.
func readRawText(src string, i int, name string) (string, int) {
	start := i
	for i < len(src) {
		if src[i] == '<' && i+1 < len(src) && src[i+1] == '/' {
			j := i + 2
			candidateStart := j
			for j < len(src) && isASCIIAlpha(src[j]) {
				j++
			}
			if j > candidateStart {
				candidate := src[candidateStart:j]
				afterName := j
				for j < len(src) && isASCIISpace(src[j]) {
					j++
				}
				if j < len(src) && src[j] == '/' {
					j++
					for j < len(src) && isASCIISpace(src[j]) {
						j++
					}
				}
				if j < len(src) && src[j] == '>' && asciiEqualFold(candidate, name) {
					return src[start:i], j + 1
				}
				j = afterName
			}
		}
		i++
	}
	return src[start:], len(src)
}

// readComment returns the body of a comment and the index just past its end.
func readComment(src string, i int) (string, int) {
	start := i
	for i < len(src) {
		if strings.HasPrefix(src[i:], "-->") {
			return src[start:i], i + 3
		}
		if strings.HasPrefix(src[i:], "--!>") {
			return src[start:i], i + 4
		}
		i++
	}
	return src[start:], len(src)
}

// asciiEqualFold reports whether a and b are equal under ASCII case
// folding.
func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if toLowerASCII(a[i]) != toLowerASCII(b[i]) {
			return false
		}
	}
	return true
}

func toLowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}
