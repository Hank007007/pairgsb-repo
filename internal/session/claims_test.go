package session

import (
	"testing"
)

func TestParseClaimsSimple(t *testing.T) {
	claims, err := ParseClaims([]byte(`{"sub":"alice","tenant":"acme","iat":1700000000}`))
	if err != nil {
		t.Fatalf("ParseClaims: %v", err)
	}
	if claims["sub"] != "alice" || claims["tenant"] != "acme" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
	if claims["iat"] != float64(1700000000) {
		t.Fatalf("iat = %#v", claims["iat"])
	}
}

func TestParseClaimsNested(t *testing.T) {
	claims, err := ParseClaims([]byte(`{"sub":"alice","roles":["admin","ops"],"meta":{"region":"eu","flags":[1,2]}}`))
	if err != nil {
		t.Fatalf("ParseClaims: %v", err)
	}
	meta, ok := claims["meta"].(map[string]any)
	if !ok {
		t.Fatalf("meta = %#v", claims["meta"])
	}
	if meta["region"] != "eu" {
		t.Fatalf("meta.region = %#v", meta["region"])
	}
	roles, ok := claims["roles"].([]any)
	if !ok || len(roles) != 2 || roles[0] != "admin" {
		t.Fatalf("roles = %#v", claims["roles"])
	}
}

func TestParseClaimsRejectsNonObject(t *testing.T) {
	if _, err := ParseClaims([]byte(`["a","b"]`)); err == nil {
		t.Fatal("expected error for array payload")
	}
	if _, err := ParseClaims([]byte(`not json`)); err == nil {
		t.Fatal("expected error for garbage payload")
	}
}

func TestParseClaimsEmptyObject(t *testing.T) {
	claims, err := ParseClaims([]byte(`{}`))
	if err != nil {
		t.Fatalf("ParseClaims: %v", err)
	}
	if len(claims) != 0 {
		t.Fatalf("expected empty map, got %#v", claims)
	}
}
