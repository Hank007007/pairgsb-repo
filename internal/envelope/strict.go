package envelope

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"

	"tagloom/internal/limits"
)

// ErrDuplicateMember is returned when a JSON object contains two members
// with the same name. The rule applies at every nesting level, including the
// envelope top level (docs/envelope-format.md §3.1).
var ErrDuplicateMember = errors.New("envelope: duplicate JSON member name")

type jsonNodeType int

const (
	jsonObject jsonNodeType = iota
	jsonArray
	jsonString
	jsonNumber
	jsonBool
	jsonNull
)

type jsonMember struct {
	name string
	val  *jsonNode
}

// jsonNode is a strict JSON value tree. Number literals are kept verbatim so
// large integers never pass through IEEE-754 float64 (§3.4).
type jsonNode struct {
	typ  jsonNodeType
	str  string
	num  string
	flag bool
	obj  []jsonMember
	arr  []*jsonNode
}

// parseJSONTree parses exactly one complete JSON value from r. It rejects
// duplicate member names at every object level and preserves number text.
//
// When budget is non-nil every visited value consumes one node and every
// object/array enters one depth level; the root value is depth 1, matching
// the depth scale in docs/intake-limits.md §2.1.
func parseJSONTree(r io.Reader, budget *limits.Budget) (*jsonNode, error) {
	dec := json.NewDecoder(r)
	dec.UseNumber()

	node, err := parseJSONValue(dec, budget)
	if err != nil {
		return nil, err
	}

	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("%w: trailing data after JSON value", ErrMalformedEnvelope)
		}
		return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	return node, nil
}

func parseJSONValue(dec *json.Decoder, budget *limits.Budget) (*jsonNode, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	if budget != nil {
		if err := budget.ConsumeNode(); err != nil {
			return nil, err
		}
	}

	switch token := tok.(type) {
	case json.Delim:
		switch token {
		case '{':
			if budget != nil {
				if err := budget.EnterDepth(); err != nil {
					return nil, err
				}
			}
			node := &jsonNode{typ: jsonObject}
			seen := make(map[string]struct{})
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("%w: object member name is not a string", ErrMalformedEnvelope)
				}
				if _, duplicated := seen[key]; duplicated {
					return nil, errors.Join(
						ErrMalformedEnvelope,
						fmt.Errorf("%w: %q", ErrDuplicateMember, key),
					)
				}
				seen[key] = struct{}{}
				child, err := parseJSONValue(dec, budget)
				if err != nil {
					return nil, err
				}
				node.obj = append(node.obj, jsonMember{name: key, val: child})
			}
			end, err := dec.Token()
			if err != nil {
				return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
			}
			if delim, ok := end.(json.Delim); !ok || delim != '}' {
				return nil, fmt.Errorf("%w: unexpected object terminator", ErrMalformedEnvelope)
			}
			if budget != nil {
				budget.LeaveDepth()
			}
			return node, nil
		case '[':
			if budget != nil {
				if err := budget.EnterDepth(); err != nil {
					return nil, err
				}
			}
			node := &jsonNode{typ: jsonArray}
			for dec.More() {
				child, err := parseJSONValue(dec, budget)
				if err != nil {
					return nil, err
				}
				node.arr = append(node.arr, child)
			}
			end, err := dec.Token()
			if err != nil {
				return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
			}
			if delim, ok := end.(json.Delim); !ok || delim != ']' {
				return nil, fmt.Errorf("%w: unexpected array terminator", ErrMalformedEnvelope)
			}
			if budget != nil {
				budget.LeaveDepth()
			}
			return node, nil
		default:
			return nil, fmt.Errorf("%w: unexpected delimiter %q", ErrMalformedEnvelope, token)
		}
	case string:
		return &jsonNode{typ: jsonString, str: token}, nil
	case json.Number:
		return &jsonNode{typ: jsonNumber, num: token.String()}, nil
	case bool:
		return &jsonNode{typ: jsonBool, flag: token}, nil
	case nil:
		return &jsonNode{typ: jsonNull}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported JSON token %T", ErrMalformedEnvelope, tok)
	}
}

// writeCanonical emits the §5.2 canonical form: object members sorted by
// byte order, no insignificant whitespace, JSON string escaping without HTML
// expansion, numbers verbatim and array order preserved.
func writeCanonical(buf *bytes.Buffer, node *jsonNode) error {
	switch node.typ {
	case jsonObject:
		members := node.obj
		sort.SliceStable(members, func(i, j int) bool {
			return members[i].name < members[j].name
		})
		buf.WriteByte('{')
		for i, member := range members {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeCanonicalString(buf, member.name)
			buf.WriteByte(':')
			if err := writeCanonical(buf, member.val); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	case jsonArray:
		buf.WriteByte('[')
		for i, child := range node.arr {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonical(buf, child); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case jsonString:
		writeCanonicalString(buf, node.str)
	case jsonNumber:
		buf.WriteString(node.num)
	case jsonBool:
		if node.flag {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case jsonNull:
		buf.WriteString("null")
	default:
		return fmt.Errorf("envelope: cannot canonicalize node type %d", node.typ)
	}
	return nil
}

// writeCanonicalString appends a JSON-encoded string using RFC 8259 escaping
// and never escapes HTML characters.
func writeCanonicalString(buf *bytes.Buffer, s string) {
	buf.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if c < 0x20 {
				fmt.Fprintf(buf, `\u%04x`, c)
			} else {
				buf.WriteByte(c)
			}
		}
	}
	buf.WriteByte('"')
}

// isNonNegativeIntegerLiteral reports whether text is a JSON integer literal
// with no sign, decimal point or exponent (docs/envelope-format.md §3.3).
func isNonNegativeIntegerLiteral(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return true
}
