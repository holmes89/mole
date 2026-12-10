# mole

An interactive REPL for a small subset of Standard ML, written in Go.

```
make build
./bin/mole                      # interactive: "- " prompt, "= " while a declaration is unfinished
printf '1 + 2;\n' | ./bin/mole  # piped: prints val it = 3
```

Inside the REPL, `use "file.mole";` runs a source file in the current session.

## Embedding (WebAssembly)

`make wasm` builds `bin/mole.wasm` and copies Go's `wasm_exec.js` beside it. The module keeps one session and exports:

- `moleHostVersion`: `1`
- `moleHostEval(source)`: runs every declaration in `source` and returns a JSON string `{"output", "failed", "error"}`. `output` is the REPL transcript (print output, result lines and error lines, in order). `failed` is true when any declaration failed. `error` is set only when the session itself fails: source or output over 1 MiB, or an internal error.
- `moleHostReset()`: discards every definition.

It calls `globalThis.moleReady()` once the exports are installed. `use` reports that the browser session has no file system. Evaluation is synchronous, so a browser host runs it in a dedicated worker and terminates the worker to interrupt it. The Whelk shell embeds Mole this way. Go code can use `interp.HostSession` directly.

## Browser REPL (`@holmes89/mole-repl`)

`web/` is an embeddable browser REPL built on that module: xterm.js, Mole's own prompts (`- `, and `= ` while a declaration is unfinished), history, and coloured results. It is published to GitHub Packages as `@holmes89/mole-repl`.

```tsx
import { MoleRepl, type MoleReplHandle } from '@holmes89/mole-repl'
import '@holmes89/mole-repl/styles'

const repl = useRef<MoleReplHandle>(null)
<div style={{ height: '70vh' }}>
  <MoleRepl ref={repl} />
</div>
```

- The REPL fills its parent and refits when the parent resizes, so size the parent.
- The interpreter runs in a Web Worker built from a Blob URL. It gets its own Go runtime, so it can share a page with another Go wasm (the Shrew REPL, for one) whose `wasm_exec.js` may come from a different Go version. A long evaluation doesn't freeze the page: Ctrl-C terminates the worker, and the next declaration starts a bare session.
- `mole.wasm` and `wasm_exec.js` ship in the package and resolve through `new URL(..., import.meta.url)`. Pass `wasmUrl` / `wasmExecUrl` to serve them yourself.
- The handle has `eval(source)`, `loadSource(label, source)`, `reset()`, `fit()`, `focus()` and `dispose()`. Evaluation is asynchronous, so `eval`, `loadSource` and `reset` return promises.
- Multi-line input uses a TypeScript port of `interp.SplitInput` (`web/src/split.ts`), tested against the same cases.

Development: `cd web && npm run sync-wasm` (builds the wasm into `web/public/`), `npm run dev` (demo page), `npm test`, `npm run typecheck`, `npm run build`. Releases: bump `web/package.json` in a PR, then push a `repl-vX.Y.Z` tag on main; `.github/workflows/publish.yml` tests, builds and publishes.

## Status

Milestone 1 (untyped core, REPL, `use`, tail calls) is complete: `tests/golden/m1_core` passes. Types (M2), patterns and `datatype` (M3), and exceptions (M4) follow the task files in `tasks/`. `docs/SPEC.md` is the language reference.

## Checks

`make vet`, `make test` (unit tests and the golden files up to the current milestone), `make build`. For `web/`: `npm test`, `npm run typecheck`, `npm run build`.
