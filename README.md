# aether

Aether is a compiler for a subset of Go, written in Go. It produces static
Linux x86-64 executables through its own IR, optimizer, backend, and runtime.

It is not a compatible Go compiler. It accepts a declared subset of the
language and standard library, defined in [docs/SEMANTICS.md](docs/SEMANTICS.md),
and rejects everything else with an explicit `unsupported` diagnostic rather
than guessing.

**Status:** development closed on 2026-12-04, after Phase 16. What was built,
what was not, and what remains unresolved are in
[docs/ROADMAP.md](docs/ROADMAP.md#final-state).

## What Aether owns and what it reuses

| Part | Owner |
|---|---|
| Parsing, type checking, constant evaluation | reused: `go/parser`, `go/types`, `go/constant` |
| Subset gate, monomorphization, lowering, IR, interpreter | Aether |
| SSA, optimization, register allocation, instruction selection, frames, calling convention | Aether |
| Assembly emission | Aether |
| Runtime: start-up, stacks, heap and collector, scheduler, panics | Aether (GNU assembly plus generated IR) |
| Instruction encoding and linking | GNU `as` and `ld` |

The official Go toolchain never compiles the program being built. Tests use it
only as an oracle: the same program is built with gc and with Aether, and their
output and exit status are compared.

## Usage

```
go build -o aether ./cmd/aether
./aether check prog.go           # classify the program; prints nothing if it is supported
./aether build -o prog prog.go   # compile, assemble, and link
./prog
./aether tui [DIR]               # terminal UI over check and build
```

`build` flags: `-o OUT` (required; an existing file is replaced only if the
build succeeds), `-x` (print the commands run and the tool versions), `-work`
(keep the work directory), and `-O0` (no SSA, no registers, every value in a
stack cell: useful as a second build to compare against).

A program is the `.go` files of `package main` in one directory, plus the
packages of its module (the nearest `go.mod`) that it imports, plus standard
library packages compiled from `$GOROOT/src`, which must be go1.26.

Diagnostics go to stderr as `file:line:col: class: message`, with a feature
name in brackets for `unsupported`. Exit codes:

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | `invalid`: not valid Go |
| 2 | usage error, or the work directory or output cannot be written |
| 3 | `unsupported`: valid Go outside the subset |
| 4 | `internal`: a compiler bug |
| 5 | `tool`: GNU `as` or `ld` missing, not identified, or failed |

`aether tui` shows a file explorer and source view, the build flags, each step
of a build as it runs, and diagnostics linked to their source lines. It calls
the same code as `check` and `build` in-process and reports the same
diagnostics and exit codes. Press `?` for keys; the mouse works for clicks and
scrolling (`m` toggles it, `AETHER_TUI_MOUSE=0` disables it). It does not run
the built program.

## What is supported

Most of the language: all basic types (complex numbers without arithmetic),
arrays, structs, pointers, slices, strings, maps, methods, interfaces, closures,
generics (by monomorphization), `defer`/`panic`/`recover`, goroutines,
channels, `select`, range over functions, multiple files and packages, and
`init` functions.

A large part of the standard library compiles from GOROOT source, including
`fmt`, `strings`, `strconv`, `sort`, `slices`, `maps`, `math`, `time`,
`encoding/json`, `os` (files, directories, environment), `net`, and `net/http`
with TLS. `runtime`, `sync`, `sync/atomic`, `reflect`, and a few internal
packages are Aether's own replacements, written in Go.

On GOROOT's `test/` directory, 798 of the 1,005 `// run` tests produce gc's
output and the remaining 207 are rejected as `unsupported`. None is
miscompiled (`cmd/aether/testdata/goroot/run.golden`).

## Main differences from gc

The full list, with how each is handled in tests, is in
[docs/SEMANTICS.md](docs/SEMANTICS.md#known-divergences-from-gc).

- All goroutines run on one OS thread. They are preempted at loop iterations
  and function entries, not at arbitrary instructions.
- The garbage collector is conservative and non-moving.
- Panics and fatal errors print the message but no goroutine traceback.
- Operands are evaluated strictly left to right, where gc evaluates a
  statement's calls first. The spec allows both.
- Map iteration is in insertion order, not randomized.
- The main stack is 256 MiB and goroutine stacks 64 MiB; deep recursion
  overflows at a different depth than under gc.
- `append` grows capacity by its own rule.
- Not supported: complex arithmetic, `runtime.SetFinalizer`,
  `runtime.Caller` and stack traces, `reflect.Value.Call` and `MakeFunc`,
  packages outside the main module, and cgo.

## Requirements

- Go 1.26 to build Aether. The module (`github.com/stevenstank/aether`) uses
  only the standard library.
- GNU binutils (`as`, `ld`) for x86-64 ELF, and a Linux x86-64 host to run the
  output. Tested with binutils 2.42.
- The official Go toolchain to run the tests.

## Tests

```
go test -timeout 75m ./...    # the full suite takes about 45 minutes
go test -short ./...          # skips the slowest tests, including the GOROOT corpus
```

Tests that need GNU `as`/`ld` skip with a message when they are missing.

## Documentation

- [Architecture](docs/ARCHITECTURE.md): the pipeline, the IR, the backend, the
  runtime interface, and package rules
- [Semantics](docs/SEMANTICS.md): the supported subset, divergences from gc,
  and the support matrix with the tests behind it
- [Decisions](docs/DECISIONS.md): the decision register
- [Testing](docs/TESTING.md): how correctness is checked
- [Benchmarks](docs/BENCHMARKS.md): measurement rules, the harness, and
  recorded results
- [Roadmap](docs/ROADMAP.md): what was built in which phase, and the final
  state
- [AGENTS.md](AGENTS.md): working rules for contributors and coding agents
