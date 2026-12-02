package yaml

import (
	"fmt"
	"strings"
)

type srcLine struct {
	num    int
	indent int
	text   string
	raw    string
}

// scanner holds the pre-processed source lines.
type scanner struct {
	lines []srcLine
}

func newScanner(src string) (*scanner, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	raw := strings.Split(src, "\n")
	s := &scanner{}
	for i, line := range raw {
		num := i + 1
		if i == 0 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "%") {
			continue
		}
		indent := len(line) - len(trimmed)
		if trimmed == "---" || strings.HasPrefix(trimmed, "--- ") || trimmed == "..." {
			continue
		}
		s.lines = append(s.lines, srcLine{
			num:    num,
			indent: indent,
			text:   trimmed,
			raw:    line,
		})
		if len(s.lines) > 1000000 {
			return nil, fmt.Errorf("line %d: document exceeds line limit", num)
		}
	}
	return s, nil
}

func (s *scanner) eof() bool { return len(s.lines) == 0 }

func (s *scanner) peek() srcLine { return s.lines[0] }

func (s *scanner) next() srcLine {
	l := s.lines[0]
	s.lines = s.lines[1:]
	return l
}

func isSeqItem(text string) bool {
	return text == "-" || strings.HasPrefix(text, "- ") || strings.HasPrefix(text, "-\t")
}

func (s *scanner) parseNode(minIndent int) (*Node, error) {
	if s.eof() {
		return nil, fmt.Errorf("unexpected end of document")
	}
	l := s.peek()
	if l.indent < minIndent {
		return nil, fmt.Errorf("line %d: unexpected indentation", l.num)
	}
	if anchor, rest := extractAnchor(l.text); anchor != "" && rest == "" {
		s.next()
		if s.eof() || s.peek().indent < l.indent {
			return &Node{Kind: Scalar, Line: l.num, Col: l.indent + 1, Anchor: anchor}, nil
		}
		n, err := s.parseNode(l.indent)
		if err != nil {
			return nil, err
		}
		n.Anchor = anchor
		return n, nil
	}
	if isSeqItem(l.text) {
		return s.parseSequence(l.indent)
	}
	if _, _, ok := splitTopLevelKey(l.text); ok {
		return s.parseMapping(l.indent)
	}
	s.next()
	return s.parseInline(l.text, l.num, l.indent, l.indent)
}

func (s *scanner) parseMapping(indent int) (*Node, error) {
	first := s.peek()
	node := mapAt(first.num, first.indent+1)
	for !s.eof() {
		l := s.peek()
		if l.indent < indent {
			break
		}
		if l.indent > indent {
			return nil, fmt.Errorf("line %d: unexpected indentation", l.num)
		}
		if isSeqItem(l.text) {
			break
		}
		keyText, valText, ok := splitTopLevelKey(l.text)
		if !ok {
			return nil, fmt.Errorf("line %d: expected mapping key", l.num)
		}
		s.next()
		anchor, keyText := extractAnchor(keyText)
		key, err := s.keyNode(keyText, l)
		if err != nil {
			return nil, err
		}
		if anchor != "" {
			key.Anchor = anchor
		}
		valAnchor, valText := extractAnchor(valText)
		var val *Node
		if strings.TrimSpace(valText) == "" {
			if !s.eof() && s.peek().indent > indent {
				val, err = s.parseNode(indent + 1)
				if err != nil {
					return nil, err
				}
			} else if !s.eof() && s.peek().indent == indent && isSeqItem(s.peek().text) {
				val, err = s.parseSequence(indent)
				if err != nil {
					return nil, err
				}
			} else {
				val = &Node{Kind: Scalar, Line: l.num, Col: l.indent + 1}
			}
			if valAnchor != "" {
				val.Anchor = valAnchor
			}
		} else {
			val, err = s.parseInline(valText, l.num, l.indent+len(keyText)+1, indent)
			if err != nil {
				return nil, err
			}
			if valAnchor != "" {
				val.Anchor = valAnchor
			}
		}
		node.Pairs = append(node.Pairs, Pair{Key: key, Value: val})
	}
	return node, nil
}

