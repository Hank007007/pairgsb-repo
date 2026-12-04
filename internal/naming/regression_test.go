package naming

import "testing"

func TestNormalizeHandleDocumentedOrder(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Stra\u00dfe", "strasse"},
		{"STRASSE", "strasse"},
		{"\u1e9e", "ss"},
		{"\uff21\uff24\uff2d\uff29\uff2e", "admin"},
		{"ad\u200bmin", "admin"},
		{"ad\u00admin", "admin"},
		{"\ufeffadmin", "admin"},
		{"\u0130stanbul", "i\u0307stanbul"},
		{"i\u0307stanbul", "i\u0307stanbul"},
		{"ADM\u0130N", "admi\u0307n"},
		{"cafe\u0301", "caf\u00e9"},
	}
	for _, tc := range cases {
		if got := NormalizeHandle(tc.in); got != tc.want {
			t.Errorf("NormalizeHandle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLookupKeyFoldsEquivalentHandles(t *testing.T) {
	pairs := [][2]string{
		{"Stra\u00dfe", "STRASSE"},
		{"\uff21\uff2c\uff29\uff23\uff25", "alice"},
		{"\u0130stanbul", "i\u0307stanbul"},
		{"\u1e9e", "ss"},
	}
	for _, pair := range pairs {
		first := LookupKey(pair[0], AccountDomain)
		second := LookupKey(pair[1], AccountDomain)
		if first != second {
			t.Errorf("equivalent handles %q and %q produced keys %q and %q", pair[0], pair[1], first, second)
		}
	}
}

func TestIsReservedUsesNormalizedKey(t *testing.T) {
	for _, handle := range []string{
		"admin",
		"AdMiN",
		"\uff21\uff24\uff2d\uff29\uff2e",
		"ADM\u0130N",
		"ad\u200bmin",
	} {
		if !IsReserved(handle) {
			t.Errorf("IsReserved(%q) = false, want true", handle)
		}
	}
	for _, handle := range []string{"alice", "administratorx", "ADM\u0130NX"} {
		if IsReserved(handle) {
			t.Errorf("IsReserved(%q) = true, want false", handle)
		}
	}
}

func TestValidateHandleRejectsFormatCharacters(t *testing.T) {
	for _, handle := range []string{
		"ad\u200bmin",
		"ad\ufeffmin",
		"ad\u00admin",
		"a\u202eb",
	} {
		if err := ValidateHandle(handle); err == nil {
			t.Errorf("ValidateHandle(%q) = nil, want error", handle)
		}
	}
}

func TestValidateEmailDomainWholeName(t *testing.T) {
	partners := []string{"partner.com", "example.org"}
	for _, domain := range []string{
		"partner.com",
		"PARTNER.COM",
		"partner.com.",
		" Partner.COM. ",
	} {
		if err := ValidateEmailDomain(domain, partners); err != nil {
			t.Errorf("ValidateEmailDomain(%q) = %v, want nil", domain, err)
		}
	}
	for _, domain := range []string{
		"notpartner.com",
		"sub.partner.com",
		"evilpartner.com",
		"partner.org",
		"partner.com..",
	} {
		if err := ValidateEmailDomain(domain, partners); err == nil {
			t.Errorf("ValidateEmailDomain(%q) = nil, want error", domain)
		}
	}
}

func TestValidateEmailDomainIDNALabels(t *testing.T) {
	partners := []string{"xn--bcher-kva.com"}
	if err := ValidateEmailDomain("b\u00fccher.com", partners); err != nil {
		t.Errorf("ValidateEmailDomain unicode form = %v, want nil", err)
	}
	if err := ValidateEmailDomain("xn--bcher-kva.com", partners); err != nil {
		t.Errorf("ValidateEmailDomain A-label form = %v, want nil", err)
	}
}

func TestParseEmailNormalizesLikeRegistration(t *testing.T) {
	email, err := ParseEmail("BOB@Partner.COM.")
	if err != nil {
		t.Fatalf("ParseEmail: %v", err)
	}
	if got := email.String(); got != "bob@partner.com" {
		t.Errorf("normalized email = %q, want bob@partner.com", got)
	}
}
