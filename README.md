# aether

Aether is an independent compiler for the Go programming language, written in
Go, targeting native Linux x86-64 executables through its own intermediate
representation and backend.

> **Status: Phase 5 is in progress; Phase 4 was accepted by the owner on
> 2026-11-03.** Aether compiles programs in its supported subset, **S2**, into
> static Linux x86-64 executables. Its own backend selects every instruction and
> its own runtime provides process start, printing, panics, and stack-overflow
> detection; GNU `as` and `ld` only assemble and link. S2 is S1, the first
> milestone's subset (one `main` function with `int` variables, `+ - *`, nested
> blocks, and `println`), plus functions with `int` parameters and results and
> stack-overflow detection (increment 4.2), `bool`, `if`, and `for` (increment
> 4.1), multiple results (4.3), every integer type with conversions and bit
> operators (4.4), `/ % << >>` with run-time panics (4.5), package-level `var`
> and `const` (4.6), and `switch` (4.7).
>
> Phase 5 has started. `aether build` now promotes functions to SSA form
> (D-006), keeps values in registers where it can (D-026, D-027), and selects
> shorter forms for comparisons, branches, and constants (D-029), and passes
> arguments and results in registers (ABI-R1, D-030, D-031; `-O0` keeps the
> stack convention ABI-S0). It computes arithmetic in its result's register and
> folds constants and removes dead code. Copy propagation has nothing to do
> after promotion; the register moves the backend emits are reduced by
> coalescing in register allocation.

## What works today

```
go build -o aether ./cmd/aether
./aether check prog.go
./aether build -o prog prog.go
./prog
```

`aether check` parses and type-checks the program with the standard library's
`go/parser` and `go/types`; Aether reuses these, it does not implement them.
It then runs Aether's own subset gate and reports one of the following:

| Exit | Meaning |
|---|---|
| 0 | the program is inside S2 (no output) |
| 1 | not valid Go (`invalid`) |
| 3 | valid Go outside S2 (`unsupported`, with a feature name) |
| 2 | usage error |
| 4 | internal compiler error |
| 5 | GNU `as` or `ld` missing, not identified, or failed (`build`) |

Diagnostics go to stderr as `file:line:col: class: message`. See D-018 in
[docs/DECISIONS.md](docs/DECISIONS.md).

For a program inside S2, `aether check` also lowers it to Aether's IR and
verifies the IR; a failure there is an internal error (exit 4).

`aether build -o OUT prog.go` uses the same codes. It emits Aether's
assembly, assembles and links it with GNU `as`/`ld` together with Aether's
runtime, and writes `OUT` only if every step succeeds; an existing `OUT` is
replaced only then. `-x` prints the commands run and the tool versions,
`-work` keeps the work directory, and `-O0` builds without SSA promotion or
registers, with every value in a stack cell. See D-022 and D-028.

`aether tui [DIR]` is a terminal UI over the same two commands, for the
programs under `DIR` (default `.`): an explorer and source viewer, a picker
of the directories with files of package `main`, the build flags above,
each step of a build as it runs, and the diagnostics, each linked to its
source line. It runs `check` and `build` in its own process and reports
the same diagnostics and exit codes; `?` lists its keys. The mouse
clicks and scrolls what the keys select and scroll (`m` turns it off;
`AETHER_TUI_MOUSE=0` never turns it on). It needs a
terminal (exit 2 otherwise) and does not run the built program. See D-061.

The IR interpreter is a test oracle and has no command. Tests compare the
interpreter and the built executables with the gc-built binary.

Run the tests with `go test -timeout 45m ./...`; the full suite needs more than
the default 10 minutes. `go test -short ./...` skips the gc
cross-check, the gc differential test, the binary test, and the GOROOT corpus
sweep.

## What Aether aims to become

The goal is a compiler for progressively broader portions of the real Go
language that generates machine code itself, rather than delegating to the
official Go toolchain, gcc, or LLVM. It will support a **declared subset** of
Go for a long time. Full Go compatibility is a long-term ambition, not a
current or near-term property. See [docs/VISION.md](docs/VISION.md).

| | |
|---|---|
| Implementation language | Go 1.26 |
| Source language | Go (language version go1.26), as a documented subset |
| Initial target | Linux x86-64, static, no libc |

## Planned pipeline

```
Go source
  → go/parser + go/types      (reused standard-library frontend)
  → subset gate               (rejects anything not yet supported)
  → Aether IR                 (+ reference interpreter used as a test oracle)
  → SSA (slot promotion) + constant folding, dead code elimination
  → amd64 backend             (register allocation, instruction selection, frames)
  → GNU assembly → as → ld    (GNU binutils: translate and link only)
  → static ELF executable
```

The frontend (`go/parser`, `go/types`) is reused.

**Aether owns:**
- the IR, lowering, and optimizer
- instruction selection, register allocation, and stack layout
- assembly emission
- the runtime
- the semantics of the generated program

**GNU `as`** translates Aether's assembly into object code, and **GNU `ld`**
links the objects into the executable. Both are accepted as initial and
potentially long-term dependencies. The exact ownership boundaries are in
[docs/VISION.md](docs/VISION.md) and [docs/DECISIONS.md](docs/DECISIONS.md)
(D-007, D-008).

## Prerequisites

- Go 1.26, to build Aether (module `github.com/stevenstank/aether`, standard
  library only).
- The official Go toolchain, to run the tests. They use it as an oracle and
  for `go list`.
