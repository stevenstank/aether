# Roadmap

Aether was built in phases, each ending when its results could be reproduced
from the repository. Development closed on 2026-12-04, after Phase 16. This
file records what each phase delivered, the final state, and the Milestone 1
acceptance test, which `cmd/aether/m1_test.go`
implements. The detail of every design is in [DECISIONS.md](DECISIONS.md), and
what is supported is in [SEMANTICS.md](SEMANTICS.md).

## Phases

| Phase | Delivered | Decisions |
|---|---|---|
| 0. Design | Architecture, subset S1, decision register; GNU `as`/`ld` accepted long-term | D-001–D-017 |
| 1. Frontend, diagnostics, subset gate | `aether check`, exit codes, the classification corpus, the GOROOT gate sweep, `FuzzCheck` | D-018–D-020 |
| 2. IR and interpreter | The S1 IR, lowering, verifier, printer, interpreter, IR goldens; differential tests against gc | D-021 |
| 3. First native executable (Milestone 1) | amd64 backend, runtime, `aether build`, the provenance test below | D-022 |
| 4. Functions, control flow, integer types (S2) | Calls (ABI-S0), stack-overflow detection, `bool`, `if`, `for`, `switch`, all integer types, division and shifts with panics, globals and `Init`; negative controls | D-009, D-011, D-023, D-024 |
| 5. SSA and register allocation | Slot promotion, register allocation, `-O0`, instruction selection, ABI-R1, constant folding, DCE, coalescing; the benchmark harness | D-006, D-025–D-031 |
| 6. Composite values without the heap | Floats, string constants, arrays, structs | D-032–D-034 |
| 7. Heap, pointers, slices | Pointers, a bump allocator, slices, strings made at run time | D-010, D-035–D-037 |
| 8. Methods to generics | Methods, func values, closures, interfaces, maps, defer/panic/recover, named results, generics | D-038–D-045 |
| 9. Garbage collection | Conservative mark-sweep collector, noscan allocations, `FuzzGC` | D-046, D-047 |
| 10. Concurrency | Goroutines, channels, `select`, the scheduler in generated IR | D-048 |
| 11. Packages, standard library, conformance | The loader, overlays, `fmt` from GOROOT source, `reflect`, `TestGorootRun` | D-049 |
| Capability batches | `errors.As`, `os` files and environment, generics hosted across packages, `math.Exp`/`Log`, `time`, range over functions, `encoding/json`, `net`, `net/http`, runtime hardening, preemption | D-050–D-060 |
| Reliability campaign | Bug-hunting in existing scope; see below | — |
| 12. Terminal UI | `aether tui`, with mouse support | D-061 |
| 13. Documentation consolidation | Phase reports, review logs, and experiment diaries removed; each document describes the current compiler; `VISION.md` merged into the README; `aether help` brought up to date | — |
| 14. Runtime optimization I | From the 2026-12-01 comparison with gc: goroutine stacks kept until idle for a collection cycle (A1, done); free heap pages kept up to the next cycle's budget and released when the heap grows past them (B1 with X, done) | D-062, D-063 |
| 15. Register allocation I | Values live across calls split, in registers between calls (step 1); stores placed and spills weighted by loop depth, single uses read from cells (step 2); `float64` values in vector registers (step 3) | D-064, D-065 |
| 16. Inlining and aggregates | Inlining of small direct calls (step 1); scalar replacement of frame memory objects (step 2); redundant nil checks (step 3) | D-066, D-067, D-068 |
| Closure | Final documentation audit: final state recorded, stale claims corrected, committed build products removed; no compiler change | — |

## Reliability campaign

After Phase 11, a campaign looked for bugs in supported programs without adding
language features: longer fuzzing with a fixed worker count (`tools/fuzz.sh`),
more differential edge cases, collector and concurrency stress, larger programs
combining features (`TestReliability`, `cmd/aether/testdata/reliability`), and
triage of the GOROOT tests rejected as `unsupported` (`TestGorootTriage`).
Items referred to elsewhere:

- **R.1** The reliability harness and first programs. Found that a type argument
  the copy cannot write was rejected at each use instead of once.
- **R.2** Embedded fields of instance types; `defer` of `close` and `delete`;
  `defer` and `go` of variadic calls.
- **R.3** Type tests made redundant or impossible by a type argument; `switch`
  on arrays and structs; interface case values.
- **R.4** Variadic calls with a call's results; variadic methods, interface
  methods, func types, func values, and literals.
- **R.5** Five more reliability programs; no bugs found.
- **R.6** `sort.Slice`, `SliceStable`, and `SliceIsSorted`, through Aether's
  `internal/reflectlite`.

## Final state

