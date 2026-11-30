// Package cbor implements the subset of CBOR (RFC 8949) needed by passfence's
// COSE key parsing and by the ceremony test vectors.
//
// Only definite-length items are supported. Decoding produces int64, []byte,
// string, []any, map[int64]any (or map[string]any when all keys are text),
// bool and nil. Indefinite-length items and tags are rejected.
package cbor

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

var (
	// ErrTruncated means the input ended before a complete item was decoded.
	ErrTruncated = errors.New("cbor: truncated input")
	// ErrUnsupported means the input used a feature this package does not handle.
	ErrUnsupported = errors.New("cbor: unsupported encoding")
	// ErrMalformed means the input violated the CBOR encoding rules.
	ErrMalformed = errors.New("cbor: malformed input")
)

const maxDepth = 32

// Unmarshal decodes exactly one CBOR item from data.
func Unmarshal(data []byte) (any, error) {
	v, rest, err := decodeItem(data, 0)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, fmt.Errorf("%w: %d trailing bytes", ErrMalformed, len(rest))
	}
	return v, nil
}

// UnmarshalPrefix decodes exactly one CBOR item from data and returns it
// together with the unconsumed trailing bytes. It lets callers locate the
// boundary of the first item in a concatenated CBOR byte string.
func UnmarshalPrefix(data []byte) (any, []byte, error) {
	return decodeItem(data, 0)
}

func decodeItem(data []byte, depth int) (any, []byte, error) {
	if depth > maxDepth {
		return nil, nil, fmt.Errorf("%w: nesting too deep", ErrMalformed)
	}
	if len(data) == 0 {
		return nil, nil, ErrTruncated
	}
	initial := data[0]
	major := initial >> 5
	minor := initial & 0x1f

	arg, rest, err := readArgument(data[1:], minor)
	if err != nil {
		return nil, nil, err
	}

	switch major {
	case 0: // unsigned integer
		return int64(arg), rest, nil
	case 1: // negative integer
		if arg > math.MaxInt64 {
			return nil, nil, fmt.Errorf("%w: negative integer overflow", ErrMalformed)
		}
		return -1 - int64(arg), rest, nil
	case 2: // byte string
		return readBytes(rest, arg)
	case 3: // text string
		b, rest, err := readBytes(rest, arg)
		if err != nil {
			return nil, nil, err
		}
		if !isValidUTF8(b) {
			return nil, nil, fmt.Errorf("%w: invalid utf-8 text", ErrMalformed)
		}
		return string(b), rest, nil
	case 4: // array
		if arg > uint64(len(rest)) {
			return nil, nil, ErrTruncated
		}
		out := make([]any, 0, arg)
		cur := rest
		for i := uint64(0); i < arg; i++ {
			var item any
			item, cur, err = decodeItem(cur, depth+1)
			if err != nil {
				return nil, nil, err
			}
			out = append(out, item)
		}
		return out, cur, nil
	case 5: // map
		return decodeMap(rest, arg, depth)
	case 6: // tag
		return nil, nil, fmt.Errorf("%w: tags are not supported", ErrUnsupported)
	case 7: // simple values and floats
		return decodeSimple(minor, arg, rest)
	default:
		return nil, nil, fmt.Errorf("%w: major type %d", ErrMalformed, major)
	}
}

func decodeMap(rest []byte, count uint64, depth int) (any, []byte, error) {
	if count > uint64(len(rest)) {
		return nil, nil, ErrTruncated
	}
	ints := make(map[int64]any, count)
	strs := make(map[string]any, count)
	var cur = rest
	var err error

	keys := make([]any, 0, count)
	vals := make([]any, 0, count)
	for i := uint64(0); i < count; i++ {
		var k, v any
		k, cur, err = decodeItem(cur, depth+1)
		if err != nil {
			return nil, nil, err
		}
		v, cur, err = decodeItem(cur, depth+1)
		if err != nil {
			return nil, nil, err
		}
		keys = append(keys, k)
		vals = append(vals, v)
	}

	allInts := true
	for _, k := range keys {
		if _, ok := k.(int64); !ok {
			allInts = false
			break
		}
	}
	if allInts {
		for i, k := range keys {
			ki := k.(int64)
			if _, dup := ints[ki]; dup {
				return nil, nil, fmt.Errorf("%w: duplicate map key %d", ErrMalformed, ki)
			}
			ints[ki] = vals[i]
		}
		return ints, cur, nil
	}

	for _, k := range keys {
		if _, ok := k.(string); !ok {
			return nil, nil, fmt.Errorf("%w: only integer or text map keys are supported", ErrUnsupported)
		}
	}
	for i, k := range keys {
		ks := k.(string)
		if _, dup := strs[ks]; dup {
			return nil, nil, fmt.Errorf("%w: duplicate map key %q", ErrMalformed, ks)
		}
		strs[ks] = vals[i]
	}
	return strs, cur, nil
}

