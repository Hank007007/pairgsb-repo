package apikey

import "testing"

func TestParse(t *testing.T) {
	k, err := Parse("km_prod_h7k2m9qz_a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if k.Env != "prod" {
		t.Fatalf("env = %q", k.Env)
	}
	if k.ID != "h7k2m9qz" {
		t.Fatalf("id = %q", k.ID)
	}
	if k.Secret != "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6" {
		t.Fatalf("secret = %q", k.Secret)
	}
}
