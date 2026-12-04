# Testing

The goal of every test layer is to catch a program Aether accepts and then
compiles wrongly. The governing decisions are D-003 (diagnostic classes), D-005
(the interpreter as oracle), and D-014 (gc as oracle).

## Principles

1. **Never silently miscompile.** A wrong result is the worst outcome; an
   explicit `unsupported` is always acceptable.
2. **The spec is normative, gc is the oracle.** Where the spec leaves behavior
   unspecified, tests do not depend on gc's choice (`SEMANTICS.md` §Evaluation
   order).
3. **Every bug gets a regression test** with its fix.
4. **Tests are deterministic.** Compared output never depends on time, map
   order, scheduling, or host paths.
5. **Coverage is a way to find untested code, not evidence of correctness.**

## Running the tests

```
go test -timeout 75m ./...    # the full suite, about 45 minutes
go test -short ./...          # skips the slowest tests, including the GOROOT corpus
```

Tests that need GNU `as`/`ld` or a linux/amd64 host skip with a message naming
what is missing; they never pass silently. Tests may start processes (`go
build` of reference programs, `go list`, the built `aether` binary); the
`os/exec` rule of `ARCHITECTURE.md` applies to compiler code only.

The official toolchain may build reference binaries and run `go test`. It never
builds the program under test; the provenance test (`ROADMAP.md` §Milestone 1
acceptance test) proves that for the executables Aether produces.

## Distinguishing compiler bugs from subset limitations

Every corpus program in `cmd/aether/testdata/check/*.go` declares its expected
outcome in a header:

```go
// aether:expect run
// aether:expect unsupported <feature>
// aether:expect invalid
// aether:gc valid|invalid|skip <reason>   (optional)
```

- `<feature>` is a name from the `SEMANTICS.md` feature table.
- `aether:gc` records what gc does with the file when that is not the default
  (valid Go unless the file expects `invalid`). For example, a body-less
  `func main()` is `unsupported` for Aether and `invalid` for gc (D-020).
- Each file has a reviewed `.golden` with the exact stderr of `aether check`;
  each `run` file also has a reviewed `.ir` with its lowered IR. Regenerate them
  only on purpose, and review the diff:
  `go test ./cmd/aether -run 'TestCheckCorpus|TestLowerCorpus' -update`.
- `TestCorpusAgainstGc` builds every corpus file with gc to confirm its declared
  validity.
- `TestFeatureTableMatchesGate` (`internal/gate`) checks that the gate's
  registry and the `SEMANTICS.md` feature table name the same features.

Outcomes are classified like this:

| Expected | Actual | Classification |
|---|---|---|
| `run` | matches the oracle | pass |
| `run` | different output or exit status | **bug** (miscompilation) |
| `run` | `unsupported` | **bug** if the feature is in the support matrix; otherwise the expectation is wrong |
| `run` | `internal` or a crash | **bug** |
| `unsupported X` | `unsupported X` | pass (a known limitation) |
| `unsupported X` | accepted | **bug** if X is not in the matrix (the gate leaks); otherwise update the test |
| `invalid` | `invalid` | pass |
| `invalid` | accepted or `unsupported` | **bug** (misclassification) |
| any | `tool` (exit 5) | environment problem, reported, not a pass |

An `internal` error is always a bug, even when it is a clean refusal. A program
with an import of an unknown package is `unsupported` even if it also has a
type error (D-003 precedence).

## Test layers

### Unit and golden tests

One package per stage: frontend configuration and error conversion, every gate
rule, the IR builder, verifier (a negative test per invariant), and printer,
lowering of each construct, each interpreter operation, the backend's
selection, frames, allocation, and checkers, and the toolchain's tool errors.
Golden files cover diagnostics, IR, and a few assembly outputs; behavior tests
stay primary because assembly goldens are brittle.

The dependency rules (`cmd/aether/deps_test.go`) check the import graph with
`go list -deps`: no `go/*` in `diag`, `ir`, or `amd64`; `os/exec` only through
`toolchain`; `syscall` only in the allowed files; no `go/importer` or
`go/build`.

### End-to-end tests

`TestBuildCorpus` builds and runs every `run` corpus program. Other build
tests cover:
- large frames under small `ulimit -s` (`TestBuildLargeFrame`) and the runtime's
  stack mapping, guard page, and V-1 failure (`TestRuntimeStack`,
  `TestRuntimeStackGuard`);
- output safety: refused outputs (symbolic links, FIFOs, hard links to the
  input), cleanup after tool failures, `-work` after a failure, and unwritable
  work or output directories (`TestBuildOutputRefusals`, `TestBuildCleanup`,
  `TestBuildFileFailures`), each verified with negative controls;
- tool failures with stand-in tools on `PATH` (missing, non-GNU, failing): a
  `tool` diagnostic, exit 5, no output.

Races on the output path, death by a signal, and a failing final `rename` are
not tested (`ARCHITECTURE.md` §8).

### Differential testing against gc

