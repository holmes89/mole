package lexer

import (
	"fmt"
	"strings"

	"github.com/holmes89/mole/token"
)

// Error is a lexing error. Incomplete is true when more input could finish
// the token: an unclosed string or comment.
type Error struct {
	Pos        token.Pos
	Msg        string
	Incomplete bool
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Pos.Line, e.Pos.Col, e.Msg)
}

// symbols lists the symbol tokens, longest first.
var symbols = []string{
	"=>", "->", "<>", "<=", ">=", "::",
	"(", ")", "[", "]", ",", ";", "|", "_", "=", "<", ">", "+", "-", "*", "^", "@",
}

type lexer struct {
	src  string
	i    int
	line int
	col  int
	toks []token.Token
}

// Tokenize splits src into tokens ending with one EOF token. On an error it
// returns the tokens lexed so far, without EOF, and the error.
func Tokenize(src string) ([]token.Token, error) {
	l := &lexer{src: src, line: 1, col: 1}
	for l.i < len(l.src) {
		if err := l.step(); err != nil {
			return l.toks, err
		}
	}
	l.toks = append(l.toks, token.Token{Kind: token.EOF, Pos: l.pos()})
	return l.toks, nil
}

func (l *lexer) pos() token.Pos { return token.Pos{Line: l.line, Col: l.col, Offset: l.i} }

// advance moves forward n bytes, tracking line and column.
func (l *lexer) advance(n int) {
	for ; n > 0 && l.i < len(l.src); n-- {
		if l.src[l.i] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.i++
	}
}

func (l *lexer) emit(kind token.Kind, text string, pos token.Pos) {
	l.toks = append(l.toks, token.Token{Kind: kind, Text: text, Pos: pos})
}

func (l *lexer) errorf(pos token.Pos, incomplete bool, format string, args ...any) error {
	return &Error{Pos: pos, Msg: fmt.Sprintf(format, args...), Incomplete: incomplete}
}

func (l *lexer) step() error {
	c := l.src[l.i]
	rest := l.src[l.i:]
	pos := l.pos()
	switch {
	case c == ' ' || c == '\t' || c == '\n' || c == '\r':
		l.advance(1)
		return nil
	case strings.HasPrefix(rest, "(*"):
		return l.comment()
	case c == '"':
		return l.str()
	case isDigit(c):
		l.emit(token.INT, l.take(isDigit), pos)
		return nil
	case c == '~':
		l.advance(1)
		if l.i < len(l.src) && isDigit(l.src[l.i]) {
			l.emit(token.INT, "~"+l.take(isDigit), pos)
		} else {
			l.emit(token.IDENT, "~", pos)
		}
		return nil
	case c == '\'':
		if len(rest) < 2 || !isLetter(rest[1]) {
			return l.errorf(pos, false, "type variable must start with a letter")
		}
		l.advance(1)
		l.emit(token.TYVAR, "'"+l.take(isAlnum), pos)
		return nil
	case isLetter(c):
		l.name(pos)
		return nil
	}
	for _, s := range symbols {
		if strings.HasPrefix(rest, s) {
			l.advance(len(s))
			l.emit(token.SYMBOL, s, pos)
			return nil
		}
	}
	return l.errorf(pos, false, "unexpected character %q", c)
}

// take consumes the longest run of bytes matching ok and returns it.
func (l *lexer) take(ok func(byte) bool) string {
	start := l.i
	for l.i < len(l.src) && ok(l.src[l.i]) {
		l.advance(1)
	}
	return l.src[start:l.i]
}

func (l *lexer) name(pos token.Pos) {
	text := l.take(isNameChar)
	// Int.toString: an uppercase name, a dot, then a name, with no spaces.
	for isUpper(text[0]) && l.i+1 < len(l.src) && l.src[l.i] == '.' && isLetter(l.src[l.i+1]) {
		l.advance(1)
		text += "." + l.take(isNameChar)
	}
	switch {
	case strings.Contains(text, "."):
		l.emit(token.LONGID, text, pos)
	case token.Keywords[text]:
		l.emit(token.KEYWORD, text, pos)
	case isUpper(text[0]) || text == "true" || text == "false" || text == "nil":
		l.emit(token.CON, text, pos)
	default:
		l.emit(token.IDENT, text, pos)
	}
}

// comment skips a comment; comments nest.
func (l *lexer) comment() error {
	pos := l.pos()
	depth := 0
	for l.i < len(l.src) {
		rest := l.src[l.i:]
		switch {
		case strings.HasPrefix(rest, "(*"):
			depth++
			l.advance(2)
		case strings.HasPrefix(rest, "*)"):
			depth--
			l.advance(2)
			if depth == 0 {
				return nil
			}
		default:
			l.advance(1)
		}
	}
	return l.errorf(pos, true, "unclosed comment")
}

func (l *lexer) str() error {
	pos := l.pos()
	l.advance(1)
	var b strings.Builder
	for l.i < len(l.src) {
		c := l.src[l.i]
		switch c {
		case '"':
			l.advance(1)
			l.emit(token.STRING, b.String(), pos)
			return nil
		case '\n':
			return l.errorf(pos, true, "unclosed string")
		case '\\':
			if l.i+1 >= len(l.src) {
				return l.errorf(pos, true, "unclosed string")
			}
			switch e := l.src[l.i+1]; e {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '\\', '"':
				b.WriteByte(e)
			default:
				return l.errorf(l.pos(), false, "invalid escape \\%c in string", e)
			}
			l.advance(2)
		default:
			b.WriteByte(c)
			l.advance(1)
		}
	}
	return l.errorf(pos, true, "unclosed string")
}

func isDigit(c byte) bool    { return c >= '0' && c <= '9' }
func isUpper(c byte) bool    { return c >= 'A' && c <= 'Z' }
func isLetter(c byte) bool   { return (c >= 'a' && c <= 'z') || isUpper(c) }
func isAlnum(c byte) bool    { return isLetter(c) || isDigit(c) }
func isNameChar(c byte) bool { return isAlnum(c) || c == '_' || c == '\'' }
