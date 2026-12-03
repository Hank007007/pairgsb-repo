package filter

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// SyntaxError reports malformed filter JSON.
type SyntaxError struct {
	Offset int
	Msg    string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("filter: syntax error at byte %d: %s", e.Offset, e.Msg)
}

type scanner struct {
	data []byte
	pos  int
}

func (s *scanner) skipSpace() {
	for s.pos < len(s.data) {
		switch s.data[s.pos] {
		case ' ', '\t', '\n', '\r':
			s.pos++
		default:
			return
		}
	}
}

func (s *scanner) errf(format string, args ...any) error {
	return &SyntaxError{Offset: s.pos, Msg: fmt.Sprintf(format, args...)}
}

// DecodeFilter parses a filter document from its JSON wire form.
//
// Key order is preserved exactly as it appeared on the wire.
func DecodeFilter(data []byte) (*Value, error) {
	s := &scanner{data: data}
	s.skipSpace()
	v, err := s.decodeValue()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (s *scanner) decodeValue() (*Value, error) {
	s.skipSpace()
	if s.pos >= len(s.data) {
		return nil, s.errf("unexpected end of input")
	}
	switch c := s.data[s.pos]; {
	case c == '{':
		return s.decodeObject()
	case c == '[':
		return s.decodeArray()
	case c == '"':
		str, err := s.decodeString()
		if err != nil {
			return nil, err
		}
		return &Value{Kind: String, Str: str}, nil
	case c == 't':
		if err := s.expectLiteral("true"); err != nil {
			return nil, err
		}
		return &Value{Kind: Bool, Bool: true}, nil
	case c == 'f':
		if err := s.expectLiteral("false"); err != nil {
			return nil, err
		}
		return &Value{Kind: Bool, Bool: false}, nil
	case c == 'n':
		if err := s.expectLiteral("null"); err != nil {
			return nil, err
		}
		return &Value{Kind: Null}, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return s.decodeNumber()
	default:
		return nil, s.errf("unexpected character %q", c)
	}
}

func (s *scanner) expectLiteral(lit string) error {
	if !strings.HasPrefix(string(s.data[s.pos:]), lit) {
		return s.errf("invalid literal")
	}
	s.pos += len(lit)
	return nil
}

func (s *scanner) decodeObject() (*Value, error) {
	s.pos++ // '{'
	v := &Value{Kind: Object}
	s.skipSpace()
	if s.pos < len(s.data) && s.data[s.pos] == '}' {
		s.pos++
		return v, nil
	}
	for {
		s.skipSpace()
		if s.pos >= len(s.data) || s.data[s.pos] != '"' {
			return nil, s.errf("expected object key")
		}
		key, err := s.decodeString()
		if err != nil {
			return nil, err
		}
		s.skipSpace()
		if s.pos >= len(s.data) || s.data[s.pos] != ':' {
			return nil, s.errf("expected ':' after object key")
		}
		s.pos++
		val, err := s.decodeValue()
		if err != nil {
			return nil, err
		}
		v.Members = append(v.Members, Member{Key: key, Value: val})
		s.skipSpace()
		if s.pos >= len(s.data) {
			return nil, s.errf("unexpected end of input in object")
		}
		switch s.data[s.pos] {
		case ',':
			s.pos++
		case '}':
			s.pos++
			return v, nil
		default:
			return nil, s.errf("expected ',' or '}' in object")
		}
	}
}

func (s *scanner) decodeArray() (*Value, error) {
	s.pos++ // '['
	v := &Value{Kind: Array}
	s.skipSpace()
	if s.pos < len(s.data) && s.data[s.pos] == ']' {
		s.pos++
		return v, nil
	}
	for {
		item, err := s.decodeValue()
		if err != nil {
			return nil, err
		}
		v.Items = append(v.Items, item)
		s.skipSpace()
		if s.pos >= len(s.data) {
			return nil, s.errf("unexpected end of input in array")
		}
		switch s.data[s.pos] {
		case ',':
			s.pos++
		case ']':
			s.pos++
			return v, nil
		default:
			return nil, s.errf("expected ',' or ']' in array")
		}
	}
}

func (s *scanner) decodeString() (string, error) {
	s.pos++ // opening quote
	var b strings.Builder
	for {
		if s.pos >= len(s.data) {
			return "", s.errf("unterminated string")
		}
		c := s.data[s.pos]
		switch {
		case c == '"':
			s.pos++
			return b.String(), nil
		case c == '\\':
			s.pos++
			if s.pos >= len(s.data) {
				return "", s.errf("unterminated escape")
			}
			esc := s.data[s.pos]
			s.pos++
			switch esc {
			case '"':
				b.WriteByte('"')
			case '\\':
				b.WriteByte('\\')
			case '/':
				b.WriteByte('/')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'u':
				r, err := s.decodeHex4()
				if err != nil {
					return "", err
				}
				if utf16.IsSurrogate(r) {
					if s.pos+1 < len(s.data) && s.data[s.pos] == '\\' && s.data[s.pos+1] == 'u' {
						s.pos += 2
						r2, err := s.decodeHex4()
						if err != nil {
							return "", err
						}
						r = utf16.DecodeRune(r, r2)
					} else {
						r = utf8.RuneError
					}
				}
				b.WriteRune(r)
			default:
				return "", s.errf("invalid escape \\%c", esc)
			}
		case c < 0x20:
			return "", s.errf("unescaped control character in string")
		default:
			b.WriteByte(c)
			s.pos++
		}
	}
}

func (s *scanner) decodeHex4() (rune, error) {
	if s.pos+4 > len(s.data) {
		return 0, s.errf("short \\u escape")
	}
	n, err := strconv.ParseUint(string(s.data[s.pos:s.pos+4]), 16, 32)
	if err != nil {
		return 0, s.errf("invalid \\u escape")
	}
	s.pos += 4
	return rune(n), nil
}

func (s *scanner) decodeNumber() (*Value, error) {
	start := s.pos
	if s.pos < len(s.data) && s.data[s.pos] == '-' {
		s.pos++
	}
	for s.pos < len(s.data) {
		c := s.data[s.pos]
		if (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
			s.pos++
			continue
		}
		break
	}
	lit := string(s.data[start:s.pos])
	if _, err := strconv.ParseFloat(lit, 64); err != nil {
		return nil, &SyntaxError{Offset: start, Msg: "invalid number"}
	}
	return &Value{Kind: Number, Num: lit}, nil
}
