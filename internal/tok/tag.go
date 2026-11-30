package tok

// parseTag parses a start or end tag beginning at src[i], which must be '<'.
// It returns the token and the index just past the closing '>'.
func parseTag(src string, i int) (Token, int, bool) {
	j := i + 1
	var t Token
	if j < len(src) && src[j] == '/' {
		t.Kind = EndTag
		j++
	} else {
		t.Kind = StartTag
	}

	nameStart := j
	for j < len(src) && isTagNameByte(src[j]) {
		j++
	}
	if j == nameStart {
		return Token{}, i, false
	}
	t.Name = src[nameStart:j]

	if t.Kind == EndTag {
		for j < len(src) && src[j] != '>' {
			j++
		}
		if j < len(src) {
			j++
		}
		return t, j, true
	}

	attrs, selfClosing, next := parseAttrs(src, j)
	t.Attrs = attrs
	t.SelfClosing = selfClosing
	return t, next, true
}

// parseAttrs consumes the attribute section of a start tag starting at src[i].
// It returns the attributes, whether the tag closed itself with "/>", and the
// index just past the '>'.
//
// Attribute values are returned exactly as written between the quotes;
// character references are not resolved here.
func parseAttrs(src string, i int) ([]Attr, bool, int) {
	var attrs []Attr
	selfClosing := false

	for {
		for i < len(src) && isASCIISpace(src[i]) {
			i++
		}
		if i >= len(src) {
			break
		}

		switch src[i] {
		case '>':
			i++
			return attrs, selfClosing, i
		case '/':
			if i+1 < len(src) && src[i+1] == '>' {
				selfClosing = true
				i += 2
				return attrs, selfClosing, i
			}
			i++
			continue
		}

		nameStart := i
		for i < len(src) && !isAttrNameEnd(src[i]) {
			i++
		}
		if i == nameStart {
			i++
			continue
		}
		name := src[nameStart:i]

		for i < len(src) && isASCIISpace(src[i]) {
			i++
		}

		value := ""
		if i < len(src) && src[i] == '=' {
			i++
			for i < len(src) && isASCIISpace(src[i]) {
				i++
			}
			if i < len(src) && (src[i] == '"' || src[i] == '\'') {
				quote := src[i]
				i++
				valueStart := i
				for i < len(src) && src[i] != quote {
					i++
				}
				value = src[valueStart:i]
				if i < len(src) {
					i++
				}
			} else {
				valueStart := i
				for i < len(src) && !isASCIISpace(src[i]) && src[i] != '>' {
					i++
				}
				value = src[valueStart:i]
			}
		}

		attrs = append(attrs, Attr{Name: name, Value: value})
	}

	return attrs, selfClosing, i
}

func isTagNameByte(c byte) bool {
	return isASCIIAlnum(c) || c == '-'
}

func isAttrNameEnd(c byte) bool {
	return isASCIISpace(c) || c == '=' || c == '>' || c == '/'
}
