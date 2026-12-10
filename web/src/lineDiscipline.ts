import { splitInput } from './split.js'

// Mole's own prompts, as the CLI prints them: "- " for a new declaration,
// "= " while one is unfinished.
export const PROMPT = '- '
export const CONTINUE = '= '

const CTRL_A = '\x01'
const CTRL_C = '\x03'
const CTRL_E = '\x05'
const CTRL_U = '\x15'
const BACKSPACE = '\x7f'
const ESC = '\x1b'

/**
 * Side effects the discipline asks its host (the terminal binding) to
 * perform. Keeping these as data makes the whole REPL input logic
 * unit-testable without xterm.
 */
export type Action =
  | { kind: 'write'; text: string } // echo text at the cursor (append at end of line)
  | { kind: 'setLine'; prompt: string; text: string; cursor: number } // redraw the input line, cursor at index
  | { kind: 'move'; delta: number } // move the cursor left (<0) or right (>0) in place
  | { kind: 'insert'; text: string } // insert text at the cursor, shifting the rest right
  | { kind: 'deleteChars'; count: number } // delete n chars at the cursor, shifting the rest left
  | { kind: 'newline' } // commit the current line visually (CRLF)
  | { kind: 'prompt'; prompt: string } // show a fresh prompt
  | { kind: 'eval'; code: string } // host must evaluate and render the result

export interface LineDiscipline {
  /** Handle one xterm onData chunk (keystroke, escape sequence, or paste). */
  input(data: string): Action[]
  /** Current prompt (PROMPT, or CONTINUE while a declaration is open). */
  prompt(): string
  /** Reset pending multi-line state (used by the host on interpreter reset). */
  abandon(): Action[]
}

export function createLineDiscipline(): LineDiscipline {
  let buffer = '' // current line being edited
  let cursor = 0 // index into buffer where the next char lands
  let pending = '' // accumulated lines of an unfinished declaration
  const history: string[] = []
  let historyIdx = -1

  const prompt = () => (pending ? CONTINUE : PROMPT)

  function redraw(): Action {
    return { kind: 'setLine', prompt: prompt(), text: buffer, cursor }
  }

  function setLine(text: string): Action {
    buffer = text
    cursor = text.length
    return redraw()
  }

  function submit(): Action[] {
    const actions: Action[] = [{ kind: 'newline' }]
    const code = pending ? pending + '\n' + buffer : buffer
    buffer = ''
    cursor = 0

    if (code.trim() === '') {
      pending = ''
      actions.push({ kind: 'prompt', prompt: prompt() })
      return actions
    }

    // Keep reading until every declaration ends in ';'. A lexing or
    // bracket error goes to the interpreter, which reports it.
    const split = splitInput(code)
    if (!split.error && split.restHasCode) {
      pending = code
      actions.push({ kind: 'prompt', prompt: prompt() })
      return actions
    }

    pending = ''
    if (history[history.length - 1] !== code) history.push(code)
    historyIdx = -1

    actions.push({ kind: 'eval', code })
    return actions
  }

  function historyMove(dir: -1 | 1): Action[] {
    if (history.length === 0) return []
    if (dir === -1) {
      historyIdx = historyIdx === -1 ? history.length - 1 : Math.max(0, historyIdx - 1)
      return [setLine(history[historyIdx].replace(/\n/g, ' '))]
    }
    if (historyIdx === -1) return []
    historyIdx++
    if (historyIdx >= history.length) {
      historyIdx = -1
      return [setLine('')]
    }
    return [setLine(history[historyIdx].replace(/\n/g, ' '))]
  }

  function inputOne(data: string): Action[] {
    switch (data) {
      case '\r':
      case '\n':
        return submit()
      case CTRL_C: {
        buffer = ''
        cursor = 0
        pending = ''
        return [
          { kind: 'write', text: '^C' },
          { kind: 'newline' },
          { kind: 'prompt', prompt: prompt() },
        ]
      }
      case BACKSPACE:
      case '\b':
        if (cursor === 0) return []
        buffer = buffer.slice(0, cursor - 1) + buffer.slice(cursor)
        cursor--
        return [
          { kind: 'move', delta: -1 },
          { kind: 'deleteChars', count: 1 },
        ]
      case CTRL_U:
        buffer = ''
        cursor = 0
        return [redraw()]
      case `${ESC}[A`: // Up
        return historyMove(-1)
      case `${ESC}[B`: // Down
        return historyMove(1)
      case `${ESC}[C`: // Right
        if (cursor >= buffer.length) return []
        cursor++
        return [{ kind: 'move', delta: 1 }]
      case `${ESC}[D`: // Left
        if (cursor === 0) return []
        cursor--
        return [{ kind: 'move', delta: -1 }]
      case CTRL_A:
      case `${ESC}[H`: // Home
      case `${ESC}OH`: {
        if (cursor === 0) return []
        const delta = -cursor
        cursor = 0
        return [{ kind: 'move', delta }]
      }
      case CTRL_E:
      case `${ESC}[F`: // End
      case `${ESC}OF`: {
        if (cursor >= buffer.length) return []
        const delta = buffer.length - cursor
        cursor = buffer.length
        return [{ kind: 'move', delta }]
      }
      case `${ESC}[3~`: // Delete (forward)
        if (cursor >= buffer.length) return []
        buffer = buffer.slice(0, cursor) + buffer.slice(cursor + 1)
        return [{ kind: 'deleteChars', count: 1 }]
      default: {
        // Ignore any other control sequences
        if (data.startsWith(ESC)) return []
        if (data.length === 1 && data < ' ') return []
        const atEnd = cursor === buffer.length
        buffer = buffer.slice(0, cursor) + data + buffer.slice(cursor)
        cursor += data.length
        // Appending at the end is the common case — plain echo suffices;
        // mid-line, insert in place (no line clear, no cursor jump).
        return atEnd ? [{ kind: 'write', text: data }] : [{ kind: 'insert', text: data }]
      }
    }
  }

  return {
    prompt,
    input(data: string): Action[] {
      // A paste can contain newlines: split and feed line by line so each
      // completed line goes through the normal submit path.
      if (data.length > 1 && /[\r\n]/.test(data)) {
        const actions: Action[] = []
        const parts = data.replace(/\r\n/g, '\n').replace(/\r/g, '\n').split('\n')
        parts.forEach((part, i) => {
          if (part) actions.push(...inputOne(part))
          if (i < parts.length - 1) actions.push(...inputOne('\n'))
        })
        return actions
      }
      return inputOne(data)
    },
    abandon(): Action[] {
      buffer = ''
      cursor = 0
      pending = ''
      return [{ kind: 'prompt', prompt: prompt() }]
    },
  }
}
