package session

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ParseClaims decodes the top-level claim object of an inflated payload.
func ParseClaims(data []byte) (map[string]any, error) {
	text := strings.TrimSpace(string(data))
	if len(text) < 2 || text[0] != '{' || text[len(text)-1] != '}' || !utf8.ValidString(text) {
		return nil, fmt.Errorf("%w: payload is not a JSON object", ErrInvalidClaim)
	}
	body := text[1 : len(text)-1]
	sc := &claimScanner{src: body}
	claims := make(map[string]any)
	for {
		sc.skipSpace()
		if sc.eof() {
			break
		}
		key, err := sc.readKey()
		if err != nil {
			return nil, err
		}
		sc.skipSpace()
		if sc.eof() || sc.src[sc.pos] != ':' {
			return nil, fmt.Errorf("%w: expected ':' after %q", ErrInvalidClaim, key)
		}
		sc.pos++
		sc.skipSpace()
		raw, err := sc.readValue()
		if err != nil {
			return nil, err
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("%w: value of %q", ErrInvalidClaim, key)
		}
		if _, exists := claims[key]; exists {
			return nil, fmt.Errorf("%w: duplicate claim %q", ErrInvalidClaim, key)
		}
		claims[key] = value
		sc.skipSpace()
		if sc.eof() {
			break
		}
		if sc.src[sc.pos] != ',' {
			return nil, fmt.Errorf("%w: expected ',' after %q", ErrInvalidClaim, key)
		}
		sc.pos++
	}
	return claims, nil
}

type claimScanner struct {
	src string
	pos int
}

func (s *claimScanner) eof() bool { return s.pos >= len(s.src) }

func (s *claimScanner) skipSpace() {
	for !s.eof() {
		switch s.src[s.pos] {
		case ' ', '\t', '\r', '\n':
			s.pos++
		default:
			return
		}
	}
}

func (s *claimScanner) readKey() (string, error) {
	if s.eof() || s.src[s.pos] != '"' {
		return "", fmt.Errorf("%w: expected claim name", ErrInvalidClaim)
	}
	raw, err := s.readString()
	if err != nil {
		return "", err
	}
	var key string
	if err := json.Unmarshal(raw, &key); err != nil {
		return "", fmt.Errorf("%w: claim name", ErrInvalidClaim)
	}
	return key, nil
}

func (s *claimScanner) readString() (json.RawMessage, error) {
	start := s.pos
	s.pos++
	escaped := false
	for !s.eof() {
		c := s.src[s.pos]
		s.pos++
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' {
			escaped = true
			continue
		}
		if c == '"' {
			return json.RawMessage(s.src[start:s.pos]), nil
		}
	}
	return nil, fmt.Errorf("%w: unterminated string", ErrInvalidClaim)
}

func (s *claimScanner) readValue() (json.RawMessage, error) {
	start := s.pos
	depth := 0
	for !s.eof() {
		c := s.src[s.pos]
		switch c {
		case '"':
			if _, err := s.readString(); err != nil {
				return nil, err
			}
			if depth == 0 {
				return json.RawMessage(s.src[start:s.pos]), nil
			}
		case '{', '[':
			depth++
			s.pos++
		case '}', ']':
			if depth == 0 {
				return nil, fmt.Errorf("%w: unbalanced value", ErrInvalidClaim)
			}
			depth--
			s.pos++
			if depth == 0 {
				return json.RawMessage(s.src[start:s.pos]), nil
			}
		case ',':
			if depth == 0 {
				return json.RawMessage(s.src[start:s.pos]), nil
			}
			s.pos++
		default:
			s.pos++
		}
	}
	if depth != 0 || s.pos == start {
		return nil, fmt.Errorf("%w: unterminated value", ErrInvalidClaim)
	}
	return json.RawMessage(s.src[start:s.pos]), nil
}
