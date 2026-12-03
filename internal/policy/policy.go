package policy

import (
	"fmt"
	"strings"
)

// Effect is the outcome of evaluating a policy.
type Effect int

const (
	// Deny is the zero value: nothing matched, or a forbid rule matched.
	Deny Effect = iota
	// Allow means at least one permit rule matched and no forbid rule did.
	Allow
)

func (e Effect) String() string {
	if e == Allow {
		return "allow"
	}
	return "deny"
}

// Request is the triple a policy is evaluated against.
type Request struct {
	Principal Principal
	Action    string
	Resource  string
}

// Principal is the current view of a session's labels.
type Principal struct {
	Roles  []string
	Tenant string
}

// HasRole reports whether the principal carries the exact label.
func (p Principal) HasRole(label string) bool {
	for _, l := range p.Roles {
		if l == label {
			return true
		}
	}
	return false
}

// Rule is one permit or forbid statement.
type Rule struct {
	Effect    Effect
	Condition Expr
	Source    string
}

// Policy is a parsed policy file.
type Policy struct {
	Rules []Rule
}

// Parse compiles a policy file.
func Parse(src string) (*Policy, error) {
	p := &Policy{}
	for _, stmt := range splitStatements(src) {
		rule, err := parseRule(stmt)
		if err != nil {
			return nil, err
		}
		p.Rules = append(p.Rules, rule)
	}
	return p, nil
}

// Eval returns the effect of p on req.
//
// Rules combine as described in docs/reconcile.md section 6.3: any matching
// forbid wins, otherwise any matching permit allows, otherwise deny.
func (p *Policy) Eval(req Request) Effect {
	if p == nil {
		return Deny
	}
	allowed := false
	for _, r := range p.Rules {
		if !r.Condition.Eval(req) {
			continue
		}
		if r.Effect == Deny {
			return Deny
		}
		allowed = true
	}
	if allowed {
		return Allow
	}
	return Deny
}

// Expr is a boolean expression in the policy DSL.
type Expr interface {
	Eval(req Request) bool
}

type literal bool

func (l literal) Eval(Request) bool { return bool(l) }

type notExpr struct{ inner Expr }

func (n notExpr) Eval(req Request) bool { return !n.inner.Eval(req) }

type andExpr struct{ left, right Expr }

func (a andExpr) Eval(req Request) bool { return a.left.Eval(req) && a.right.Eval(req) }

type orExpr struct{ left, right Expr }

func (o orExpr) Eval(req Request) bool { return o.left.Eval(req) || o.right.Eval(req) }

type containsExpr struct{ label string }

func (c containsExpr) Eval(req Request) bool { return req.Principal.HasRole(c.label) }

type tenantExpr struct{ name string }

func (t tenantExpr) Eval(req Request) bool { return req.Principal.Tenant == t.name }

type actionExpr struct{ name string }

func (a actionExpr) Eval(req Request) bool { return req.Action == a.name }

type resourceExpr struct{ name string }

func (r resourceExpr) Eval(req Request) bool { return req.Resource == r.name }

// --- parser ---------------------------------------------------------------

func splitStatements(src string) []string {
	var out []string
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		b.WriteString(line)
		b.WriteString(" ")
		if strings.HasSuffix(line, ";") {
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		}
	}
	if rest := strings.TrimSpace(b.String()); rest != "" {
		out = append(out, rest)
	}
	return out
}

