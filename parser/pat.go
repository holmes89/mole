package parser

import (
	"github.com/holmes89/mole/ast"
	"github.com/holmes89/mole/token"
)

// parsePat parses a pattern. Later tasks add constructor application and ::.
func (p *parser) parsePat() (ast.Pat, error) {
	return p.parseAtomicPat()
}

// parseAtomicPat parses _, a variable, (), (p) and (p1, p2 ...).
func (p *parser) parseAtomicPat() (ast.Pat, error) {
	t := p.peek()
	node := ast.Node{P: t.Pos}
	switch {
	case t.Kind == token.SYMBOL && t.Text == "_":
		p.next()
		return &ast.PWild{Node: node}, nil
	case t.Kind == token.IDENT:
		p.next()
		return &ast.PVar{Node: node, Name: t.Text}, nil
	case t.Kind == token.SYMBOL && t.Text == "(":
		p.next()
		var elems []ast.Pat
		for !p.isSym(")") {
			pat, err := p.parsePat()
			if err != nil {
				return nil, err
			}
			elems = append(elems, pat)
			if p.isSym(")") {
				break
			}
			if err := p.expectSym(","); err != nil {
				return nil, err
			}
		}
		p.next()
		if len(elems) == 1 {
			return elems[0], nil
		}
		return &ast.PTuple{Node: node, Elems: elems}, nil
	}
	return nil, p.errorf(t, "expected pattern, found %s", describe(t))
}

// parseDec parses a declaration. Task 009 replaces this stub.
func (p *parser) parseDec() (ast.Dec, error) {
	return nil, p.errorf(p.peek(), "declarations not supported yet")
}