func (s *scanner) parseSequence(indent int) (*Node, error) {
	first := s.peek()
	node := seqAt(first.num, first.indent+1)
	for !s.eof() {
		l := s.peek()
		if l.indent != indent || !isSeqItem(l.text) {
			if l.indent < indent {
				break
			}
			if l.indent > indent {
				return nil, fmt.Errorf("line %d: unexpected indentation", l.num)
			}
			break
		}
		s.next()
		rest := strings.TrimLeft(l.text[1:], " \t")
		var item *Node
		var err error
		if rest == "" {
			if !s.eof() && s.peek().indent > indent {
				item, err = s.parseNode(indent + 1)
			} else {
				item = &Node{Kind: Scalar, Line: l.num, Col: l.indent + 1}
			}
		} else {
			nested := &scanner{lines: append([]srcLine{{
				num:    l.num,
				indent: l.indent + (len(l.text) - len(rest)),
				text:   rest,
				raw:    l.raw,
			}}, s.lines...)}
			item, err = nested.parseNode(0)
			if err != nil {
				return nil, err
			}
			s.lines = nested.lines
		}
		if err != nil {
			return nil, err
		}
		node.Items = append(node.Items, item)
	}
	return node, nil
}

func (s *scanner) keyNode(text string, l srcLine) (*Node, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("line %d: empty mapping key", l.num)
	}
	if strings.HasPrefix(text, "? ") {
		return nil, fmt.Errorf("line %d: explicit keys are not supported", l.num)
	}
	n, err := s.plainOrQuoted(text, l.num, l.indent+1)
	if err != nil {
		return nil, err
	}
	if n.Kind != Scalar {
		return nil, fmt.Errorf("line %d: mapping keys must be scalars", l.num)
	}
	return n, nil
}

// parseInline parses a value that appears on the same physical line as its
// key or sequence dash. parentIndent bounds any continuation lines that the
// value may consume.
func (s *scanner) parseInline(text string, line, col, parentIndent int) (*Node, error) {
	text = strings.TrimSpace(text)
	anchor, text := extractAnchor(text)

	var n *Node
	var err error
	switch {
	case text == "":
		n = &Node{Kind: Scalar, Line: line, Col: col}
	case text[0] == '|' || text[0] == '>':
		n, err = s.blockScalar(text, line, col, parentIndent)
	case strings.HasPrefix(text, "*"):
		n, err = s.aliasNode(text, line, col)
	case strings.HasPrefix(text, "["):
		n, err = s.flowSequence(text, line, col)
	case strings.HasPrefix(text, "{"):
		n, err = s.flowMapping(text, line, col)
	default:
		n, err = s.plainScalar(text, line, col, parentIndent)
	}
	if err != nil {
		return nil, err
	}
	if anchor != "" {
		n.Anchor = anchor
	}
	return n, nil
}

func (s *scanner) aliasNode(text string, line, col int) (*Node, error) {
	name, rest := splitAliasName(text)
	if strings.TrimSpace(rest) != "" {
		return nil, fmt.Errorf("line %d: unexpected content after alias", line)
	}
	return &Node{Kind: Alias, Line: line, Col: col, Value: name}, nil
}

func (s *scanner) plainScalar(text string, line, col, parentIndent int) (*Node, error) {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(t, "'") || strings.HasPrefix(t, `"`) {
		return s.plainOrQuoted(t, line, col)
	}
	parts := make([]string, 0, 1)
	if t, ok := stripComment(text); ok {
		parts = append(parts, t)
	}
	for !s.eof() {
		l := s.peek()
		if l.indent <= parentIndent {
			break
		}
		if isSeqItem(l.text) {
			break
		}
		if _, _, ok := splitTopLevelKey(l.text); ok {
			break
		}
		s.next()
		if t, ok := stripComment(l.text); ok {
			parts = append(parts, t)
		}
	}
	value := strings.TrimSpace(strings.Join(parts, " "))
	if err := checkPlainScalar(value, line); err != nil {
		return nil, err
	}
	return &Node{Kind: Scalar, Line: line, Col: col, Value: value, Style: Plain}, nil
}

func checkPlainScalar(value string, line int) error {
	if value == "" {
		return nil
	}
	switch value[0] {
	case '&':
		return fmt.Errorf("line %d: anchor on an empty value is not supported", line)
	case '!':
		return fmt.Errorf("line %d: tags are not supported", line)
	}
	return nil
}

