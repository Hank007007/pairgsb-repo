package role

import (
	"reflect"
	"testing"
)

func TestExpandSinglePrincipal(t *testing.T) {
	r := Role{
		PrincipalTemplates: []string{"{user}"},
		MaxTTL:             "1h",
		AllowPTY:           true,
	}
	got := Expand(r, "alice", []string{"payments"})
	want := []string{"alice"}
	if !reflect.DeepEqual(got.Principals, want) {
		t.Fatalf("principals = %v, want %v", got.Principals, want)
	}
	if got.PermitPTY != "yes" {
		t.Fatalf("permit-pty = %q, want yes", got.PermitPTY)
	}
}
