package lexer

import "github.com/holmes89/mole/token"

// posAt computes the position of a byte offset, for expected tokens in tests.
func posAt(src string, offset int) token.Pos {
	line, col := 1, 1
	for i := 0; i < offset && i < len(src); i++ {
		if src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return token.Pos{Line: line, Col: col, Offset: offset}
}