func (s *scanner) blockScalar(header string, line, col, parentIndent int) (*Node, error) {
	folded := header[0] == '>'
	chomp := "clip"
	for _, r := range header[1:] {
		switch r {
		case '-':
			chomp = "strip"
		case '+':
			chomp = "keep"
		case ' ', '\t':
		default:
			return nil, fmt.Errorf("line %d: unsupported block scalar header %q", line, header)
		}
	}
	var body []string
	baseIndent := -1
	for !s.eof() {
		l := s.peek()
		if baseIndent < 0 {
			if l.indent <= parentIndent {
				break
			}
			baseIndent = l.indent
		}
		if l.indent < baseIndent {
			break
		}
		body = append(body, l.raw[baseIndent:])
		s.next()
	}
	var value string
	if folded {
		var b strings.Builder
		for i, ln := range body {
			if i > 0 {
				prevBlank := strings.TrimSpace(body[i-1]) == ""
				curBlank := strings.TrimSpace(ln) == ""
				if prevBlank || curBlank {
					b.WriteString("\n")
				} else {
					b.WriteString(" ")
				}
			}
			b.WriteString(ln)
		}
		value = b.String()
	} else {
		value = strings.Join(body, "\n")
	}
	switch chomp {
	case "strip":
		value = strings.TrimRight(value, "\n")
	case "clip":
		value = strings.TrimRight(value, "\n")
		if len(body) > 0 {
			value += "\n"
		}
	}
	return &Node{Kind: Scalar, Line: line, Col: col, Value: value, Style: Plain}, nil
}

func (s *scanner) flowSequence(text string, line, col int) (*Node, error) {
	inner, rest, err := takeBalanced(text, '[', ']')
	if err != nil {
		return nil, fmt.Errorf("line %d: %v", line, err)
	}
	if strings.TrimSpace(rest) != "" {
		if _, ok := stripComment(rest); !ok {
			return nil, fmt.Errorf("line %d: unexpected content after flow sequence", line)
		}
	}
	node := seqAt(line, col)
	for _, item := range splitFlowItems(inner) {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		n, err := s.flowItem(item, line, col)
		if err != nil {
			return nil, err
		}
		node.Items = append(node.Items, n)
	}
	return node, nil
}

func (s *scanner) flowMapping(text string, line, col int) (*Node, error) {
	inner, rest, err := takeBalanced(text, '{', '}')
	if err != nil {
		return nil, fmt.Errorf("line %d: %v", line, err)
	}
	if strings.TrimSpace(rest) != "" {
		if _, ok := stripComment(rest); !ok {
			return nil, fmt.Errorf("line %d: unexpected content after flow mapping", line)
		}
	}
	node := mapAt(line, col)
	for _, entry := range splitFlowItems(inner) {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		k, v, ok := splitTopLevelKey(entry)
		if !ok {
			return nil, fmt.Errorf("line %d: expected mapping key in flow mapping", line)
		}
		key, err := s.plainOrQuoted(strings.TrimSpace(k), line, col)
		if err != nil {
			return nil, err
		}
		val, err := s.flowItem(strings.TrimSpace(v), line, col)
		if err != nil {
			return nil, err
		}
		node.Pairs = append(node.Pairs, Pair{Key: key, Value: val})
	}
	return node, nil
}

func (s *scanner) flowItem(text string, line, col int) (*Node, error) {
	text = strings.TrimSpace(text)
	anchor, text := extractAnchor(text)
	var n *Node
	var err error
	switch {
	case strings.HasPrefix(text, "*"):
		n, err = s.aliasNode(text, line, col)
	case strings.HasPrefix(text, "["):
		n, err = s.flowSequence(text, line, col)
	case strings.HasPrefix(text, "{"):
		n, err = s.flowMapping(text, line, col)
	default:
		n, err = s.plainOrQuoted(text, line, col)
	}
	if err != nil {
		return nil, err
	}
	if anchor != "" {
		n.Anchor = anchor
	}
	return n, nil
}