- GNU binutils (`as`, `ld`) targeting x86-64 ELF, for `aether build`, and a
  Linux x86-64 host to run the executables. Verified with binutils 2.42. Tests
  that need them skip with a message when they are missing.

## Current limitations

- Only S2, floats, string constants, arrays and structs (Phase 6 increments
  6.1 to 6.3), pointers (Phase 7 increment 7.1), slices (increment 7.2),
  and strings made at run time, with comparison, rune literals, and the
  `[]byte`, `[]rune`, and integer conversions (increment 7.3), methods
  of array and struct types (Phase 8 increment 8.1), and func values of
  functions and methods (increment 8.2), closures (increment 8.3), and
  interfaces with type assertions and type switches (increment 8.4), and
  maps with `for range` over them (increment 8.5), and `defer`, `panic`,
  and `recover` (increment 8.6), and named results (increment 8.7), and
  generic functions and types, compiled per instance (increment 8.8), and
  goroutines, channels, and `select` on one thread (Phase 10 increments
  10.2 and 10.3), and defined types of every supported underlying type
  and the blank identifier (Phase 11 increment 11.2), and `for range`
  over integers, arrays, slices, and strings, labels, `goto`, and `init`
  functions (increment 11.3), and several files and packages of the main
  module (increment 11.4), and `iota`, integer `min` and `max`,
  `fallthrough`, and variadic functions (increment 11.5), and the
  packages `runtime`, `os`, `sync`, and `sync/atomic` in part (increment
  11.6), and generic code of other packages, `cmp`, `slices`, `sort`,
  `maps`, and `errors` (increment 11.7, first part), and complex numbers
  without arithmetic and part of `reflect` (increment 11.8, first part),
  and `fmt` (increment 11.8, second part), are supported: no complex arithmetic; no range over functions; no type
  aliases. Panics print no
  traceback.
- `//go:build` lines and the directives `//go:noinline`, `//go:norace`,
  `//go:nocheckptr`, and `//go:registerparams` are accepted and ignored
  (D-049); every other directive is rejected.
- `TestGorootRun` publishes the pass rate on GOROOT's `// run` tests in
  `cmd/aether/testdata/goroot/run.golden` (D-049).
  The heap is collected by a conservative mark-sweep collector (D-046).
- A program is the files of `package main` in one directory, named on the
  command line, and the packages of its module (the nearest `go.mod`) that
  it imports (increment 11.4), and the standard-library packages
  `unicode/utf8`, `unicode`, `math/bits`, `math` (without `Exp`, `Log`,
  and their callers), and `strconv`, compiled from `$GOROOT/src`, which
  must be go1.26 (increment 11.5), and Aether's own `runtime` (`GOOS`,
  `GOARCH`, `GC`, `Gosched`, `NumGoroutine`), `os` (`Args`, `Exit`,
  `Stdin`, `Stdout`, `Stderr`, and since Batch 2 files by name and the
  environment, without `Stat` and `ReadDir`), `time` and timers since
  Batch 4, `sync` (`Mutex`, `RWMutex`, `WaitGroup`, `Once`,
  `Pool`),
  and `sync/atomic` (increment 11.6), and `cmp`, `slices`, `sort`,
  `maps`, and `errors` (increment 11.7), with another package's generic
  code instantiated with any package's types since Batch 3, and `unsafe`,
  `strings`, and `bytes` (increment 11.7), and Aether's own part of
  `reflect` with `fmt` from GOROOT (increment 11.8).
  Everything outside S2 is **rejected with an explicit diagnostic**. The
  diagnostic's text still says "subset S1" (`SEMANTICS.md` §Subset S2).
- The optimization passes are constant folding and dead code elimination. By default, values are kept
  in registers where possible and arguments and results are passed in
  registers; values live across a call stay in stack cells. `-O0` folds
  nothing and keeps every value in a stack cell.

## First milestone

Compile a single-file, import-free `package main` program into a static
executable whose instructions Aether's backend generated. The program uses
`int` local variables, `+ - *` with Go's wraparound semantics, nested blocks,
and the `println` builtin. This is subset S1. It was reached in Phase 3; see
[docs/SEMANTICS.md](docs/SEMANTICS.md#subset-s1-accepted-d-012).

The acceptance test checks:
- that Aether accepted, type-checked, and lowered the program to its own IR
- that Aether's backend emitted the assembly
- that rebuilding the executable from that assembly with GNU `as` and `ld`,
  independently of Aether, gives byte-identical output, so no Go compiler was
  involved
- that the program's output matches the official Go toolchain's
- that invalid and unsupported programs fail clearly and leave no output file

See [docs/ROADMAP.md](docs/ROADMAP.md#milestone-1-acceptance-test).

## Documentation

- [Vision](docs/VISION.md): goals, non-goals, what "independent" means
- [Architecture](docs/ARCHITECTURE.md): pipeline, stage boundaries, diagnostics, runtime boundary
- [Semantics](docs/SEMANTICS.md): compatibility policy, subsets S1 and S2, support matrix
- [Roadmap](docs/ROADMAP.md): phased milestones with acceptance criteria
- [Decisions](docs/DECISIONS.md): decision register (accepted and proposed)
- [Testing](docs/TESTING.md): testing strategy
- [Benchmarks](docs/BENCHMARKS.md): measurement strategy, harness, and
  baselines
- [AGENTS.md](AGENTS.md): working rules for contributors and coding agents
