package render

import "testing"

func TestRenderDefaultPlainValue(t *testing.T) {
	for _, kind := range []Kind{Postgres, MySQL} {
		if got, want := RenderDefault(kind, "hello"), "'hello'"; got != want {
			t.Fatalf("RenderDefault(%s, hello) = %s, want %s", kind, got, want)
		}
	}
}

func TestRenderDefaultDoublesSingleQuotes(t *testing.T) {
	for _, kind := range []Kind{Postgres, MySQL} {
		if got, want := RenderDefault(kind, "it's"), "'it''s'"; got != want {
			t.Fatalf("RenderDefault(%s, it's) = %s, want %s", kind, got, want)
		}
	}
}

func TestRenderDefaultEmpty(t *testing.T) {
	if got, want := RenderDefault(Postgres, ""), "''"; got != want {
		t.Fatalf("RenderDefault(Postgres, \"\") = %s, want %s", got, want)
	}
}
