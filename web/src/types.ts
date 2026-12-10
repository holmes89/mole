/**
 * What one evaluation produced: Mole's host-session result (cmd/wasm
 * moleHostEval). output is the REPL transcript, exactly as the CLI prints
 * it: print output, a "val x = 3 : int" line per binding, and an
 * "Error: …" or "uncaught exception …" line per failed declaration.
 */
export interface EvalResult {
  output: string
  /** True when any declaration failed. */
  failed: boolean
  /** A failure of the session itself (startup, size limits, a crash), or ''. */
  error: string
}

/** Evaluates Mole source (one or more declarations, each ending in ;). */
export type Evaluator = (source: string) => EvalResult | Promise<EvalResult>