func decodeSimple(minor byte, arg uint64, rest []byte) (any, []byte, error) {
	switch minor {
	case 20:
		return false, rest, nil
	case 21:
		return true, rest, nil
	case 22:
		return nil, rest, nil
	case 24, 25, 26, 27:
		// Additional simple values and IEEE floats are not needed by passfence.
		if minor == 24 {
			return nil, nil, fmt.Errorf("%w: unknown simple value %d", ErrUnsupported, arg)
		}
		return nil, nil, fmt.Errorf("%w: floating point is not supported", ErrUnsupported)
	default:
		return nil, nil, fmt.Errorf("%w: simple value %d", ErrUnsupported, minor)
	}
}

func readArgument(data []byte, minor byte) (uint64, []byte, error) {
	switch {
	case minor < 24:
		return uint64(minor), data, nil
	case minor == 24:
		if len(data) < 1 {
			return 0, nil, ErrTruncated
		}
		return uint64(data[0]), data[1:], nil
	case minor == 25:
		if len(data) < 2 {
			return 0, nil, ErrTruncated
		}
		return uint64(data[0])<<8 | uint64(data[1]), data[2:], nil
	case minor == 26:
		if len(data) < 4 {
			return 0, nil, ErrTruncated
		}
		return uint64(data[0])<<24 | uint64(data[1])<<16 | uint64(data[2])<<8 | uint64(data[3]), data[4:], nil
	case minor == 27:
		if len(data) < 8 {
			return 0, nil, ErrTruncated
		}
		var v uint64
		for i := 0; i < 8; i++ {
			v = v<<8 | uint64(data[i])
		}
		return v, data[8:], nil
	case minor == 31:
		return 0, nil, fmt.Errorf("%w: indefinite length", ErrUnsupported)
	default:
		return 0, nil, fmt.Errorf("%w: additional info %d", ErrMalformed, minor)
	}
}

func readBytes(data []byte, n uint64) ([]byte, []byte, error) {
	if n > uint64(len(data)) {
		return nil, nil, ErrTruncated
	}
	out := make([]byte, n)
	copy(out, data[:n])
	return out, data[n:], nil
}

func isValidUTF8(b []byte) bool {
	return len(b) == 0 || utf8Valid(b)
}

// Marshal encodes v as a single CBOR item. Supported values: int, int64,
// uint64, []byte, string, bool, nil, []any, map[int64]any, map[string]any and
// map[int]any.
func Marshal(v any) ([]byte, error) {
	var out []byte
	var err error
	out, err = encode(out, v, 0)
	return out, err
}

func encode(buf []byte, v any, depth int) ([]byte, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("%w: nesting too deep", ErrMalformed)
	}
	switch x := v.(type) {
	case nil:
		return append(buf, 0xf6), nil
	case bool:
		if x {
			return append(buf, 0xf5), nil
		}
		return append(buf, 0xf4), nil
	case int:
		return encodeSigned(buf, int64(x))
	case int64:
		return encodeSigned(buf, x)
	case uint64:
		return appendHead(buf, 0, x), nil
	case []byte:
		buf = appendHead(buf, 2, uint64(len(x)))
		return append(buf, x...), nil
	case string:
		buf = appendHead(buf, 3, uint64(len(x)))
		return append(buf, x...), nil
	case []any:
		buf = appendHead(buf, 4, uint64(len(x)))
		var err error
		for _, item := range x {
			buf, err = encode(buf, item, depth+1)
			if err != nil {
				return nil, err
			}
		}
		return buf, nil
	case map[int64]any:
		keys := make([]int64, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		buf = appendHead(buf, 5, uint64(len(keys)))
		var err error
		for _, k := range keys {
			buf, err = encodeSigned(buf, k)
			if err != nil {
				return nil, err
			}
			buf, err = encode(buf, x[k], depth+1)
			if err != nil {
				return nil, err
			}
		}
		return buf, nil
	case map[int]any:
		conv := make(map[int64]any, len(x))
		for k, val := range x {
			conv[int64(k)] = val
		}
		return encode(buf, conv, depth)
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf = appendHead(buf, 5, uint64(len(keys)))
		var err error
		for _, k := range keys {
			buf, err = encode(buf, k, depth+1)
			if err != nil {
				return nil, err
			}
			buf, err = encode(buf, x[k], depth+1)
			if err != nil {
				return nil, err
			}
		}
		return buf, nil
	default:
		return nil, fmt.Errorf("%w: cannot encode %T", ErrUnsupported, v)
	}
}

func encodeSigned(buf []byte, v int64) ([]byte, error) {
	if v >= 0 {
		return appendHead(buf, 0, uint64(v)), nil
	}
	return appendHead(buf, 1, uint64(-1-v)), nil
}

func appendHead(buf []byte, major byte, arg uint64) []byte {
	mt := major << 5
	switch {
	case arg < 24:
		return append(buf, mt|byte(arg))
	case arg <= math.MaxUint8:
		return append(buf, mt|24, byte(arg))
	case arg <= math.MaxUint16:
		return append(buf, mt|25, byte(arg>>8), byte(arg))
	case arg <= math.MaxUint32:
		return append(buf, mt|26, byte(arg>>24), byte(arg>>16), byte(arg>>8), byte(arg))
	default:
		return append(buf, mt|27,
			byte(arg>>56), byte(arg>>48), byte(arg>>40), byte(arg>>32),
			byte(arg>>24), byte(arg>>16), byte(arg>>8), byte(arg))
	}
}
