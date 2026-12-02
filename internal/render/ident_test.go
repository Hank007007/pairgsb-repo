package render

import "testing"

func TestQuoteIdentMySQL(t *testing.T) {
	if got, want := QuoteIdent(MySQL, "total"), "`total`"; got != want {
		t.Fatalf("QuoteIdent(MySQL, total) = %s, want %s", got, want)
	}
}

func TestQuoteIdentKeepsName(t *testing.T) {
	for _, kind := range []Kind{Postgres, MySQL} {
		got := QuoteIdent(kind, "customer_id")
		if got == "" {
			t.Fatalf("QuoteIdent(%s, customer_id) is empty", kind)
		}
		if want := "customer_id"; !contains(got, want) {
			t.Fatalf("QuoteIdent(%s, customer_id) = %q, want it to contain %q", kind, got, want)
		}
	}
}

func contains(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
