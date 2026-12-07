package parser

import (
	"github.com/holmes89/mole/ast"
	"github.com/holmes89/mole/lexer"
	"github.com/holmes89/mole/token"
)

// Parse parses a program: declarations and expressions, each ending in ;.
// A bare expression e becomes val it = e.
func Parse(src string) ([]ast.Dec, error) {
	toks, err := lexer.Tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	var decs []ast.Dec
	for p.peek().Kind != token.EOF {
		var d ast.Dec
		if startsDec(p.peek()) {
			d, err = p.parseDec()
		} else {
			t := p.peek()
			var e ast.Expr
			e, err = p.parseExpr()
			d = &ast.ValDec{Node: ast.Node{P: t.Pos}, Pat: &ast.PVar{Node: ast.Node{P: t.Pos}, Name: "it"}, Expr: e}
		}
		if err != nil {
			return nil, err
		}
		if err := p.expectSym(";"); err != nil {
			return nil, err
		}
		decs = append(decs, d)
	}
	return decs, nil
}

func startsDec(t token.Token) bool {
	if t.Kind != token.KEYWORD {
		return false
	}
	switch t.Text {
	case "val", "fun", "datatype", "exception":
		return true
	}
	return false
}

// parseDec parses val pat = e and fun name apat ... = e.
func (p *parser) parseDec() (ast.Dec, error) {
	t := p.peek()
	node := ast.Node{P: t.Pos}
	if t.Kind != token.KEYWORD {
		return nil, p.errorf(t, "expected declaration, found %s", describe(t))
	}
	switch t.Text {
	case "val":
		p.next()
		pat, err := p.parsePat()
		if err != nil {
			return nil, err
		}
		if err := p.expectSym("="); err != nil {
			return nil, err
		}
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &ast.ValDec{Node: node, Pat: pat, Expr: e}, nil
	case "fun":
		p.next()
		name := p.peek()
		if name.Kind != token.IDENT {
			return nil, p.errorf(name, "expected function name, found %s", describe(name))
		}
		p.next()
		var pats []ast.Pat
		for !p.isSym("=") {
			pat, err := p.parseAtomicPat()
			if err != nil {
				return nil, err
			}
			pats = append(pats, pat)
		}
		if len(pats) == 0 {
			return nil, p.errorf(p.peek(), "function %s needs at least one parameter", name.Text)
		}
		p.next()
		body, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &ast.FunDec{Node: node, Name: name.Text, Clauses: []ast.Clause{{Pats: pats, Body: body}}}, nil
	case "datatype", "exception":
		return nil, p.errorf(t, "%s not supported", t.Text)
	}
	return nil, p.errorf(t, "expected declaration, found %s", describe(t))
}
