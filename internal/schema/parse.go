package schema

import (
	"fmt"
	"hash/fnv"
	"os"
	"strconv"
)

// SubjectRef is one allowed subject form in a relation declaration.
type SubjectRef struct {
	Type     string
	Relation string
	Wildcard bool
}

func (r SubjectRef) String() string {
	if r.Wildcard {
		return r.Type + ":*"
	}
	if r.Relation != "" {
		return r.Type + "#" + r.Relation
	}
	return r.Type
}

// RelationDef is a relation declared on an object type.
type RelationDef struct {
	Name    string
	Allowed []SubjectRef
}

// Expr is a permission expression node.
type Expr interface {
	exprNode()
}

// RelationExpr references a relation on the current object.
type RelationExpr struct{ Relation string }

// ComputedExpr follows Relation and then evaluates Permission on the reached
// object.
type ComputedExpr struct {
	Relation   string
	Permission string
}

// UnionExpr is the union of two expressions.
type UnionExpr struct {
	Left  Expr
	Right Expr
}

// ExclusionExpr subtracts Exclude from Base.
type ExclusionExpr struct {
	Base    Expr
	Exclude Expr
}

func (*RelationExpr) exprNode()  {}
func (*ComputedExpr) exprNode()  {}
func (*UnionExpr) exprNode()     {}
func (*ExclusionExpr) exprNode() {}

// PermissionDef is a named permission and its expression.
type PermissionDef struct {
	Name string
	Expr Expr
}

// TypeDef is one object type.
type TypeDef struct {
	Name        string
	Relations   map[string]*RelationDef
	Permissions map[string]*PermissionDef
}

// DefaultMaxDepth is used when a schema does not declare maxDepth.
const DefaultMaxDepth = 20

// Schema is a parsed schema document.
type Schema struct {
	Types    map[string]*TypeDef
	MaxDepth int
	Version  string
	Source   string
}

// Type returns the definition for name.
func (s *Schema) Type(name string) (*TypeDef, bool) {
	td, ok := s.Types[name]
	return td, ok
}

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokNewline
	tokIdent
	tokInt
	tokLBrace
	tokRBrace
	tokColon
	tokPipe
	tokPlus
	tokHash
	tokStar
	tokArrow
)

type token struct {
	kind tokenKind
	text string
	pos  int
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == '-' || c == '.'
}

func lex(src string) ([]token, error) {
	var toks []token
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\n':
			toks = append(toks, token{tokNewline, "\n", i})
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '{':
			toks = append(toks, token{tokLBrace, "{", i})
			i++
		case c == '}':
			toks = append(toks, token{tokRBrace, "}", i})
			i++
		case c == ':':
			toks = append(toks, token{tokColon, ":", i})
			i++
		case c == '|':
			toks = append(toks, token{tokPipe, "|", i})
			i++
		case c == '+':
			toks = append(toks, token{tokPlus, "+", i})
			i++
		case c == '#':
			toks = append(toks, token{tokHash, "#", i})
			i++
		case c == '*':
			toks = append(toks, token{tokStar, "*", i})
			i++
		case c == '-' && i+1 < len(src) && src[i+1] == '>':
			toks = append(toks, token{tokArrow, "->", i})
			i += 2
		case c >= '0' && c <= '9':
			start := i
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
			}
			toks = append(toks, token{tokInt, src[start:i], start})
		case isIdentStart(c):
			start := i
			for i < len(src) {
				if isIdentPart(src[i]) {
					if src[i] == '-' && i+1 < len(src) && src[i+1] == '>' {
						break
					}
					i++
					continue
				}
				break
			}
			toks = append(toks, token{tokIdent, src[start:i], start})
		default:
			return nil, fmt.Errorf("schema: unexpected character %q at offset %d", string(c), i)
		}
	}
	toks = append(toks, token{tokEOF, "", len(src)})
	return toks, nil
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) next() token {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}

func (p *parser) skipNewlines() {
	for p.peek().kind == tokNewline {
		p.next()
	}
}

func (p *parser) expect(kind tokenKind, what string) (token, error) {
	t := p.peek()
	if t.kind != kind {
		return token{}, fmt.Errorf("schema: expected %s at offset %d, found %q", what, t.pos, t.text)
	}
	return p.next(), nil
}