func parseRule(stmt string) (Rule, error) {
	stmt = strings.TrimSuffix(strings.TrimSpace(stmt), ";")
	stmt = strings.TrimSpace(stmt)

	effect := Deny
	rest := ""
	switch {
	case strings.HasPrefix(stmt, "permit"):
		effect = Allow
		rest = strings.TrimPrefix(stmt, "permit")
	case strings.HasPrefix(stmt, "forbid"):
		effect = Deny
		rest = strings.TrimPrefix(stmt, "forbid")
	default:
		return Rule{}, fmt.Errorf("policy: rule does not start with permit or forbid: %q", stmt)
	}

	rest = strings.TrimSpace(rest)
	if !strings.HasPrefix(rest, "(") {
		return Rule{}, fmt.Errorf("policy: expected scope list in %q", stmt)
	}
	close := strings.Index(rest, ")")
	if close < 0 {
		return Rule{}, fmt.Errorf("policy: unterminated scope list in %q", stmt)
	}
	scopes := strings.Split(rest[1:close], ",")
	for i := range scopes {
		scopes[i] = strings.TrimSpace(scopes[i])
	}
	want := []string{"principal", "action", "resource"}
	if len(scopes) != len(want) {
		return Rule{}, fmt.Errorf("policy: scope list must be %v, got %v", want, scopes)
	}
	for i := range want {
		if scopes[i] != want[i] {
			return Rule{}, fmt.Errorf("policy: scope list must be %v, got %v", want, scopes)
		}
	}

	rest = strings.TrimSpace(rest[close+1:])
	if !strings.HasPrefix(rest, "when") {
		return Rule{}, fmt.Errorf("policy: expected when clause in %q", stmt)
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "when"))
	if !strings.HasPrefix(rest, "{") || !strings.HasSuffix(rest, "}") {
		return Rule{}, fmt.Errorf("policy: malformed when block in %q", stmt)
	}
	cond := strings.TrimSpace(rest[1 : len(rest)-1])
	if cond == "" {
		return Rule{}, fmt.Errorf("policy: empty when block in %q", stmt)
	}

	toks, err := lex(cond)
	if err != nil {
		return Rule{}, err
	}
	expr, err := parseExpr(toks)
	if err != nil {
		return Rule{}, err
	}
	return Rule{Effect: effect, Condition: expr, Source: stmt}, nil
}

type tokKind int

const (
	tokIdent tokKind = iota
	tokString
	tokLParen
	tokRParen
	tokNot
	tokAnd
	tokOr
	tokDot
	tokEQ
)

type tok struct {
	kind tokKind
	text string
}

func lex(s string) ([]tok, error) {
	var out []tok
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '(':
			out = append(out, tok{kind: tokLParen, text: "("})
			i++
		case c == ')':
			out = append(out, tok{kind: tokRParen, text: ")"})
			i++
		case c == '.':
			out = append(out, tok{kind: tokDot, text: "."})
			i++
		case c == '"':
			j := i + 1
			for j < len(s) && s[j] != '"' {
				j++
			}
			if j >= len(s) {
				return nil, fmt.Errorf("policy: unterminated string in %q", s)
			}
			out = append(out, tok{kind: tokString, text: s[i+1 : j]})
			i = j + 1
		case c == '=' && i+1 < len(s) && s[i+1] == '=':
			out = append(out, tok{kind: tokEQ, text: "=="})
			i += 2
		case c == '!':
			out = append(out, tok{kind: tokNot, text: "!"})
			i++
		case c == '&' && i+1 < len(s) && s[i+1] == '&':
			out = append(out, tok{kind: tokAnd, text: "&&"})
			i += 2
		case c == '|' && i+1 < len(s) && s[i+1] == '|':
			out = append(out, tok{kind: tokOr, text: "||"})
			i += 2
		case isIdentStart(c):
			j := i
			for j < len(s) && isIdentPart(s[j]) {
				j++
			}
			out = append(out, tok{kind: tokIdent, text: s[i:j]})
			i = j
		default:
			return nil, fmt.Errorf("policy: unexpected character %q in %q", string(c), s)
		}
	}
	return out, nil
}

func isIdentStart(c byte) bool {
	return c == '_' || c == ':' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == '-' || c == '='
}

type parser struct {
	toks []tok
	pos  int
}

func parseExpr(toks []tok) (Expr, error) {
	p := &parser{toks: toks}
	e, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		return nil, fmt.Errorf("policy: trailing tokens in condition")
	}
	return e, nil
}

