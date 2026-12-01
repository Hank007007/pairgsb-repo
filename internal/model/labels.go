package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

var (
	errLabelObject      = errors.New("labels must be a JSON object")
	errLabelValueString = errors.New("label values must be strings")
	errDuplicateLabel   = errors.New("duplicate label name")
)

// Label is a single name/value pair attached to a sample.
type Label struct {
	Name  string
	Value string
}

// Labels is an ordered list of labels. The order follows the order in which
// the calling SDK wrote the pairs in the JSON object it pushed.
type Labels []Label

// UnmarshalJSON decodes a JSON object of string valued label pairs while
// keeping the order in which the pairs were written.
func (ls *Labels) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return errLabelObject
	}
	out := make(Labels, 0, 4)
	seen := make(map[string]struct{}, 4)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := keyTok.(string)
		if !ok {
			return errLabelObject
		}
		if _, dup := seen[key]; dup {
			return fmt.Errorf("%w: %s", errDuplicateLabel, key)
		}
		valTok, err := dec.Token()
		if err != nil {
			return err
		}
		val, ok := valTok.(string)
		if !ok {
			return errLabelValueString
		}
		seen[key] = struct{}{}
		out = append(out, Label{Name: key, Value: val})
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	*ls = out
	return nil
}

// MarshalJSON encodes the labels back into a JSON object, preserving order.
func (ls Labels) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, l := range ls {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, err := json.Marshal(l.Name)
		if err != nil {
			return nil, err
		}
		val, err := json.Marshal(l.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(val)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// Get returns the value of the first label with the given name and whether it
// was present.
func (ls Labels) Get(name string) (string, bool) {
	for _, l := range ls {
		if l.Name == name {
			return l.Value, true
		}
	}
	return "", false
}

// Canonicalize returns the labels in the shape used when building a series
// key and when laying out a sample line.
func Canonicalize(labels Labels) Labels {
	folded := make(Labels, 0, len(labels))
	seen := make(map[string]int, len(labels))
	for _, l := range labels {
		if idx, ok := seen[l.Name]; ok {
			folded[idx] = Label{Name: l.Name, Value: l.Value}
			continue
		}
		seen[l.Name] = len(folded)
		folded = append(folded, Label{Name: l.Name, Value: l.Value})
	}
	sort.SliceStable(folded, func(i, j int) bool {
		return folded[i].Name < folded[j].Name
	})
	return folded
}

// SortLabels returns a copy of labels ordered by label name, comparing the
// names byte by byte.
func SortLabels(labels Labels) Labels {
	out := make(Labels, len(labels))
	copy(out, labels)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}
