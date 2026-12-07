# mole

An interactive REPL for a small subset of Standard ML, written in Go.

```
make build
./bin/mole                      # interactive: "- " prompt, "= " while a declaration is unfinished
printf '1 + 2;\n' | ./bin/mole  # piped: prints val it = 3
```

Inside the REPL, `use "file.mole";` runs a source file in the current session.

## Status

Milestone 1 (untyped core, REPL, `use`, tail calls) is complete: `tests/golden/m1_core` passes. Types (M2), patterns and `datatype` (M3), and exceptions (M4) follow the task files in `tasks/`. `docs/SPEC.md` is the language reference.

## Checks

`make vet`, `make test` (unit tests and the golden files up to the current milestone), `make build`.