func (p *parser) peek() (tok, bool) {
	if p.pos >= len(p.toks) {
		return tok{}, false
	}
	return p.toks[p.pos], true
}

func (p *parser) parseOr() (Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokOr {
			return left, nil
		}
		p.pos++
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = orExpr{left: left, right: right}
	}
}

func (p *parser) parseAnd() (Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokAnd {
			return left, nil
		}
		p.pos++
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = andExpr{left: left, right: right}
	}
}

func (p *parser) parseUnary() (Expr, error) {
	t, ok := p.peek()
	if !ok {
		return nil, fmt.Errorf("policy: unexpected end of condition")
	}
	if t.kind == tokNot {
		p.pos++
		inner, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return notExpr{inner: inner}, nil
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (Expr, error) {
	t, ok := p.peek()
	if !ok {
		return nil, fmt.Errorf("policy: unexpected end of condition")
	}
	if t.kind == tokLParen {
		p.pos++
		inner, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		close, ok := p.peek()
		if !ok || close.kind != tokRParen {
			return nil, fmt.Errorf("policy: missing closing parenthesis")
		}
		p.pos++
		return inner, nil
	}
	if t.kind != tokIdent {
		return nil, fmt.Errorf("policy: unexpected token %q", t.text)
	}
	p.pos++

	switch t.text {
	case "true":
		return literal(true), nil
	case "false":
		return literal(false), nil
	case "principal":
		return p.parsePrincipal()
	case "action":
		return p.parseComparison("action")
	case "resource":
		return p.parseComparison("resource")
	}
	return nil, fmt.Errorf("policy: unknown identifier %q", t.text)
}

func (p *parser) parsePrincipal() (Expr, error) {
	dot, ok := p.peek()
	if !ok || dot.kind != tokDot {
		return nil, fmt.Errorf("policy: expected . after principal")
	}
	p.pos++
	field, ok := p.peek()
	if !ok || field.kind != tokIdent {
		return nil, fmt.Errorf("policy: expected field after principal.")
	}
	p.pos++

	switch field.text {
	case "roles":
		if err := p.expect(tokDot, "."); err != nil {
			return nil, err
		}
		if err := p.expectIdent("contains"); err != nil {
			return nil, err
		}
		if err := p.expect(tokLParen, "("); err != nil {
			return nil, err
		}
		arg, ok := p.peek()
		if !ok || arg.kind != tokString {
			return nil, fmt.Errorf("policy: contains expects a quoted label")
		}
		p.pos++
		if err := p.expect(tokRParen, ")"); err != nil {
			return nil, err
		}
		return containsExpr{label: arg.text}, nil
	case "tenant":
		if err := p.expect(tokEQ, "=="); err != nil {
			return nil, err
		}
		val, ok := p.peek()
		if !ok || val.kind != tokString {
			return nil, fmt.Errorf("policy: tenant comparison expects a quoted name")
		}
		p.pos++
		return tenantExpr{name: val.text}, nil
	}
	return nil, fmt.Errorf("policy: unknown principal field %q", field.text)
}

func (p *parser) parseComparison(which string) (Expr, error) {
	if err := p.expect(tokEQ, "=="); err != nil {
		return nil, err
	}
	val, ok := p.peek()
	if !ok || val.kind != tokString {
		return nil, fmt.Errorf("policy: %s comparison expects a quoted name", which)
	}
	p.pos++
	if which == "action" {
		return actionExpr{name: val.text}, nil
	}
	return resourceExpr{name: val.text}, nil
}

func (p *parser) expect(k tokKind, what string) error {
	t, ok := p.peek()
	if !ok || t.kind != k {
		return fmt.Errorf("policy: expected %q", what)
	}
	p.pos++
	return nil
}

func (p *parser) expectIdent(name string) error {
	t, ok := p.peek()
	if !ok || t.kind != tokIdent || t.text != name {
		return fmt.Errorf("policy: expected %q", name)
	}
	p.pos++
	return nil
}
