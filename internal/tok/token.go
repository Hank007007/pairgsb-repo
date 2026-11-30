// Package tok turns a fragment of user-supplied markup into a stream of
// tokens. The tokenizer is the only component that looks at the raw source
// text; everything downstream works on tokens.
package tok

// Kind classifies a token.
type Kind uint8

const (
	// Text is a run of character data. Character references in the source
	// have already been replaced with the characters they denote.
	Text Kind = iota

	// StartTag is an opening tag such as <p> or <a href="/x">.
	StartTag

	// EndTag is a closing tag such as </p>.
	EndTag

	// RawText is the unparsed body of a raw text element.
	RawText

	// Comment is the body of a comment, without the <!-- and --> delimiters.
	Comment
)

// String returns the name of the token kind.
func (k Kind) String() string {
	switch k {
	case Text:
		return "text"
	case StartTag:
		return "start-tag"
	case EndTag:
		return "end-tag"
	case RawText:
		return "raw-text"
	case Comment:
		return "comment"
	default:
		return "unknown"
	}
}

// Attr is a single attribute of a start tag. Value holds the value exactly as
// it appeared between the quotes in the source, with character references
// left unresolved.
type Attr struct {
	Name  string
	Value string
}

// Token is one unit of tokenized markup.
type Token struct {
	Kind        Kind
	Name        string // tag name for StartTag and EndTag tokens
	Attrs       []Attr // attribute list for StartTag tokens
	SelfClosing bool   // start tag was written with a trailing slash
	Text        string // character data for Text, RawText and Comment tokens
}
