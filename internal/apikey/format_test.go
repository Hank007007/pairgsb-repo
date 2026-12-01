package apikey

import "testing"

func TestParse(t *testing.T) {
	k, err := Parse("km_prod_abcdefgh_abcdefghijklmnopqrstuvwxyzABCDEF")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if k.Env != "prod" {
		t.Fatalf("env = %q", k.Env)
	}
	if k.ID != "abcdefgh" {
		t.Fatalf("id = %q", k.ID)
	}
	if k.Secret != "abcdefghijklmnopqrstuvwxyzABCDEF" {
		t.Fatalf("secret = %q", k.Secret)
	}
}
