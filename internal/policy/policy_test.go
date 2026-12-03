package policy

import "testing"

const permitAdmin = `permit(principal, action, resource) when { principal.roles.contains("role=admin") };`

func TestParseSinglePermit(t *testing.T) {
	p, err := Parse(permitAdmin)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(p.Rules) != 1 {
		t.Fatalf("got %d rules, want 1", len(p.Rules))
	}
	if p.Rules[0].Effect != Allow {
		t.Fatalf("rule effect = %v, want allow", p.Rules[0].Effect)
	}
}

func TestSinglePermitAllowsAdmin(t *testing.T) {
	p, err := Parse(permitAdmin)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	req := Request{
		Principal: Principal{Roles: []string{"role=admin"}},
		Action:    "approve",
		Resource:  "ticket:1",
	}
	if got := p.Eval(req); got != Allow {
		t.Fatalf("Eval = %v, want allow", got)
	}
}

func TestSinglePermitDeniesNonAdmin(t *testing.T) {
	p, err := Parse(permitAdmin)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	req := Request{
		Principal: Principal{Roles: []string{"role=agent"}},
		Action:    "approve",
		Resource:  "ticket:1",
	}
	if got := p.Eval(req); got != Deny {
		t.Fatalf("Eval = %v, want deny", got)
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	if _, err := Parse("this is not a policy"); err == nil {
		t.Fatal("Parse accepted garbage")
	}
}

func TestEmptyPolicyDenies(t *testing.T) {
	p, err := Parse("")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	req := Request{Principal: Principal{Roles: []string{"role=admin"}}}
	if got := p.Eval(req); got != Deny {
		t.Fatalf("Eval = %v, want deny", got)
	}
}

func TestTenantCondition(t *testing.T) {
	p, err := Parse(`permit(principal, action, resource) when { principal.tenant == "acme" };`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	inAcme := Request{Principal: Principal{Tenant: "acme"}}
	if got := p.Eval(inAcme); got != Allow {
		t.Fatalf("Eval in acme = %v, want allow", got)
	}

	inGlobex := Request{Principal: Principal{Tenant: "globex"}}
	if got := p.Eval(inGlobex); got != Deny {
		t.Fatalf("Eval in globex = %v, want deny", got)
	}
}
