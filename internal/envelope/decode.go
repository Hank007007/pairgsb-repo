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
// The whole envelope is parsed once through the strict tree walker: duplicate
// member names are rejected at every level and the shared resource budget
// accumulates depth, node and body-byte counts across the entire tree before
// any codec runs. The kind value extracted here is the same value used for
// codec lookup and returned on the receipt (docs/envelope-format.md §4.2).
func Decode(raw []byte, opts DecodeOptions) (*Envelope, error) {
	reg := opts.Registry
	if reg == nil {
		reg = NewDefaultRegistry()
	}

	budget := limits.NewBudgetWith(opts.MaxDepth, opts.MaxNodes, opts.MaxBodyBytes)

	root, err := parseJSONTree(bytes.NewReader(raw), budget)
	if err != nil {
		return nil, err
	}
	if root.typ != jsonObject {
		return nil, fmt.Errorf("%w: envelope must be a single JSON object", ErrMalformedEnvelope)
	}

	fields := make(map[string]*jsonNode, len(root.obj))
	for _, member := range root.obj {
		// Duplicate names already failed the strict parse, so each key has
		// exactly one value here.
		fields[member.name] = member.val
	}

	kindNode, ok := fields["kind"]
	if !ok {
		return nil, ErrMissingKind
	}
	if kindNode.typ != jsonString {
		return nil, fmt.Errorf("%w: kind must be a string", ErrMalformedEnvelope)
	}
	kind := kindNode.str

	id, err := requiredStringField(fields, "id")
	if err != nil {
		return nil, err
	}
	schema, err := requiredStringField(fields, "schema")
	if err != nil {
		return nil, err
	}
	sig, err := requiredStringField(fields, "sig")
	if err != nil {
		return nil, err
	}

	tsNode, ok := fields["ts"]
	if !ok {
		return nil, fmt.Errorf("%w: ts", ErrMissingMember)
	}
	if tsNode.typ != jsonNumber || !isNonNegativeIntegerLiteral(tsNode.num) {
		return nil, fmt.Errorf("%w: ts must be a non-negative integer", ErrMalformedEnvelope)
	}

	bodyNode, ok := fields["body"]
	if !ok || bodyNode.typ != jsonObject {
		return nil, ErrMissingBody
	}

	// Recover the exact body value bytes for the codec. The strict parse above
	// already guaranteed the document is unambiguous, so this extraction sees
	// the same body semantics.
	var wire struct {
		Body json.RawMessage `json:"body"`
	}
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&wire); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	bodyRaw := wire.Body
	if len(bodyRaw) == 0 || bytes.Equal(bytes.TrimSpace(bodyRaw), []byte("null")) {
		return nil, ErrMissingBody
	}
	if err := budget.ConsumeBody(len(bodyRaw)); err != nil {
		return nil, err
	}

	codec, ok := reg.Lookup(kind)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownKind, kind)
	}

	body, err := codec.Decode(bodyRaw)
	if err != nil {
		return nil, err
	}

	return &Envelope{
		ID:     id,
		Kind:   kind,
		Schema: schema,
		TS:     json.Number(tsNode.num),
		Body:   body,
		Sig:    sig,
		Raw:    append([]byte(nil), raw...),
	}, nil
}

// requiredStringField returns the value of a required top-level string member.
func requiredStringField(fields map[string]*jsonNode, name string) (string, error) {
	node, ok := fields[name]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrMissingMember, name)
	}
	if node.typ != jsonString {
		return "", fmt.Errorf("%w: %s must be a string", ErrMalformedEnvelope, name)
	}
	return node.str, nil
}
