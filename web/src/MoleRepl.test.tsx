import { describe, expect, it, vi } from 'vitest'
import { createRef } from 'react'
import { render, waitFor } from '@testing-library/react'

// xterm doesn't run under jsdom: a fake Terminal records what is written
// and lets the test type into it.
const written: string[] = []
let typeInto: ((data: string) => void) | null = null
vi.mock('@xterm/xterm', () => ({
  Terminal: class {
    loadAddon() {}
    open() {}
    write(s: string) {
      written.push(s)
    }
    onData(cb: (data: string) => void) {
      typeInto = cb
      return { dispose() {} }
    }
    focus() {}
    dispose() {}
  },
}))
vi.mock('@xterm/addon-fit', () => ({ FitAddon: class { fit() {} } }))

const { MoleRepl } = await import('./MoleRepl.js')
type Handle = import('./MoleRepl.js').MoleReplHandle

const screen = () => written.join('').replace(/\x1b\[[0-9;]*m/g, '')

describe('MoleRepl', () => {
  it('evaluates typed declarations through the injected evaluator', async () => {
    const evaluator = vi.fn(async (source: string) =>
      source.includes('oops')
        ? { output: 'Error: unbound variable oops\n', failed: true, error: '' }
        : { output: 'val x = 3 : int\n', failed: false, error: '' },
    )
    const ref = createRef<Handle>()
    const { container } = render(<MoleRepl ref={ref} evaluator={evaluator} />)
    expect(container.querySelector('.mole-repl')).toBeInTheDocument()
    expect(screen()).toContain('- ')

    typeInto!('val x =\r')
    expect(screen()).toContain('= ')
    typeInto!(' 1 + 2;\r')
    await waitFor(() => expect(screen()).toContain('val x = 3 : int'))
    expect(evaluator).toHaveBeenCalledWith('val x =\n 1 + 2;')

    const bad = await ref.current!.loadSource('chapter 1', 'oops;')
    expect(bad.failed).toBe(true)
    expect(screen()).toContain('failed to load chapter 1')
    // Failures are red.
    expect(written.join('')).toContain('\x1b[31mError: unbound variable oops')
  })

  it('evaluates every declaration of a pasted block, in order', async () => {
    const seen: string[] = []
    const evaluator = async (source: string) => {
      seen.push(source)
      await new Promise((r) => setTimeout(r, 5))
      return { output: `val it = ${seen.length} : int\n`, failed: false, error: '' }
    }
    render(<MoleRepl evaluator={evaluator} />)
    typeInto!('val a = 1;\nval b = 2;\nval c = 3;\n')
    await waitFor(() => expect(seen).toEqual(['val a = 1;', 'val b = 2;', 'val c = 3;']))
  })
})
