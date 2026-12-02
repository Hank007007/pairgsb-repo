package policy

import "testing"

func TestValidateNameAcceptsOrdinaryNames(t *testing.T) {
	for _, name := range []string{"customer_id", "amount2", "createdAt", "_hidden"} {
		if err := ValidateName(name); err != nil {
			t.Fatalf("ValidateName(%q) = %v, want nil", name, err)
		}
	}
}

func TestValidateNameRejectsSeparators(t *testing.T) {
	for _, name := range []string{"a;b", "a b", "a--b"} {
		if err := ValidateName(name); err == nil {
			t.Fatalf("ValidateName(%q) = nil, want error", name)
		}
	}
}

func TestValidateNameRejectsEmpty(t *testing.T) {
	if err := ValidateName(""); err == nil {
		t.Fatal("ValidateName(\"\") = nil, want error")
	}
}

func TestValidateNamesReportsFirstFailure(t *testing.T) {
	if err := ValidateNames([]string{"ok", "ok_2"}); err != nil {
		t.Fatalf("ValidateNames(valid) = %v, want nil", err)
	}
	if err := ValidateNames([]string{"ok", "bad name"}); err == nil {
		t.Fatal("ValidateNames(invalid) = nil, want error")
	}
}
