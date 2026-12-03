package envelope

import (
	"bytes"
	"encoding/json"
	"fmt"

	"tagloom/internal/limits"
)

// Decode parses a wire envelope and decodes its body through the codec
// registered for its kind.
//
// The kind is located with a short streaming scan that stops at the first
// kind member, so the common path does not walk the whole envelope just to
// learn the kind. The body is then walked with the resource budget before the
// codec runs.
func Decode(raw []byte, opts DecodeOptions) (*Envelope, error) {
	reg := opts.Registry
	if reg == nil {
		reg = NewDefaultRegistry()
	}

	kind, err := scanKind(raw)
	if err != nil {
		return nil, err
	}
	if kind == "" {
		return nil, ErrMissingKind
	}

	var wire struct {
		ID     string          `json:"id"`
		Kind   string          `json:"kind"`
		Schema string          `json:"schema"`
		TS     json.Number     `json:"ts"`
		Body   json.RawMessage `json:"body"`
		Sig    string          `json:"sig"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&wire); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	if len(wire.Body) == 0 || bytes.Equal(bytes.TrimSpace(wire.Body), []byte("null")) {
		return nil, ErrMissingBody
	}

	codec, ok := reg.Lookup(lowerKind(kind))
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownKind, kind)
	}

	budget := limits.NewBudgetWith(opts.MaxDepth, opts.MaxNodes, opts.MaxBodyBytes)
	body, err := decodeBody(budget, codec, wire.Body, 1)
	if err != nil {
		return nil, err
	}

	return &Envelope{
		ID:     wire.ID,
		Kind:   kind,
		Schema: wire.Schema,
		TS:     wire.TS,
		Body:   body,
		Sig:    wire.Sig,
		Raw:    append([]byte(nil), raw...),
	}, nil
}

// scanKind streams through the envelope members and returns the first kind it
// meets. Scanning stops as soon as that member has been read.
func scanKind(raw []byte) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	tok, err := dec.Token()
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	open, ok := tok.(json.Delim)
	if !ok || open != '{' {
		return "", fmt.Errorf("%w: envelope must be a JSON object", ErrMalformedEnvelope)
	}

	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return "", fmt.Errorf("%w: object member name is not a string", ErrMalformedEnvelope)
		}
		if key == "kind" {
			valueTok, err := dec.Token()
			if err != nil {
				return "", fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
			}
			kind, ok := valueTok.(string)
			if !ok {
				return "", fmt.Errorf("%w: kind must be a string", ErrMalformedEnvelope)
			}
			return kind, nil
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return "", fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
		}
	}
	return "", nil
}

// decodeBody accounts for one body value against the budget, walks its
// children and, at the top level, hands the bytes to the codec.
func decodeBody(budget *limits.Budget, codec Codec, raw json.RawMessage, level int) (any, error) {
	if level == 1 {
		if err := budget.EnterDepth(); err != nil {
			return nil, err
		}
	}
	if err := budget.ConsumeNode(); err != nil {
		return nil, err
	}

	children, err := childValues(raw)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		if _, err := decodeBody(limits.NewBudget(), nil, child, level+1); err != nil {
			return nil, err
		}
	}

	if level == 1 && codec != nil {
		return codec.Decode(raw)
	}
	return raw, nil
}

// childValues returns the raw JSON values nested directly inside an object or
// array. Scalar values have no children.
func childValues(raw json.RawMessage) ([]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil, nil
	}

	var children []json.RawMessage
	switch delim {
	case '{':
		for dec.More() {
			if _, err := dec.Token(); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
			}
			var child json.RawMessage
			if err := dec.Decode(&child); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
			}
			children = append(children, child)
		}
	case '[':
		for dec.More() {
			var child json.RawMessage
			if err := dec.Decode(&child); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
			}
			children = append(children, child)
		}
	default:
		return nil, nil
	}
	if _, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	return children, nil
}