Aether is closed as a development project. Phases 0–16 are complete and no
further phase is planned. The last development commit is `7b43439` (Phase 16);
the closure changed only documentation, test comments, and repository
hygiene. Aether compiles the subset defined in [SEMANTICS.md](SEMANTICS.md).
Phase 14 carried out the runtime memory-release items (A1, B1 with X) of the
optimization roadmap in `benchmarks/2026-12-01-gc`; their measurements are in
`benchmarks/2026-12-02-runtime-b1x`. Phases 15 and 16 recorded theirs in D-064
to D-068. The outcome of every roadmap item is recorded next to it in
[`benchmarks/2026-12-01-gc`](benchmarks/2026-12-01-gc/README.md#optimization-roadmap).

Last validated on 2026-12-04, at the end of Phase 16: the full suite (44
minutes), `go vet ./...`, and gofmt passed, and so did `FuzzCheck` (60 s),
`FuzzGC` (10 min), and `FuzzGenerated` (50 min: 25 of baseline coverage, then
2,937 mutated inputs, 71 new), all with 6 workers, after fuzz workers stopped
sampling the heap profile (fuzz incident FI-3, `TESTING.md`). Against the end of
Phase 15, executed instructions fell by up to 67% (g10) and `.text` grew 8.6%
over the comparison workloads (`s02_fmt` 11.8%). The frozen evaluations last
passed at the end of Phase 12 (2026-11-28) (v1 212 of 212, v2 250 of 250).
On GOROOT's `test/` directory, 798 of 1,005 `// run` tests pass and 207 are
rejected as `unsupported`, with none miscompiled (`run.golden`).

**Never built.** Each is described where it is linked:
- Language and library: complex arithmetic; `runtime.Caller`, `Callers`,
  stack traces, `Goexit`, and `SetFinalizer`; `reflect.Value.Call` and
  `MakeFunc`; `iter.Pull`; packages outside the main module; cgo
  ([SEMANTICS.md](SEMANTICS.md)).
- Execution model: one OS thread for all goroutines (D-048); a conservative,
  non-moving collector, since a precise one needs stack maps (D-046); panics
  without tracebacks (V-3).
- Code generation: DWARF, escape analysis, callee-saved registers, and
  scalar replacement beyond frame objects
  ([ARCHITECTURE.md](ARCHITECTURE.md#not-implemented)); items 4, 8, and 10 and
  the rest of items 5, 7, and 9 of the 2026-12-01 optimization roadmap.
- Targets and tools: one architecture (x86-64 Linux); GNU `as` and `ld` remain
  the encoder and linker (D-008).

**Unresolved at closure.** Two measured regressions were never explained:
`b08_ackermann` 20% slower with instruction selection (D-029; no longer
visible by the end of Phase 5, `benchmarks/2026-11-08-phase5`, cause never
established), and g05 1.04× after scalar replacement (D-067; unchanged by
D-068). Whether fuzz incident FI-1's first failure was the coordinator race
cannot be known (`TESTING.md`).

**TUI limitations.**
- It does not run the built program (only `internal/toolchain` starts
  processes), edit files, cancel a run, or support dragging.
- A panic in a goroutine other than the event loop, or a fatal runtime error in
  the compiler (such as stack exhaustion), ends the process without restoring
  the terminal. Input decoding is fuzzed (`parseKeys`), and a panic during a run
  is recovered as an internal diagnostic.
- SIGQUIT keeps Go's stack dump and leaves the terminal raw.
- A panic in the event loop exits with status 2, the usage-error status.

## Milestone 1 acceptance test

The first milestone was an executable whose instructions Aether's backend
generated, with no Go compiler involved. `TestMilestone1`,
`TestMilestone1Rejections`, and `TestMilestone1Determinism`
(`cmd/aether/m1_test.go`) still check it on the corpus program
`cmd/aether/testdata/check/s1_03_milestone1.go`:

```go
package main

func main() {
	a := 6
	b := 7
	var c int = a*b - 2
	c += 2
	{
		a := -a
		println(a, c)
	}
	big := 9223372036854775807
	big++
	println(a, big)
}
```

Expected: empty stdout, exit status 0, and this stderr, confirmed against a
gc-built binary in the test itself:

```
-6 42
6 -9223372036854775808
```

**Procedure.** Build the reference with `go build` and run it (gc is only the
oracle). In a fresh directory, run `aether check`, then
`aether build -x -work -o out`, keeping the work directory and command log. Run
`out`. Then apply:

- **P1: accepted, checked, and lowered by Aether.** `check` accepts it; the
  in-process frontend and gate accept it; the lowered IR verifies and matches its
  reviewed golden; the interpreter reproduces gc's output.
- **P2: Aether emitted the instructions.** The in-process backend applied to that
  IR gives assembly byte-identical to `prog.s` in the work directory, which
  defines `main.main`. The runtime `.s` files there equal `internal/amd64/rt/*.s`
  and do not define `main.main`. `internal/amd64` imports no `go/*` package.
- **P3: independent reconstruction.** The test harness itself, not Aether,
  resolves and identifies GNU `as` and `ld`, runs them with the documented
  commands and environment on the P2 assembly and the repository runtime, and
  gets an executable **byte-identical** to `out`. This is what proves the
  executable is exactly GNU `as`/`ld` applied to Aether's assembly; it does not
  rely on Aether's own log.
- **P4: correct behavior.** `out` matches gc and the interpreter in stdout,
  stderr, and exit status. The values recorded in `SEMANTICS.md` (case S1-03) are
  only a cross-check.
- **P5: clear failures, nothing misleading left behind.** Programs using a still
  unsupported construct exit 3 with a positioned `unsupported` diagnostic; cases
  S1-N01 to S1-N05 exit 1; a failing `ld` stand-in on `PATH` exits 5. None
  creates the output, and the gate failures produce no `.s` or `.o`. A
  pre-existing output file is left byte-for-byte unchanged by a failed build.
  (Phase 3's rejection variants, such as `/`, `if`, and `import "fmt"`, have been
  replaced in the test by constructs that are still unsupported.)
- **P6: reproducible.** Two builds with the same Aether binary, source, flags,
  and tools, but a different work directory, current directory, output path,
  and an extra unrelated environment variable, give byte-identical `.s` files and
  executables. Reproducibility across binutils versions, Aether builds, or hosts
  is not claimed.

**Supporting evidence**, checked but not sufficient on its own: the `-x` log
lists exactly the identification commands and one `as` per file and one `ld`;
the `os/exec` dependency test; a rebuild with `PATH` restricted to the two tools;
`readelf` shows a static ELF64 x86-64 executable without gc's sections; `nm`
shows only `main.*`, `_start`, runtime symbols, and linker symbols; `objdump`
shows `main.main`'s instructions in `prog.o` and `out` matching `prog.s`. `go version`
is not used, since it exits 0 for non-Go files (E1).
