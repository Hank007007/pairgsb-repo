package naming

import (
	"strings"
	"testing"
)

func TestNormalizeHandleEquivalence(t *testing.T) {
	groups := [][]string{
		{"Stra\u00dfe", "STRASSE", "strasse"},
		{"\u0130stanbul", "i\u0307stanbul"},
		{"\uff21\uff2c\uff29\uff23\uff25", "alice"},
		{"ad\u200bmin", "admin"},
	}
	for _, group := range groups {
		want := NormalizeHandle(group[0])
		for _, handle := range group[1:] {
			if got := NormalizeHandle(handle); got != want {
				t.Errorf("NormalizeHandle(%q) = %q, want %q", handle, got, want)
			}
		}
	}
}

func TestIsReservedNormalizedVariants(t *testing.T) {
	for _, handle := range []string{
		"admin",
		"ADMIN",
		"\uff21\uff24\uff2d\uff29\uff2e", // full-width ＡＤＭＩＮ
		"ADM\u0130N",                     // capital dotted I
		"ad\u200bmin",                    // zero-width space
	} {
		if !IsReserved(handle) {
			t.Errorf("IsReserved(%q) = false, want true", handle)
		}
	}
}

func TestValidateHandleRejectsFormatAndBidi(t *testing.T) {
	for _, handle := range []string{
		"ad\u200bmin", // zero-width space
		"ali\u00adce", // soft hyphen
		"\ufeffalice", // byte-order mark
		"\u202ealice", // right-to-left override
	} {
		if err := ValidateHandle(handle); err == nil {
			t.Errorf("ValidateHandle(%q) = nil, want error", handle)
		}
	}
}

func TestValidateEmailDomainBoundaries(t *testing.T) {
	if err := ValidateEmailDomain("partner.com.", []string{"partner.com"}); err != nil {
		t.Errorf("trailing dot rejected: %v", err)
	}
	for _, domain := range []string{"notpartner.com", "sub.partner.com", "partner.com.extra"} {
		if err := ValidateEmailDomain(domain, []string{"partner.com"}); err == nil {
			t.Errorf("ValidateEmailDomain(%q) = nil, want error", domain)
		}
	}
}

func TestValidateEmailDomainIDNA(t *testing.T) {
	if err := ValidateEmailDomain("\u4f8b\u3048.jp", []string{"xn--r8jz45g.jp"}); err != nil {
		t.Errorf("unicode domain did not match A-label allowlist: %v", err)
	}
	if err := ValidateEmailDomain("xn--r8jz45g.jp", []string{"\u4f8b\u3048.jp"}); err != nil {
		t.Errorf("A-label domain did not match unicode allowlist: %v", err)
	}
}

func TestValidateEmailStoredForm(t *testing.T) {
	got, err := ValidateEmail("Bob@Partner.COM.", []string{"partner.com"})
	if err != nil {
		t.Fatalf("ValidateEmail: %v", err)
	}
	if got != "Bob@partner.com" {
		t.Errorf("ValidateEmail = %q, want Bob@partner.com", got)
	}
}

func TestLookupKeyUsesShareRules(t *testing.T) {
	first := LookupKey("Stra\u00dfe", AccountDomain)
	second := LookupKey("STRASSE", AccountDomain)
	if first != second {
		t.Errorf("LookupKey mismatch: %q != %q", first, second)
	}
	if !strings.HasPrefix(first, "strasse@") {
		t.Errorf("LookupKey = %q, want local part strasse", first)
	}
}

func TestValidHandleAllowsCombiningMarks(t *testing.T) {
	if err := ValidateHandle("cafe\u0301"); err != nil {
		t.Errorf("ValidateHandle combining mark = %v, want nil", err)
	}
}