func (s *scanner) plainOrQuoted(text string, line, col int) (*Node, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return &Node{Kind: Scalar, Line: line, Col: col}, nil
	}
	switch text[0] {
	case '\'':
		v, rest, err := takeSingleQuoted(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", line, err)
		}
		if strings.TrimSpace(rest) != "" {
			return nil, fmt.Errorf("line %d: unexpected content after quoted scalar", line)
		}
		return &Node{Kind: Scalar, Line: line, Col: col, Value: v, Style: SingleQuoted}, nil
	case '"':
		v, rest, err := takeDoubleQuoted(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", line, err)
		}
		if strings.TrimSpace(rest) != "" {
			return nil, fmt.Errorf("line %d: unexpected content after quoted scalar", line)
		}
		return &Node{Kind: Scalar, Line: line, Col: col, Value: v, Style: DoubleQuoted}, nil
	}
	if err := checkPlainScalar(text, line); err != nil {
		return nil, err
	}
	return &Node{Kind: Scalar, Line: line, Col: col, Value: text, Style: Plain}, nil
}

func takeSingleQuoted(s string) (string, string, error) {
	var b strings.Builder
	i := 1
	for i < len(s) {
		c := s[i]
		if c == '\'' {
			if i+1 < len(s) && s[i+1] == '\'' {
				b.WriteByte('\'')
				i += 2
				continue
			}
			return b.String(), s[i+1:], nil
		}
		b.WriteByte(c)
		i++
	}
	return "", "", fmt.Errorf("unterminated single-quoted scalar")
}

func takeDoubleQuoted(s string) (string, string, error) {
	var b strings.Builder
	i := 1
	for i < len(s) {
		c := s[i]
		if c == '"' {
			return b.String(), s[i+1:], nil
		}
		if c != '\\' {
			b.WriteByte(c)
			i++
			continue
		}
		if i+1 >= len(s) {
			break
		}
		e := s[i+1]
		i += 2
		switch e {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case '0':
			b.WriteByte(0)
		case '"':
			b.WriteByte('"')
		case '\\':
			b.WriteByte('\\')
		case '/':
			b.WriteByte('/')
		case 'u':
			if i+4 > len(s) {
				return "", "", fmt.Errorf("truncated unicode escape")
			}
			var r rune
			for j := 0; j < 4; j++ {
				d := hexDigit(s[i+j])
				if d < 0 {
					return "", "", fmt.Errorf("invalid unicode escape")
				}
				r = r*16 + rune(d)
			}
			i += 4
			b.WriteRune(r)
		default:
			return "", "", fmt.Errorf("unsupported escape \\%c", e)
		}
	}
	return "", "", fmt.Errorf("unterminated double-quoted scalar")
}

func hexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// takeBalanced consumes a flow collection starting at s[0] == open, returning
// its inner text and the remaining text after the closing delimiter.
func takeBalanced(s string, open, close byte) (string, string, error) {
	depth := 0
	inSingle, inDouble := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inSingle {
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		switch c {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return s[1:i], s[i+1:], nil
			}
		}
	}
	return "", "", fmt.Errorf("unterminated flow collection")
}

func splitFlowItems(s string) []string {
	var out []string
	depth := 0
	inSingle, inDouble := false, false
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inSingle {
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		switch c {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}

// splitTopLevelKey splits "key: value" at the first top-level colon followed
// by whitespace or end of line.
func splitTopLevelKey(s string) (string, string, bool) {
	inSingle, inDouble := false, false
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inSingle {
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		switch c {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case '#':
			if i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
				return "", "", false
			}
		case ':':
			if depth != 0 {
				continue
			}
			if i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t' {
				return s[:i], s[i+1:], true
			}
		}
	}
	return "", "", false
}

func extractAnchor(s string) (string, string) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "&") {
		return "", s
	}
	rest := s[1:]
	i := 0
	for i < len(rest) && !strings.ContainsRune(" \t:[]{}#,", rune(rest[i])) {
		i++
	}
	return rest[:i], strings.TrimSpace(rest[i:])
}

func splitAliasName(s string) (string, string) {
	rest := s[1:]
	i := 0
	for i < len(rest) && !strings.ContainsRune(" \t,]}", rune(rest[i])) {
		i++
	}
	return rest[:i], rest[i:]
}

// stripComment removes a trailing comment from a scalar without quotes. It
// reports false when the text cannot be treated as a plain scalar.
func stripComment(s string) (string, bool) {
	if strings.HasPrefix(strings.TrimSpace(s), "'") || strings.HasPrefix(strings.TrimSpace(s), `"`) {
		return s, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimSpace(s[:i]), true
		}
	}
	return strings.TrimSpace(s), true
}
