package parser

import (
	"strconv"
	"strings"

	"github.com/holmes89/mole/ast"
	"github.com/holmes89/mole/lexer"
	"github.com/holmes89/mole/token"
)

// ParseExpr parses one expression and requires the end of input after it.
func ParseExpr(src string) (ast.Expr, error) {
	toks, err := lexer.Tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	e, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.Kind != token.EOF {
		return nil, p.errorf(t, "unexpected %s after expression", describe(t))
	}
	return e, nil
}

// unsupported keywords that may start or continue an expression.
var unsupported = map[string]bool{"case": true, "raise": true, "handle": true}

// parseExpr parses the forms that extend as far right as possible (if, fn),
// then an infix expression.
func (p *parser) parseExpr() (ast.Expr, error) {
	t := p.peek()
	if t.Kind == token.KEYWORD {
		switch {
		case t.Text == "if":
			return p.parseIf()
		case t.Text == "fn":
			return p.parseFn()
		case unsupported[t.Text]:
			return nil, p.errorf(t, "%s not supported", t.Text)
		}
	}
	e, err := p.parseBinary(1)
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.Kind == token.KEYWORD && unsupported[t.Text] {
		return nil, p.errorf(t, "%s not supported", t.Text)
	}
	return e, nil
}

func (p *parser) parseIf() (ast.Expr, error) {
	start := p.next()
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if err := p.expectKw("then"); err != nil {
		return nil, err
	}
	then, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if err := p.expectKw("else"); err != nil {
		return nil, err
	}
	els, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	return &ast.If{Node: ast.Node{P: start.Pos}, Cond: cond, Then: then, Else: els}, nil
}

func (p *parser) parseFn() (ast.Expr, error) {
	start := p.next()
	pat, err := p.parsePat()
	if err != nil {
		return nil, err
	}
	if err := p.expectSym("=>"); err != nil {
		return nil, err
	}
	body, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	return &ast.Fn{Node: ast.Node{P: start.Pos}, Arms: []ast.Arm{{Pat: pat, Body: body}}}, nil
}

// operatorLevel gives an infix operator's precedence (higher binds tighter),
// or 0 for a token that is not an infix operator.
func operatorLevel(t token.Token) int {
	switch t.Kind {
	case token.KEYWORD:
		switch t.Text {
		case "orelse":
			return 1
		case "andalso":
			return 2
		case "o":
			return 3
		case "div", "mod":
			return 7
		}
	case token.SYMBOL:
		switch t.Text {
		case "=", "<>", "<", ">", "<=", ">=":
			return 4
		case "::", "@":
			return 5
		case "+", "-", "^":
			return 6
		case "*":
			return 7
		}
	}
	return 0
}

func (p *parser) parseBinary(minLevel int) (ast.Expr, error) {
	left, err := p.parseApp()
	if err != nil {
		return nil, err
	}
	for {
		op := p.peek()
		level := operatorLevel(op)
		if level == 0 || level < minLevel {
			return left, nil
		}
		p.next()
		next := level + 1
		if level == 5 { // :: and @ are right associative
			next = level
		}
		right, err := p.parseBinary(next)
		if err != nil {
			return nil, err
		}
		node := ast.Node{P: op.Pos}
		switch op.Text {
		case "orelse":
			left = &ast.OrElse{Node: node, L: left, R: right}
		case "andalso":
			left = &ast.AndAlso{Node: node, L: left, R: right}
		default:
			left = &ast.App{
				Node: node,
				Fn:   &ast.Var{Node: node, Name: op.Text},
				Arg:  &ast.Tuple{Node: node, Elems: []ast.Expr{left, right}},
			}
		}
	}
}

// startsAtom reports whether t can begin an atomic expression.
func startsAtom(t token.Token) bool {
	switch t.Kind {
	case token.INT, token.STRING, token.IDENT, token.LONGID, token.CON:
		return true
	case token.SYMBOL:
		return t.Text == "(" || t.Text == "["
	case token.KEYWORD:
		return t.Text == "let"
	}
	return false
}

// parseApp parses an atom applied to zero or more atoms, left associative.
func (p *parser) parseApp() (ast.Expr, error) {
	e, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	for startsAtom(p.peek()) {
		arg, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		e = &ast.App{Node: ast.Node{P: e.Pos()}, Fn: e, Arg: arg}
	}
	return e, nil
}

func (p *parser) parseAtom() (ast.Expr, error) {
	t := p.peek()
	node := ast.Node{P: t.Pos}
	switch t.Kind {
	case token.INT:
		p.next()
		v, err := strconv.ParseInt(strings.Replace(t.Text, "~", "-", 1), 10, 64)
		if err != nil {
			return nil, p.errorf(t, "integer %s out of range", t.Text)
		}
		return &ast.IntLit{Node: node, Value: v}, nil
	case token.STRING:
		p.next()
		return &ast.StrLit{Node: node, Value: t.Text}, nil
	case token.IDENT, token.LONGID:
		p.next()
		return &ast.Var{Node: node, Name: t.Text}, nil
	case token.CON:
		p.next()
		return &ast.Con{Node: node, Name: t.Text}, nil
	case token.SYMBOL:
		if t.Text == "(" || t.Text == "[" {
			return p.parseDelimited()
		}
	case token.KEYWORD:
		if t.Text == "let" {
			return p.parseLet()
		}
		if unsupported[t.Text] {
			return nil, p.errorf(t, "%s not supported", t.Text)
		}
	}
	return nil, p.errorf(t, "expected expression, found %s", describe(t))
}

// parseDelimited parses (), (e), (e, e ...), (e; e ...), [] and [e, e ...].
func (p *parser) parseDelimited() (ast.Expr, error) {
	open := p.next()
	closing := ")"
	if open.Text == "[" {
		closing = "]"
	}
	node := ast.Node{P: open.Pos}
	var elems []ast.Expr
	sep := ""
	for !p.isSym(closing) {
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		elems = append(elems, e)
		if p.isSym(closing) {
			break
		}
		t := p.peek()
		if sep == "" && t.Kind == token.SYMBOL && (t.Text == "," || (t.Text == ";" && open.Text == "(")) {
			sep = t.Text
		}
		if err := p.expectSym(orDefault(sep, ",")); err != nil {
			return nil, p.errorf(t, "expected %q or %q, found %s", orDefault(sep, ","), closing, describe(t))
		}
	}
	p.next()
	switch {
	case open.Text == "[":
		return &ast.List{Node: node, Elems: elems}, nil
	case sep == ";":
		return &ast.Seq{Node: node, Exprs: elems}, nil
	case len(elems) == 1:
		return elems[0], nil
	}
	return &ast.Tuple{Node: node, Elems: elems}, nil
}

// parseLet parses let decs in e1; e2 ... end. Declarations may be separated
// by an optional ;.
func (p *parser) parseLet() (ast.Expr, error) {
	start := p.next()
	var decs []ast.Dec
	for !p.isKw("in") {
		if t := p.peek(); t.Kind == token.EOF {
			return nil, p.errorf(t, "expected %q, found end of input", "in")
		}
		d, err := p.parseDec()
		if err != nil {
			return nil, err
		}
		decs = append(decs, d)
		if p.isSym(";") {
			p.next()
		}
	}
	p.next()
	var body []ast.Expr
	for {
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		body = append(body, e)
		if !p.isSym(";") {
			break
		}
		p.next()
	}
	if err := p.expectKw("end"); err != nil {
		return nil, err
	}
	return &ast.Let{Node: ast.Node{P: start.Pos}, Decs: decs, Body: body}, nil
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
