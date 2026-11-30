package render

import "testing"

func TestValidateNameAcceptsUpperAndRejectsLeadingDigit(t *testing.T) {
	if err := validateName("DB_PASSWORD"); err != nil {
		t.Fatalf("valid name rejected: %v", err)
	}
	if err := validateName("1BAD"); err == nil {
		t.Fatal("name starting with a digit was accepted")
	}
}
