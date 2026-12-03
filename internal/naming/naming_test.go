package naming

import (
	"strings"
	"testing"
)

func TestNormalizeHandle(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"  Alice  ", "alice"},
		{"Team-42", "team-42"},
		{"café", "café"},
	}
	for _, tc := range cases {
		if got := NormalizeHandle(tc.in); got != tc.want {
			t.Errorf("NormalizeHandle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLookupKey(t *testing.T) {
	got := LookupKey("Alice", "ACCOUNTS.FOLDLATCH.TEST.")
	want := "alice@accounts.foldlatch.test"
	if got != want {
		t.Errorf("LookupKey = %q, want %q", got, want)
	}
}

func TestCanonicalDomain(t *testing.T) {
	got := CanonicalDomain("Accounts.Foldlatch.Test.")
	want := "accounts.foldlatch.test"
	if got != want {
		t.Errorf("CanonicalDomain = %q, want %q", got, want)
	}
}

func TestValidateHandleAccepts(t *testing.T) {
	for _, handle := range []string{"alice", "team-42", "café", "ops.team"} {
		if err := ValidateHandle(handle); err != nil {
			t.Errorf("ValidateHandle(%q) = %v, want nil", handle, err)
		}
	}
}

func TestValidateHandleRejects(t *testing.T) {
	cases := []struct {
		name   string
		handle string
	}{
		{"empty", ""},
		{"tab", "ali\tce"},
		{"newline", "ali\nce"},
		{"too long", strings.Repeat("a", MaxHandleRunes+1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateHandle(tc.handle); err == nil {
				t.Errorf("ValidateHandle(%q) = nil, want error", tc.handle)
			}
		})
	}
}

func TestValidateEmailDomainAllows(t *testing.T) {
	partners := []string{"partner.com", "example.org"}
	for _, domain := range []string{"partner.com", "Partner.COM", "example.org"} {
		if err := ValidateEmailDomain(domain, partners); err != nil {
			t.Errorf("ValidateEmailDomain(%q) = %v, want nil", domain, err)
		}
	}
}

func TestValidateEmailDomainRejects(t *testing.T) {
	partners := []string{"partner.com"}
	for _, domain := range []string{"", "evil.com", "partner.org"} {
		if err := ValidateEmailDomain(domain, partners); err == nil {
			t.Errorf("ValidateEmailDomain(%q) = nil, want error", domain)
		}
	}
}

func TestIsReserved(t *testing.T) {
	for _, handle := range []string{"admin", "Support", "ROOT"} {
		if !IsReserved(handle) {
			t.Errorf("IsReserved(%q) = false, want true", handle)
		}
	}
	for _, handle := range []string{"alice", "administratorx"} {
		if IsReserved(handle) {
			t.Errorf("IsReserved(%q) = true, want false", handle)
		}
	}
}
