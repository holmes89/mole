import { describe, expect, it } from 'vitest'
import { needsMore, splitInput } from './split.js'

// The same cases as interp/split_test.go.
describe('splitInput', () => {
  const cases: [string, string[], string][] = [
    ['1 + 2;', ['1 + 2;'], ''],
    ['val x = 1; x;', ['val x = 1;', 'x;'], ''],
    ['val x = 1; x', ['val x = 1;'], 'x'],
    ['(print "a"; 5);', ['(print "a"; 5);'], ''],
    ['let val a = 1; val b = 2 in a end;', ['let val a = 1; val b = 2 in a end;'], ''],
    ['print "a;b";', ['print "a;b";'], ''],
    ['(* x; y *) 5;', ['(* x; y *) 5;'], ''],
    ['"abc', [], '"abc'],
    ['fun f x =\n  x;\nf 1;', ['fun f x =\n  x;', 'f 1;'], ''],
    ['1; (* open', ['1;'], '(* open'],
  ]
  it.each(cases)('%j', (src, chunks, rest) => {
    const r = splitInput(src)
    expect(r.error).toBeUndefined()
    expect(r.chunks).toEqual(chunks)
    expect(r.rest.trim()).toBe(rest)
  })

  it.each(['1 );', '#;'])('reports an error for %j', (src) => {
    expect(splitInput(src).error).toBeTruthy()
  })

  it('handles nested comments, escapes, type variables and names with primes', () => {
    expect(splitInput('(* a (* b; *) c; *) 1;').chunks).toEqual(['(* a (* b; *) c; *) 1;'])
    expect(splitInput('"a\\";b";').chunks).toEqual(['"a\\";b";'])
    expect(splitInput("fun id (x : 'a) = x;").error).toBeTruthy() // ':' alone is not Mole syntax
    expect(splitInput("val let' = 1;").chunks).toEqual(["val let' = 1;"])
    expect(splitInput('~3 + 4;').chunks).toEqual(['~3 + 4;'])
  })
})

describe('needsMore', () => {
  it('waits for the closing ;', () => {
    expect(needsMore('fun f x =')).toBe(true)
    expect(needsMore('fun f x =\n  x + 1;')).toBe(false)
    expect(needsMore('let val a = 1 in')).toBe(true)
  })
  it('waits for an unclosed comment or string', () => {
    expect(needsMore('(* still')).toBe(true)
    expect(needsMore('"abc')).toBe(true)
  })
  it('does not wait on whitespace or a finished comment', () => {
    expect(needsMore('   ')).toBe(false)
    expect(needsMore('(* note *)')).toBe(false)
  })
  it('does not wait on an error: the interpreter reports it', () => {
    expect(needsMore('1 );')).toBe(false)
  })
})