func (p *parser) expectIdentToken(what string) (string, error) {
	t, err := p.expect(tokIdent, what)
	if err != nil {
		return "", err
	}
	return t.text, nil
}

func (p *parser) expectWord(word string) error {
	t := p.peek()
	if t.kind != tokIdent || t.text != word {
		return fmt.Errorf("schema: expected %q at offset %d, found %q", word, t.pos, t.text)
	}
	p.next()
	return nil
}

// Parse parses a schema document.
func Parse(src string) (*Schema, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	s := &Schema{Types: make(map[string]*TypeDef), Source: src}

	for {
		p.skipNewlines()
		t := p.peek()
		if t.kind == tokEOF {
			break
		}
		if t.kind != tokIdent {
			return nil, fmt.Errorf("schema: unexpected %q at offset %d", t.text, t.pos)
		}
		switch t.text {
		case "maxDepth":
			p.next()
			nt, err := p.expect(tokInt, "maxDepth value")
			if err != nil {
				return nil, err
			}
			v, err := strconv.Atoi(nt.text)
			if err != nil {
				return nil, fmt.Errorf("schema: invalid maxDepth %q", nt.text)
			}
			s.MaxDepth = v
		case "type":
			td, err := p.parseType()
			if err != nil {
				return nil, err
			}
			if _, dup := s.Types[td.Name]; dup {
				return nil, fmt.Errorf("schema: duplicate type %q", td.Name)
			}
			s.Types[td.Name] = td
		default:
			return nil, fmt.Errorf("schema: unexpected keyword %q at offset %d", t.text, t.pos)
		}
	}

	if s.MaxDepth == 0 {
		s.MaxDepth = DefaultMaxDepth
	}
	if s.MaxDepth < 0 {
		return nil, fmt.Errorf("schema: maxDepth must be positive")
	}
	if err := validateRefs(s); err != nil {
		return nil, err
	}
	s.Version = versionOf(src)
	return s, nil
}

// LoadFile parses the schema stored at path.
func LoadFile(path string) (*Schema, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(b))
}

func versionOf(src string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(src))
	return fmt.Sprintf("%x", h.Sum64())
}

func (p *parser) parseType() (*TypeDef, error) {
	p.next() // type
	name, err := p.expectIdentToken("type name")
	if err != nil {
		return nil, err
	}
	p.skipNewlines()
	if _, err := p.expect(tokLBrace, "{"); err != nil {
		return nil, err
	}
	td := &TypeDef{
		Name:        name,
		Relations:   make(map[string]*RelationDef),
		Permissions: make(map[string]*PermissionDef),
	}
	for {
		p.skipNewlines()
		t := p.peek()
		if t.kind == tokRBrace {
			p.next()
			break
		}
		if t.kind == tokEOF {
			return nil, fmt.Errorf("schema: unterminated type %q", name)
		}
		if t.kind != tokIdent {
			return nil, fmt.Errorf("schema: unexpected %q in type %q", t.text, name)
		}
		switch t.text {
		case "relation":
			rel, err := p.parseRelation()
			if err != nil {
				return nil, err
			}
			if err := checkDeclared(td, rel.Name); err != nil {
				return nil, err
			}
			td.Relations[rel.Name] = rel
		case "permission":
			perm, err := p.parsePermission()
			if err != nil {
				return nil, err
			}
			if err := checkDeclared(td, perm.Name); err != nil {
				return nil, err
			}
			td.Permissions[perm.Name] = perm
		default:
			return nil, fmt.Errorf("schema: unexpected keyword %q in type %q", t.text, name)
		}
	}
	p.skipNewlines()
	return td, nil
}

func checkDeclared(td *TypeDef, name string) error {
	if _, ok := td.Relations[name]; ok {
		return fmt.Errorf("schema: %q already declared as a relation on %q", name, td.Name)
	}
	if _, ok := td.Permissions[name]; ok {
		return fmt.Errorf("schema: %q already declared as a permission on %q", name, td.Name)
	}
	return nil
}

func (p *parser) parseRelation() (*RelationDef, error) {
	p.next() // relation
	name, err := p.expectIdentToken("relation name")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokColon, ":"); err != nil {
		return nil, err
	}
	rel := &RelationDef{Name: name}
	for {
		ref, err := p.parseSubjectRef()
		if err != nil {
			return nil, err
		}
		rel.Allowed = append(rel.Allowed, ref)
		if p.peek().kind == tokPipe {
			p.next()
			continue
		}
		break
	}
	if err := p.endStatement(); err != nil {
		return nil, err
	}
	return rel, nil
}