For each program expected to run:
1. Build it with gc, `go build` in a temporary module outside the repository,
   with `GOTOOLCHAIN=local` and `GOAMD64=v1`, and run it. Never `go run`, which
   changes the exit status (E1).
2. Run it in the interpreter and as the executable `aether build` makes.
3. Compare stdout, stderr, and exit status across all three, normalizing only
   the divergences in `SEMANTICS.md` §Known divergences: the panic comparison
   rule for programs that panic and the overflow comparison rule for unbounded
   recursion.

Test programs avoid behavior the spec leaves unspecified, and the places where
Aether's choice differs from gc's are pinned by Aether-only tests instead
(`TestGlobalReadOrder`, `TestMapRangeOrder`, `TestScheduleOrder`, and others
named in the divergence table). The gc version is recorded in the test log.

`TestDifferentialAgainstGc` runs every `run` corpus program and 200 generated
programs, plus programs from each feature generator. The cases S1-01 to S1-10
and S1-N01 to S1-N05 are in the corpus; their recorded gc results serve only as
a cross-check that the oracle has not changed.

**Generated programs.** `cmd/aether/gen_test.go` derives a random program from
a seed, using every construct of the core subset with values chosen to wrap,
divide by zero, and shift by negative or oversized counts, so some programs
panic and are compared by the panic rule. A generated constant that overflows
must be rejected by both Aether and gc for that reason. Feature generators
(`gen_agg_test.go`, `gen_ptr_test.go`, `gen_slice_test.go`, `gen_str_test.go`,
`gen_method_test.go`, `gen_funcvalue_test.go`, `gen_closure_test.go`,
`gen_iface_test.go`, `gen_map_test.go`, `gen_named_test.go`,
`gen_generic_test.go`, `gen_chan_test.go`, `gen_alloc_test.go`) add the later
features. Programs never combine a call with an operand it may change in one
statement (V-4).

**The S2 suite** is the corpus `run` programs, the first generated programs,
and the stack-overflow programs, a fixed set several tests build in every
variant (`TestNativeSSASuite`, `TestO0CrossCheck`, the benchmark harness).

**Larger programs.** These run against gc natively, with and without `-O0`, and
most of them also in the interpreter:
- `TestPackagePrograms`: programs of several packages (`testdata/packages`);
- `TestStdPrograms`: standard-library programs (`testdata/std`);
- `TestOSPrograms`: file system and environment programs, comparing the
  directory they leave;
- `TestNativePrograms`: networking, `net/http`, cleanups, and preemption
  (`testdata/net`, `testdata/native`), natively only, also under collector
  stress;
- `TestReliability`: programs that combine many features
  (`testdata/reliability`), also under `AETHER_GCSTRESS`, with
  `-reliability.runs` repeating native runs.

`TestLayoutAgainstGc` compares `unsafe.Sizeof`, `Alignof`, and `Offsetof` of
tricky types with the layout lowering uses.

### Negative controls

`TestNegativeControls` (`cmd/aether/controls_test.go`) plants known bugs, each
as a text replacement in its own copy of the module, never in the working tree,
and requires that the named tests fail with matching output, while an unmodified
copy passes. The controls cover branch targets, signed and unsigned condition
codes, canonicalization, division and shift special cases, initialization order,
switch lowering, the stack check, instruction selection, and ABI-R1's copies.
A copy that does not build counts as a failed control, not a detection.
Skipped under `-short`.

### Garbage collection and runtime

`TestGCStress` runs every corpus program, generated allocation programs, and
every generator with `AETHER_GCSTRESS=1`, which collects often and poisons freed
memory, so a missing root shows as wrong output or a crash. `TestGCMemoryBound`
checks the heap bound of V-5. Runtime routines are also tested directly: integer
and float formatting at edge values (`TestPrintFloat`), panic messages, exit
statuses, stdout versus stderr, and writes to closed or full outputs.

### Optimization cross-checks

- Every end-to-end and differential test runs the default build, and
  `TestO0CrossCheck` builds the S2 suite with and without `-O0`; results must be
  identical to each other and to the oracle.
- `TestNativeSSASuite` builds the S2 suite as lowered and promoted.
- `TestSelectDifferential` runs every selected instruction form on boundary
  values of all integer types, with values in registers and in cells, against
  gc, `-O0`, and the interpreter.
- The checkers (`checkAllocation`, `checkSelection`, `checkArith`, `checkR1`,
  `checkCells`) run on every function emitted; a failure is an `internal`
  error.
- Constant folding is checked against the interpreter
  (`internal/opt/fold_oracle_test.go`), and the verifier runs after every pass
  in tests.

### Conformance corpus

