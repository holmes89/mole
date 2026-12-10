import type { EvalResult } from './types.js'

export interface BootOptions {
  /** URL of mole.wasm. Defaults to the copy shipped with this package. */
  wasmUrl?: string | URL
  /** URL of Go's wasm_exec.js runtime. Defaults to the copy shipped with this package. */
  wasmExecUrl?: string | URL
}

// The worker body. It is turned into source text with toString() and run
// from a Blob URL, so it must not use anything from this module's scope.
// A worker gives Mole its own Go runtime: wasm_exec.js must match the Go
// version mole.wasm was built with, and another Go wasm on the page (Shrew,
// say) would otherwise share one `Go` global. It also keeps a runaway
// evaluation off the page's main thread.
function workerMain() {
  const scope = self as unknown as {
    onmessage: (e: MessageEvent) => void
    postMessage: (data: unknown) => void
    importScripts: (url: string) => void
    Go: new () => { importObject: WebAssembly.Imports; run(i: WebAssembly.Instance): Promise<void> }
    moleReady?: () => void
    moleHostVersion?: number
    moleHostEval: (source: string) => string
    moleHostReset: () => void
  }
  scope.onmessage = async (e: MessageEvent) => {
    const msg = e.data as { id: number; op: string; source?: string; wasmUrl?: string; wasmExecUrl?: string }
    try {
      if (msg.op === 'boot') {
        const started = new Promise<void>((resolve) => {
          scope.moleReady = resolve
        })
        scope.importScripts(msg.wasmExecUrl!)
        const go = new scope.Go()
        const resp = await fetch(msg.wasmUrl!)
        if (!resp.ok) throw new Error(`failed to fetch ${msg.wasmUrl}: ${resp.status}`)
        const { instance } = await WebAssembly.instantiate(await resp.arrayBuffer(), go.importObject)
        void go.run(instance)
        await started
        if (scope.moleHostVersion !== 1) throw new Error('incompatible Mole host protocol')
        scope.postMessage({ id: msg.id, ready: true })
      } else if (msg.op === 'reset') {
        scope.moleHostReset()
        scope.postMessage({ id: msg.id, output: '', failed: false, error: '' })
      } else {
        const r = JSON.parse(scope.moleHostEval(msg.source ?? ''))
        scope.postMessage({ id: msg.id, output: r.output ?? '', failed: !!r.failed, error: r.error ?? '' })
      }
    } catch (err) {
      scope.postMessage({ id: msg.id, fatal: err instanceof Error ? err.message : String(err) })
    }
  }
}

type Reply = { id: number; ready?: boolean; fatal?: string } & Partial<EvalResult>

/**
 * One Mole interpreter in a Web Worker. Definitions persist between eval
 * calls until reset. interrupt() terminates the worker; the next call boots
 * a bare session.
 */
export class MoleSession {
  private worker: Worker | null = null
  private booting: Promise<void> | null = null
  private nextId = 1
  private waiting = new Map<number, { resolve: (r: Reply) => void; reject: (e: Error) => void }>()
  private readonly wasmUrl: string
  private readonly wasmExecUrl: string

  constructor(options: BootOptions = {}) {
    // Absolute URLs: the worker runs from a blob: URL and can't resolve relative ones.
    this.wasmUrl = new URL(String(options.wasmUrl ?? new URL('mole.wasm', import.meta.url)), location.href).href
    this.wasmExecUrl = new URL(
      String(options.wasmExecUrl ?? new URL('wasm_exec.js', import.meta.url)),
      location.href,
    ).href
  }

  /** Start the interpreter (also done lazily by the first eval). */
  boot(): Promise<void> {
    if (!this.booting) {
      const source = `(${workerMain.toString()})()`
      const url = URL.createObjectURL(new Blob([source], { type: 'text/javascript' }))
      const worker = new Worker(url)
      URL.revokeObjectURL(url)
      worker.onmessage = (e: MessageEvent<Reply>) => {
        const w = this.waiting.get(e.data.id)
        if (!w) return
        this.waiting.delete(e.data.id)
        if (e.data.fatal) w.reject(new Error(e.data.fatal))
        else w.resolve(e.data)
      }
      worker.onerror = (e) => this.fail(new Error(e.message || 'Mole worker failed'))
      this.worker = worker
      this.booting = this.send({ op: 'boot', wasmUrl: this.wasmUrl, wasmExecUrl: this.wasmExecUrl }).then(
        () => undefined,
        (e: unknown) => {
          this.stop()
          throw e
        },
      )
    }
    return this.booting
  }

  async eval(source: string): Promise<EvalResult> {
    await this.boot()
    const r = await this.send({ op: 'eval', source })
    return { output: r.output ?? '', failed: !!r.failed, error: r.error ?? '' }
  }

  /** Discard every definition. */
  async reset(): Promise<void> {
    if (!this.worker) return
    await this.boot()
    await this.send({ op: 'reset' })
  }

  /** Stop a running evaluation. Definitions are lost; the next eval starts bare. */
  interrupt() {
    this.fail(new Error('interrupted'))
  }

  dispose() {
    this.fail(new Error('disposed'))
  }

  private send(msg: Record<string, unknown>): Promise<Reply> {
    const id = this.nextId++
    return new Promise<Reply>((resolve, reject) => {
      this.waiting.set(id, { resolve, reject })
      this.worker!.postMessage({ id, ...msg })
    })
  }

  private fail(error: Error) {
    const waiting = [...this.waiting.values()]
    this.stop()
    for (const w of waiting) w.reject(error)
  }

  private stop() {
    this.worker?.terminate()
    this.worker = null
    this.booting = null
    this.waiting.clear()
  }
}
