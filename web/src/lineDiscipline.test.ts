import { describe, expect, it } from 'vitest'
import { CONTINUE, PROMPT, createLineDiscipline, type Action } from './lineDiscipline.js'

const evals = (actions: Action[]) =>
  actions.filter((a): a is Extract<Action, { kind: 'eval' }> => a.kind === 'eval').map((a) => a.code)

describe('line discipline', () => {
  it('evaluates a complete declaration', () => {
    const d = createLineDiscipline()
    expect(d.prompt()).toBe(PROMPT)
    expect(evals(d.input('val x = 1 + 2;\r'))).toEqual(['val x = 1 + 2;'])
  })

  it('continues an unfinished declaration with the = prompt', () => {
    const d = createLineDiscipline()
    expect(evals(d.input('fun f x =\r'))).toEqual([])
    expect(d.prompt()).toBe(CONTINUE)
    expect(evals(d.input('  x * 2;\r'))).toEqual(['fun f x =\n  x * 2;'])
    expect(d.prompt()).toBe(PROMPT)
  })

  it('evaluates each line of a pasted block once it is complete', () => {
    const d = createLineDiscipline()
    expect(evals(d.input('val a = 1;\nfun g y =\n  y + a;\n'))).toEqual(['val a = 1;', 'fun g y =\n  y + a;'])
  })

  it('Ctrl-C abandons an unfinished declaration', () => {
    const d = createLineDiscipline()
    d.input('fun f x =\r')
    d.input('\x03')
    expect(d.prompt()).toBe(PROMPT)
  })

  it('sends input with a syntax error to the interpreter', () => {
    const d = createLineDiscipline()
    expect(evals(d.input('1 );\r'))).toEqual(['1 );'])
  })
})
