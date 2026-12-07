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

## Status

Milestone 1 (untyped core, REPL, `use`, tail calls) is complete: `tests/golden/m1_core` passes. Types (M2), patterns and `datatype` (M3), and exceptions (M4) follow the task files in `tasks/`. `docs/SPEC.md` is the language reference.

## Checks

`make vet`, `make test` (unit tests and the golden files up to the current milestone), `make build`.
