/**
 * A port of interp.SplitInput (interp/split.go) for deciding, in the
 * browser, whether REPL input is a finished set of declarations or needs
 * another line. A declaration ends with `;` at bracket depth 0, where
 * `(`, `[` and `let` open a bracket and `)`, `]` and `end` close one.
 * Strings and nested `(* *)` comments are skipped. An unclosed string or
 * comment is not an error: it stays in `rest`, as in the Go lexer.
 */
export interface SplitResult {
  chunks: string[]
  rest: string
  /** True when rest holds a token, or an unclosed string or comment. */
  restHasCode: boolean
  /** A lexing or bracket error the interpreter will report itself. */
  error?: string
}

const isDigit = (c: string) => c >= '0' && c <= '9'
const isLetter = (c: string) => (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
const isAlnum = (c: string) => isLetter(c) || isDigit(c)
const isNameChar = (c: string) => isAlnum(c) || c === '_' || c === "'"

export function splitInput(src: string): SplitResult {
  const chunks: string[] = []
  let depth = 0
  let start = 0
  // Offset of the first token (or unclosed string/comment) after start.
  let codeAt = -1
  let i = 0
  const mark = (at: number) => {
    if (codeAt < 0) codeAt = at
  }
  const done = (error?: string): SplitResult => {
    const rest = src.slice(start)
    return { chunks, rest, restHasCode: codeAt >= 0, ...(error ? { error } : {}) }
  }

  while (i < src.length) {
    const c = src[i]
    if (c === ' ' || c === '\t' || c === '\n' || c === '\r') {
      i++
      continue
    }
    if (src.startsWith('(*', i)) {
      // Comments nest. One left open stays in rest as unfinished code.
      let level = 0
      const open = i
      while (i < src.length) {
        if (src.startsWith('(*', i)) {
          level++
          i += 2
        } else if (src.startsWith('*)', i)) {
          level--
          i += 2
          if (level === 0) break
        } else i++
      }
      if (level > 0) {
        mark(open)
        return done()
      }
      continue
    }
    if (c === '"') {
      mark(i)
      i++
      let closed = false
      while (i < src.length) {
        const s = src[i]
        if (s === '"') {
          i++
          closed = true
          break
        }
        if (s === '\n') break
        if (s === '\\') {
          if (i + 1 >= src.length) break
          i += 2
          continue
        }
        i++
      }
      if (!closed) return done()
      continue
    }
    mark(i)
    if (isLetter(c)) {
      let j = i
      while (j < src.length && isNameChar(src[j])) j++
      const word = src.slice(i, j)
      if (word === 'let') depth++
      else if (word === 'end') {
        depth--
        if (depth < 0) return done('unexpected closing bracket')
      }
      i = j
      continue
    }
    if (c === "'") {
      let j = i + 1
      while (j < src.length && isAlnum(src[j])) j++
      i = j
      continue
    }
    if (isDigit(c) || c === '~') {
      i++
      while (i < src.length && isDigit(src[i])) i++
      continue
    }
    const symbol = SYMBOLS.find((s) => src.startsWith(s, i))
    if (!symbol) return done(`unexpected character '${c}'`)
    if (symbol === '(' || symbol === '[') depth++
    else if (symbol === ')' || symbol === ']') {
      depth--
      if (depth < 0) return done('unexpected closing bracket')
    } else if (symbol === ';' && depth === 0) {
      chunks.push(src.slice(start, i + 1).replace(/^[ \t\r\n]+/, ''))
      start = i + 1
      codeAt = -1
    }
    i += symbol.length
  }
  return done()
}

// lexer/lexer.go symbols, longest first.
const SYMBOLS = [
  '=>', '->', '<>', '<=', '>=', '::',
  '(', ')', '[', ']', ',', ';', '|', '_', '=', '<', '>', '+', '-', '*', '^', '@',
]

/** True while the REPL should keep reading lines before evaluating. */
export function needsMore(src: string): boolean {
  const r = splitInput(src)
  return !r.error && r.restHasCode
}
