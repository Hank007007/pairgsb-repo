package schema

import "testing"

func TestParseSimpleDocument(t *testing.T) {
	data := []byte(`{
		"tables": [
			{
				"name": "customers",
				"columns": [
					{"name": "customer_id", "type": "string", "not_null": true},
					{"name": "note", "type": "text", "default": "hello"}
				]
			}
		]
	}`)

	s, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(s.Tables) != 1 || len(s.Tables[0].Columns) != 2 {
		t.Fatalf("unexpected shape: %+v", s)
	}
	if s.Strict {
		t.Fatal("Parse enabled strict mode by itself")
	}
	if got := *s.Tables[0].Columns[1].Default; got != "hello" {
		t.Fatalf("default = %q, want hello", got)
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	if _, err := Parse([]byte(`{"tables": [], "surprise": true}`)); err == nil {
		t.Fatal("Parse with unknown field = nil error, want error")
	}
}

func TestValidateStrictAcceptsOrdinaryNames(t *testing.T) {
	s := &Schema{Strict: true, Tables: []Table{{
		Name:    "customers",
		Columns: []Column{{Name: "customer_id", Type: TypeString}},
	}}}
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateStrictRejectsSeparator(t *testing.T) {
	s := &Schema{Strict: true, Tables: []Table{{
		Name:    "customers",
		Columns: []Column{{Name: "bad name", Type: TypeString}},
	}}}
	if err := s.Validate(); err == nil {
		t.Fatal("Validate = nil, want error")
	}
}

func TestValidateNonStrictSkipsPolicy(t *testing.T) {
	s := &Schema{Tables: []Table{{
		Name:    "customers",
		Columns: []Column{{Name: "bad name", Type: TypeString}},
	}}}
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}
