package parser

import (
	"fmt"

	"github.com/holmes89/mole/token"
)

// Error is a parse error at a source position.
type Error struct {
	Pos token.Pos
	Msg string
}

func (e Error) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Pos.Line, e.Pos.Col, e.Msg)
}

type parser struct {
	toks []token.Token
	pos  int
}

func (p *parser) peek() token.Token {
	if p.pos >= len(p.toks) {
		return token.Token{Kind: token.EOF}
	}
	return p.toks[p.pos]
}

func (p *parser) next() token.Token {
	t := p.peek()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *parser) isSym(text string) bool {
	t := p.peek()
	return t.Kind == token.SYMBOL && t.Text == text
}

func (p *parser) isKw(text string) bool {
	t := p.peek()
	return t.Kind == token.KEYWORD && t.Text == text
}

func (p *parser) errorf(t token.Token, format string, args ...any) error {
	return Error{Pos: t.Pos, Msg: fmt.Sprintf(format, args...)}
}

// describe names a token for error messages.
func describe(t token.Token) string {
	if t.Kind == token.EOF {
		return "end of input"
	}
	return fmt.Sprintf("%q", t.Text)
}

func (p *parser) expectSym(text string) error {
	if !p.isSym(text) {
		return p.errorf(p.peek(), "expected %q, found %s", text, describe(p.peek()))
	}
	p.next()
	return nil
}

func (p *parser) expectKw(text string) error {
	if !p.isKw(text) {
		return p.errorf(p.peek(), "expected %q, found %s", text, describe(p.peek()))
	}
	p.next()
	return nil
}
