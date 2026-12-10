import { forwardRef, useEffect, useImperativeHandle, useRef } from 'react'
import { createMoleTerminal, type MoleTerminalHandle, type MoleTerminalOptions } from './terminal.js'

export interface MoleReplProps extends MoleTerminalOptions {
  className?: string
}

export type MoleReplHandle = MoleTerminalHandle

/**
 * React wrapper around the framework-free xterm terminal. It fills its
 * parent and refits whenever the parent resizes. Expose a ref to drive the
 * session from page-level UI:
 *
 *   const repl = useRef<MoleReplHandle>(null)
 *   <MoleRepl ref={repl} />
 *   repl.current?.reset()
 */
export const MoleRepl = forwardRef<MoleReplHandle, MoleReplProps>(function MoleRepl(
  { className, ...options },
  ref,
) {
  const el = useRef<HTMLDivElement>(null)
  const handle = useRef<MoleTerminalHandle | null>(null)

  useEffect(() => {
    if (!el.current) return
    const h = createMoleTerminal(el.current, options)
    handle.current = h
    // Refit on any size change of the container, not only window resizes:
    // a drag-resizable or newly shown parent changes size too.
    const observer = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(() => h.fit())
    observer?.observe(el.current)
    return () => {
      observer?.disconnect()
      handle.current = null
      h.dispose()
    }
    // Options are mount-time only: remount to change them.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useImperativeHandle(ref, () => ({
    eval: (source) => handle.current!.eval(source),
    loadSource: (label, source) => handle.current!.loadSource(label, source),
    reset: () => handle.current?.reset() ?? Promise.resolve(),
    focus: () => handle.current?.focus(),
    fit: () => handle.current?.fit(),
    dispose: () => handle.current?.dispose(),
  }))

  return <div className={'mole-repl' + (className ? ' ' + className : '')} ref={el} />
})
