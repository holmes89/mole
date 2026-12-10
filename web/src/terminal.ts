import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { MoleSession, type BootOptions } from './session.js'
import { createLineDiscipline, type Action } from './lineDiscipline.js'
import type { EvalResult, Evaluator } from './types.js'

const ANSI = {
  reset: '\x1b[0m',
  dim: '\x1b[2m',
  cyan: '\x1b[36m',
  red: '\x1b[31m',
  green: '\x1b[32m',
}

const DEFAULT_BANNER = 'Mole Standard ML REPL — end each declaration with ;'
const CTRL_C = '\x03'

export interface MoleTerminalOptions extends BootOptions {
  /** Text shown above the first prompt (may contain \n). */
  banner?: string
  /** Evaluator override: skips loading the wasm entirely (tests, mocks). */
  evaluator?: Evaluator
  /** Terminal font size (default 14). */
  fontSize?: number
  /** xterm theme overrides. */
  theme?: Record<string, string>
}

export interface MoleTerminalHandle {
  /** Evaluate source in the session and render the outcome in the terminal. */
  eval(source: string): Promise<EvalResult>
  /** Evaluate a whole .sml source and print a load notice instead of its transcript. */
  loadSource(label: string, source: string): Promise<EvalResult>
  /** Discard all definitions. */
  reset(): Promise<void>
  focus(): void
  /** Re-fit the terminal to its container (call on container resize). */
  fit(): void
  dispose(): void
}

/** Colour one transcript line: bindings cyan, failures red, print output plain. */
function colour(line: string): string {
  if (line.startsWith('val ')) return `${ANSI.cyan}${line}${ANSI.reset}`
  if (line.startsWith('Error: ') || line.startsWith('uncaught exception ')) {
    return `${ANSI.red}${line}${ANSI.reset}`
  }
  return line
}

/**
 * Mount a Mole REPL terminal (xterm.js) into el and start the interpreter
 * in a Web Worker. Framework-free: the React component wraps this.
 */
export function createMoleTerminal(el: HTMLElement, options: MoleTerminalOptions = {}): MoleTerminalHandle {
  const term = new Terminal({
    cursorBlink: true,
    fontSize: options.fontSize ?? 14,
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
    convertEol: true,
    theme: {
      background: '#101418',
      foreground: '#d6e2ea',
      cursor: '#7ee787',
      ...options.theme,
    },
  })
  const fit = new FitAddon()
  term.loadAddon(fit)
  term.open(el)
  fit.fit()

  const discipline = createLineDiscipline()
  const session = options.evaluator ? null : new MoleSession(options)
  const evaluate: Evaluator = options.evaluator ?? ((source) => session!.eval(source))
  let disposed = false
  let busy = false

  const writePrompt = (prompt: string) => term.write(`${ANSI.green}${prompt}${ANSI.reset}`)

  function render(r: EvalResult) {
    const text = r.output.replace(/\n$/, '')
    if (text) term.write(text.split('\n').map(colour).join('\r\n') + '\r\n')
    if (r.error) term.write(`${ANSI.red}Error: ${r.error}${ANSI.reset}\r\n`)
  }

  async function run(source: string): Promise<EvalResult> {
    try {
      return await evaluate(source)
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e)
      if (msg === 'interrupted') {
        return { output: '', failed: true, error: 'interrupted; definitions were lost' }
      }
      return { output: '', failed: true, error: msg }
    }
  }

  // Run fn with the terminal marked busy: typed input is ignored meanwhile,
  // except Ctrl-C, which interrupts the evaluation.
  async function exclusive<T>(fn: () => Promise<T>): Promise<T> {
    busy = true
    try {
      return await fn()
    } finally {
      busy = false
    }
  }

  // Actions run in order and synchronously, except an eval: the terminal is
  // busy until it finishes, then the remaining actions run. A pasted block
  // of several declarations so evaluates one at a time.
  function perform(actions: Action[]) {
    for (let i = 0; i < actions.length; i++) {
      const a = actions[i]
      switch (a.kind) {
        case 'write':
          term.write(a.text)
          break
        case 'newline':
          term.write('\r\n')
          break
        case 'prompt':
          writePrompt(a.prompt)
          break
        case 'setLine': {
          term.write('\x1b[2K\r')
          writePrompt(a.prompt)
          term.write(a.text)
          const back = a.text.length - a.cursor
          if (back > 0) term.write(`\x1b[${back}D`)
          break
        }
        case 'move':
          if (a.delta < 0) term.write(`\x1b[${-a.delta}D`)
          else if (a.delta > 0) term.write(`\x1b[${a.delta}C`)
          break
        case 'insert':
          term.write(`\x1b[${a.text.length}@${a.text}`)
          break
        case 'deleteChars':
          term.write(`\x1b[${a.count}P`)
          break
        case 'eval': {
          const rest = actions.slice(i + 1)
          void exclusive(() => run(a.code)).then((r) => {
            if (disposed) return
            render(r)
            writePrompt(discipline.prompt())
            perform(rest)
          })
          return
        }
      }
    }
  }

  const dataSub = term.onData((data) => {
    if (busy) {
      // Ctrl-C stops a running evaluation; everything else waits.
      if (data === CTRL_C) session?.interrupt()
      return
    }
    perform(discipline.input(data))
  })

  const banner = options.banner ?? DEFAULT_BANNER
  if (banner) term.write(banner.replace(/\n/g, '\r\n') + '\r\n')

  if (!session) {
    writePrompt(discipline.prompt())
  } else {
    term.write(`${ANSI.dim}loading mole.wasm…${ANSI.reset}\r\n`)
    busy = true
    session
      .boot()
      .then(
        () => undefined,
        (e: unknown) => {
          if (disposed) return
          const msg = e instanceof Error ? e.message : String(e)
          term.write(`${ANSI.red}failed to load interpreter: ${msg}${ANSI.reset}\r\n`)
        },
      )
      .finally(() => {
        busy = false
        if (!disposed) writePrompt(discipline.prompt())
      })
  }

  return {
    async eval(source: string) {
      const r = await exclusive(() => run(source))
      render(r)
      return r
    },
    async loadSource(label: string, source: string) {
      const r = await exclusive(() => run(source))
      if (r.failed || r.error) {
        render(r)
        term.write(`${ANSI.red}failed to load ${label}${ANSI.reset}\r\n`)
      } else {
        term.write(`${ANSI.dim}— loaded ${label} —${ANSI.reset}\r\n`)
      }
      writePrompt(discipline.prompt())
      return r
    },
    async reset() {
      if (!session) return
      await session.reset()
      discipline.abandon()
      term.write(`\r\n${ANSI.dim}— interpreter reset —${ANSI.reset}\r\n`)
      writePrompt(discipline.prompt())
    },
    focus: () => term.focus(),
    fit: () => fit.fit(),
    dispose() {
      disposed = true
      dataSub.dispose()
      session?.dispose()
      term.dispose()
    },
  }
}
