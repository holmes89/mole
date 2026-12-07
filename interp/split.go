// Package interp is the public interpreter API used by the CLI and tests.
package interp

import (
	"errors"
	"strings"

	"github.com/holmes89/mole/lexer"
	"github.com/holmes89/mole/token"
)

// SplitInput cuts src into complete top-level declarations, each ending in a
// ; at bracket depth 0, and returns the remainder. The REPL and the golden
// runner both use it. An unterminated string or comment is not an error: it
// stays in rest.
func SplitInput(src string) (chunks []string, rest string, err error) {
	toks, lexErr := lexer.Tokenize(src)
	if lexErr != nil {
		var le *lexer.Error
		if !errors.As(lexErr, &le) || !le.Incomplete {
			return nil, "", lexErr
		}
	}
	depth, start := 0, 0
	for _, t := range toks {
		switch {
		case t.Kind == token.SYMBOL && (t.Text == "(" || t.Text == "["),
			t.Kind == token.KEYWORD && t.Text == "let":
			depth++
		case t.Kind == token.SYMBOL && (t.Text == ")" || t.Text == "]"),
			t.Kind == token.KEYWORD && t.Text == "end":
			depth--
			if depth < 0 {
				return nil, "", errors.New("unexpected closing bracket")
			}
		case t.Kind == token.SYMBOL && t.Text == ";" && depth == 0:
			chunks = append(chunks, strings.TrimLeft(src[start:t.Pos.Offset+1], " \t\r\n"))
			start = t.Pos.Offset + 1
		}
	}
	return chunks, src[start:], nil
}