`TestGorootRun` (`cmd/aether/goroot_test.go`, D-049) builds every test in
`$GOROOT/test` whose directive line is exactly `// run`, skips those whose build
constraints exclude linux/amd64, runs the rest, and applies testdir's rule: exit
0, with stdout and stderr together equal to the `.out` file, or empty without
one. Each test is `pass`, `skip`, `unsupported FEATURE`, or `bug KIND` (`invalid`,
`internal`, `output`, `exit N`, `signal`, `timeout`). The reviewed golden
`cmd/aether/testdata/goroot/run.golden` lists them and ends with the counts,
which are the published pass rate. A changed class fails the test until the
golden is regenerated with `-update` and reviewed. `TestGorootTriage`
(`-goroot.triage=FILE`) groups the `unsupported` tests by their first
diagnostic. The corpus is read in place from GOROOT, not copied (its license
would need handling).

### Practical evaluations

`eval/practical` and `eval/practical-v2` hold ten ordinary programs each,
written without regard to the subset, with inputs and a harness that compares
Aether and gc builds. They are separate modules, outside `go test ./...`. v2's
sources are frozen (`FREEZE.sha256`), and `run.sh` refuses to run if they
change. Their reports are `REPORT.md` in each directory.

## Fuzzing

Native Go fuzz targets in `cmd/aether`:
- **`FuzzCheck`**: arbitrary input never panics or produces an `internal`
  diagnostic; accepted programs are lowered, verified, and interpreted.
- **`FuzzGenerated`**: fuzzes the generator's seed, so nearly every input
  reaches lowering, the verifier, promotion, the passes, inlining,
  scalarization, and nil checks, the interpreter (before and after each), and
  native builds, the default build's among them.
- **`FuzzGC`**: allocation-heavy generated programs under collector stress.

Run them with `tools/fuzz.sh TARGET DURATION [WORKERS]`. It uses 3/8 of the
CPUs by default, saves the complete output to `$FUZZOUT/TARGET.out`, and
reports the exit status, the corpus size before and after, and whether the run
got past baseline coverage and mutated inputs (exit 3 if not). A 60 s
`FuzzGenerated` run never gets past baseline coverage, so it needs about 50
minutes: with 2,847 cached inputs and 6 workers, baseline coverage took 25
minutes on 2026-12-04, leaving 25 to mutate. When a fuzzer finds a bug, its
input is committed under `cmd/aether/testdata/fuzz/`, so plain `go test`
replays it.

**Never truncate fuzz output, and never run one worker per CPU.** The first two
incidents are why; the third is why workers turn off heap profiling:

- **FI-1** (2026-10-24). A 180 s `FuzzCheck` run failed at its end with no input
  recorded, and its output had been piped through `tail`, so the message was
  lost. Replaying all 2,976 cached inputs and rerunning the original command
  passed. On 2026-11-14 a run with full output failed the same way with
  `context deadline exceeded`: a race in Go's fuzzing coordinator between the
  `-fuzztime` deadline and its child context, not a property failure. Whether
  the first failure was the same cannot be known.
- **FI-2** (2026-11-21). `FuzzGenerated` runs with 16 and then 8 workers on 16
  CPUs failed when a worker died: Go's fuzz worker panics (`deadlocked!`) if one
  call takes over 10 s, and each input takes about 2 s alone while each worker
  keeps about 3 CPUs busy. The recorded inputs passed on replay. Hence the
  default of 3/8 of the CPUs.
- **FI-3** (2026-12-04). Three 6-worker `FuzzGenerated` runs on 2026-12-03
  failed during baseline coverage, 42 to 56 minutes in, with `fuzzing process
  hung or terminated unexpectedly: exit status 2`: the 10 s limit of FI-2. Each
  worker slowed the longer it ran: the passing run of 2026-11-28 had also nearly
  halved its baseline rate by its end. The cause was the runtime's heap profile:
  each sampled allocation's call stack gets a bucket that is never freed, every
  collection walks all buckets, a worker's inputs keep reaching new stacks, and
  one input collects about 340 times. In one process, CPU per input grew from
  1.8 s to 4.2 s over 240 inputs; with `GODEBUG=memprofilerate=0` it stayed at
  1.5 s. Under the fuzzer, six workers went from 3.5 s to 5.5 s per input in 20
  minutes. The fuzz targets now set `runtime.MemProfileRate` to 0 in worker
  processes (`stopMemProfileInFuzzWorker`); no check changed.

## Reproducibility

Two builds must give byte-identical diagnostics, IR, assembly, and executables
when the Aether binary, source, flags, and tool versions are the same, even if
the work directory, current directory, output path, and unrelated environment
variables differ (`TestMilestone1Determinism`). Nothing in the output may
contain absolute or temporary paths, timestamps, or build-ids (D-008). Identity
across binutils versions, Aether builds, or hosts is not claimed.

## Provenance

The Milestone 1 acceptance test (`ROADMAP.md`) shows that an executable's code
came from Aether's backend and only GNU `as` and `ld` turned it into machine
code. Its decisive check is that the test harness itself rebuilds the executable
from Aether's assembly and the runtime sources and gets identical bytes. The
`-x` log, the dependency test, a restricted-`PATH` rebuild, `objdump`
correspondence, and the absence of gc's ELF sections and `runtime.*` symbols are
recorded as supporting evidence only: a log can be incomplete, and a binary can
lack gc's sections without having been built by Aether.