func (p *parser) parseSubjectRef() (SubjectRef, error) {
	typ, err := p.expectIdentToken("subject type")
	if err != nil {
		return SubjectRef{}, err
	}
	ref := SubjectRef{Type: typ}
	switch p.peek().kind {
	case tokColon:
		p.next()
		if _, err := p.expect(tokStar, "*"); err != nil {
			return SubjectRef{}, err
		}
		ref.Wildcard = true
	case tokHash:
		p.next()
		rel, err := p.expectIdentToken("subject relation")
		if err != nil {
			return SubjectRef{}, err
		}
		ref.Relation = rel
	}
	return ref, nil
}

func (p *parser) parsePermission() (*PermissionDef, error) {
	p.next() // permission
	name, err := p.expectIdentToken("permission name")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokColon, ":"); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if err := p.endStatement(); err != nil {
		return nil, err
	}
	return &PermissionDef{Name: name, Expr: expr}, nil
}

func (p *parser) endStatement() error {
	t := p.peek()
	switch t.kind {
	case tokNewline:
		p.next()
		return nil
	case tokRBrace, tokEOF:
		return nil
	default:
		return fmt.Errorf("schema: unexpected %q at offset %d after statement", t.text, t.pos)
	}
}

func (p *parser) parseExpr() (Expr, error) {
	base, err := p.parseUnion()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind == tokIdent && t.text == "but_not" {
		p.next()
		exclude, err := p.parseUnion()
		if err != nil {
			return nil, err
		}
		return &ExclusionExpr{Base: base, Exclude: exclude}, nil
	}
	return base, nil
}

func (p *parser) parseUnion() (Expr, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokPlus {
		p.next()
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = &UnionExpr{Left: left, Right: right}
	}
	return left, nil
}

func (p *parser) parseTerm() (Expr, error) {
	name, err := p.expectIdentToken("relation or permission")
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tokArrow {
		p.next()
		perm, err := p.expectIdentToken("permission after ->")
		if err != nil {
			return nil, err
		}
		return &ComputedExpr{Relation: name, Permission: perm}, nil
	}
	return &RelationExpr{Relation: name}, nil
}

func validateRefs(s *Schema) error {
	names := make([]string, 0, len(s.Types))
	for name := range s.Types {
		names = append(names, name)
	}
	for _, name := range names {
		td := s.Types[name]
		pnames := make([]string, 0, len(td.Permissions))
		for pn := range td.Permissions {
			pnames = append(pnames, pn)
		}
		for _, pn := range pnames {
			if err := validateExpr(s, td, td.Permissions[pn].Expr); err != nil {
				return fmt.Errorf("schema: permission %s.%s: %w", td.Name, pn, err)
			}
		}
	}
	return nil
}

func validateExpr(s *Schema, td *TypeDef, e Expr) error {
	switch ex := e.(type) {
	case *RelationExpr:
		if _, ok := td.Relations[ex.Relation]; !ok {
			return fmt.Errorf("unknown relation %q", ex.Relation)
		}
		return nil
	case *ComputedExpr:
		rel, ok := td.Relations[ex.Relation]
		if !ok {
			return fmt.Errorf("unknown relation %q", ex.Relation)
		}
		for _, allowed := range rel.Allowed {
			if allowed.Wildcard || allowed.Relation != "" {
				continue
			}
			target, ok := s.Types[allowed.Type]
			if !ok {
				return fmt.Errorf("relation %q references unknown type %q", ex.Relation, allowed.Type)
			}
			if _, ok := target.Permissions[ex.Permission]; !ok {
				return fmt.Errorf("type %q has no permission %q", allowed.Type, ex.Permission)
			}
		}
		return nil
	case *UnionExpr:
		if err := validateExpr(s, td, ex.Left); err != nil {
			return err
		}
		return validateExpr(s, td, ex.Right)
	case *ExclusionExpr:
		if err := validateExpr(s, td, ex.Base); err != nil {
			return err
		}
		return validateExpr(s, td, ex.Exclude)
	default:
		return fmt.Errorf("unknown expression node %T", e)
	}
}
