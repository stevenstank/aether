# Aether Roadmap

Phases are defined by **observable results**, not dates or activity. A phase is
complete only when its completion evidence exists and can be reproduced from
the repository. Decisions are referenced by ID from
[`DECISIONS.md`](DECISIONS.md). Subsets (S1, S2, …) are defined in
[`SEMANTICS.md`](SEMANTICS.md).

Changes from the sequence in the Phase 0 brief:
- **Parsing and semantic analysis are merged into Phase 1.** Both are reused
  (D-001, D-002), so the real work is the driver, diagnostics, and subset gate.
- **SSA and optimization (Phase 5) come before composite types.** Register
  allocation and stack-map design should exist before heap and GC work, which
  depend on them (D-010).
- **Garbage collection is its own phase (9).** It is separated from heap
  allocation (7) and from concurrency (10).

Every phase from Phase 1 onward includes these requirements, which are not
repeated in each phase below:
- `go vet ./...` and `go test ./...` pass.
- New behavior has tests.
- Documentation is updated in the same change (`AGENTS.md`).

---

## Phase 0: Foundation and architecture (complete; owner review 2026-10-24)

- **Objective:** a researched, internally consistent design.
- **Scope:** documentation and decisions only.
- **Exclusions:** any Go code, `go.mod` (D-015).
- **Deliverables:**
  - `AGENTS.md`, `README.md`
  - `docs/VISION.md`, `ARCHITECTURE.md`, `SEMANTICS.md`, `ROADMAP.md`,
    `DECISIONS.md`, `TESTING.md`, `BENCHMARKS.md`
- **Acceptance criteria:**
  - The documents agree with each other.
  - Proposed decisions are not described as accepted anywhere.
  - The first milestone does not depend on gc.
- **Tests:** none (no code).
- **Risks:** the design is unvalidated until Phases 2 and 3.
- **Completion evidence:** owner review, done 2026-10-24. The review:
  - accepted D-012 (S1) with clarifications
  - confirmed the module path (D-015)
  - accepted GNU `as`/`ld` as initial and potentially long-term dependencies
    (D-008)
  - restructured the Milestone 1 provenance checks

  All of this is recorded in the `DECISIONS.md` review log.

## Phase 1: Frontend driver, diagnostics, subset gate (complete 2026-10-24; accepted by the owner, recorded 2026-11-06)

- **Objective:** `aether check prog.go` classifies any single-file program as
  `invalid`, `unsupported` (for S1), or acceptable.
- **Scope:**
  - `go.mod`: module `github.com/stevenstank/aether`, `go 1.26` (D-015)
  - frontend wrapper, with `go/parser` and `go/types` configured per D-001/D-002
  - diagnostic type and rendering
  - CLI exit codes (finalize the proposal in `ARCHITECTURE.md`)
  - subset gate for S1, including the pre-type-check import rejection
  - Aether's program-level check (`package main` must declare `func main`)
  - the classification precedence of D-003
- **Exclusions:** IR, code generation.
- **Deliverables:** `cmd/aether` with `check`; `internal/diag`,
  `internal/frontend`, `internal/gate`.
- **Acceptance criteria:**
  - Every S1 construct is accepted.
  - Every construct in S1's "explicitly unsupported" list produces an
    `unsupported` diagnostic with the correct position and exit code 3. This
    includes the valid-Go forms `go/types` accepts (`SEMANTICS.md` §Subset S1,
    unsupported cases).
  - Invalid programs produce exit code 1, including S1-N05, which `go/types`
    alone does not detect.
  - Output is deterministic.
- **Required tests:**
  - golden diagnostic tests: one file per unsupported feature, plus invalid
    cases S1-N01 to S1-N05 (`SEMANTICS.md`)
  - a test that verified cases S1-01 to S1-10 are accepted
  - precedence tests: a program with both an import and a type error is
    `unsupported`; a program with both an unsupported type and a type error
    is `invalid`
  - dependency tests: no Aether package imports `go/importer` or `go/build`.
    `os/exec` may enter the dependency graph only through
    `internal/toolchain`. That package does not exist yet in Phase 1, so for
    now the test asserts that no Aether package depends on `os/exec`, directly
    or transitively.
  - a gate test sweep over `/usr/local/go/test/*.go` files marked `// run`.
    The sweep checks only that every program is classified without an
    `internal` error. Most will be `unsupported`.
  - a fuzz test: arbitrary input never causes an `internal` error or a panic
- **Depends on:** Phase 0.
- **Main risk:** misclassification at the gate/`go/types` boundary (for example,
  imports).
- **Completion evidence:** the test suite passes; the sweep reports zero
  `internal` errors; golden files are reviewed.
- **Evidence recorded 2026-10-24** (go1.26.1, linux/amd64, WSL2):
  - `go vet ./...` is clean, and `gofmt -l` reports nothing for non-testdata
    sources.
  - `go test ./... -count=1` passes: 30 top-level tests and 393 subtests, with
    none failing or skipped. `go test -short ./...` and `-count=3` also pass.
  - **Corpus:** 96 files in `cmd/aether/testdata/check/`, each with a golden
    file:
    - S1-01 to S1-10 and two further accepted-form files
    - S1-N01 to S1-N05 and eight further invalid cases
    - five precedence cases
    - one or more files per unsupported feature category

    All goldens were reviewed by the implementing agent at the time. The
    owner's acceptance of the phase was recorded on 2026-11-06.
  - **gc cross-check:** every corpus file except the cgo case was built with
    gc, and gc's verdict matched each file's declared validity.
  - **GOROOT sweep:** of the 141 `// run` programs, 0 were accepted, 0
    invalid, and 141 unsupported, with 0 `internal`. The sweep first found 3
    programs with `internal` results, which were fixed (E12).
  - **Fuzzing (`FuzzCheck`):** fuzzing first found one input with an
    `internal` result, which was fixed and kept as a regression seed (E12).
    After the fix, runs of 120 s, 180 s, and 420 s (about 3.3, 17.7, and 33.4
    million executions) passed. One other 180 s run failed without reporting
    a failing input. This is fuzz incident FI-1 (`TESTING.md`): unexplained, and
    assessed as not blocking (closed 2026-11-03, not reproduced).
  - **Dependency rules:** checked on the `go list -deps` graph, with a control
    test, and confirmed by temporarily adding a forbidden import (the test
    failed as intended).
- **Closure audit (2026-10-24):**
  - `go test ./... -count=1` passes: 33 top-level tests and 403 subtests, with
    none failing or skipped.
  - The corpus is now 99 files: 12 run, 17 invalid, 70 unsupported.
  - **Added:**
    - D-019 and D-020, recording the two implemented classifications, with an
      `init` variant of each in the corpus
    - `TestFeatureTableMatchesGate`, which compares the gate's feature
      registry with the `SEMANTICS.md` table; negative controls confirmed it
      detects both a missing and an extra name
    - correct syntax-error positions in files with `//line` directives, which
      previously could name a nonexistent file (D-018)
  - FI-1 was investigated: 24 short runs (19.3 M executions) targeting the
    end-of-run shutdown phase passed, without reproducing the failure.
- **Known limitations of the Phase 1 guarantees:**
  - **The S1 membership guarantee rests on the gate's default-deny structure
    and its tests.** There are per-construct tests, the corpus, the gc
    cross-check, the GOROOT sweep, and fuzzing. But no independent oracle
    re-derives S1 membership. Phase 2's interpreter differential tests add
    one for accepted programs.
  - **Classification can be wrong where `go/types` and gc disagree.** Valid Go
    that `go/types` wrongly rejects is reported as `invalid`, as happened with
    `func main() ()` before D-019. That error is in the safe direction:
    nothing is compiled.
  - **FI-1 remains unexplained** (above; closed 2026-11-03 as not
    reproduced).
  - **The stage ordering lives in `cmd/aether/check.go`.** Phase 2's
    in-process checks may need it moved into a package.

## Phase 2: IR and reference interpreter for S1 (complete 2026-10-24; accepted by the owner, recorded 2026-11-06)

- **Objective:** S1 programs lower to verified IR, and the interpreter's output
  matches gc's.
- **Scope:**
  - `internal/ir` (types, builder, verifier, printer)
  - `internal/lower` for S1
  - `internal/interp`
  - `aether run-ir` (or a test-only equivalent) that interprets a program
- **Exclusions:** native code, SSA, optimization.
- **Deliverables:**
  - the IR text format, documented in `ARCHITECTURE.md` or a new
    `docs/IR.md`
  - S1 rows in the `SEMANTICS.md` support matrix at state *Supported (interp)*
- **Acceptance criteria:**
  - For every S1 test program, the interpreter's stdout, stderr, and exit
    status equal those of the gc-built binary.
  - IR golden output is byte-stable across runs.
  - The verifier rejects deliberately malformed IR in unit tests.
- **Required tests:**
  - IR golden tests
  - verifier negative tests
  - differential tests (interpreter vs. gc), covering at least verified cases
    S1-01 to S1-10 (`SEMANTICS.md`). These include the wraparound, constant,
    tuple-assignment, shadowing, redeclaration, and formatting edge cases.
  - a reviewed IR golden file for the Milestone 1 program (used by check P1)
  - a fuzz test of lowering + verifier on gate-accepted programs
- **Depends on:** Phase 1.
- **Risks:** IR design flaws discovered late; mitigated by keeping the
  instruction set minimal.
- **Completion evidence:** the differential suite passes; the support matrix is
  updated.
- **Evidence recorded 2026-10-24** (go1.26.1, linux/amd64, WSL2):
  - **Delivered:** `internal/ir`, `internal/lower`, and `internal/interp`.
    The IR contract and text format are in `ARCHITECTURE.md` §4, and the
    instruction set is D-021. The test-only equivalent of `run-ir` is
    `interpret` in `cmd/aether/interp_test.go`. No CLI command was added.
  - `go vet ./...` is clean, and `gofmt -l` reports nothing for non-testdata
    sources. `go test ./... -count=1` passes: 48 top-level tests and 550
    subtests, with none failing or skipped.
  - **Differential suite (`TestInterpAgainstGc`, renamed
    `TestDifferentialAgainstGc` in Phase 3):** for the 12 corpus programs
    expected to run (including S1-01 to S1-10) and 200 generated S1 programs,
    the interpreter's stdout, stderr, and exit status equal those of the
    gc-built binary. 51 generated programs with an overflowing constant
    expression were skipped as `invalid`, as designed. Three injected bugs
    (one in the interpreter, two in lowering) were each detected.
  - **IR goldens:** a reviewed `.ir` file for each of the 12 programs,
    including the Milestone 1 program (`s1_03_milestone1.ir`, for check P1).
    `TestLowerCorpus` also checks that lowering is deterministic, and that
    invalid and unsupported programs are not lowered.
  - **Verifier:** 29 negative tests, each breaking one invariant.
  - **Fuzzing:** `FuzzCheck` (which now lowers, verifies, and interprets every
    accepted input) and `FuzzGenerated` each ran 60 s and passed, with about
    3.45 million and 1.03 million executions.
  - **`aether check`:** it now also lowers and verifies every accepted
    program. Its output on every corpus file is unchanged.
- **Known limitations:**
  - The generator produces small programs (one function, a few nested
    blocks), and its coverage was judged by inspection, not measured.
  - The stage ordering stays in `cmd/aether/check.go` (`compile`). Phase 2's
    in-process tests are in the same package, so moving it was not needed.
  - FI-1 (`TESTING.md`) remains unexplained (closed 2026-11-03 as not
    reproduced).

## Phase 3: First native executable (Milestone 1) (complete; accepted by the owner)

- **Objective:** `aether build` turns an S1 program into a static Linux x86-64
  executable whose program logic comes from Aether's backend. See
  [Milestone 1 acceptance test](#milestone-1-acceptance-test).
- **Scope:**
  - `internal/amd64`, with a naive slot-per-value backend
  - AT&T GNU assembly emission
  - the Phase 3 runtime in `internal/amd64/rt/*.s` (`_start`, print helpers)
  - the runtime-helper calling interface (`ARCHITECTURE.md` §Runtime
    integration boundary)
  - `internal/toolchain` (`as`, `ld`), with the availability, identity, error,
    environment, output-handling, and reproducibility requirements of D-008
    and `ARCHITECTURE.md` §8
  - `-x` to print commands, `-work` to keep the work directory (D-007, D-008,
    D-009)
- **Exclusions:** register allocation, optimization, other functions, any
  run-time panic.
- **Deliverables:** `aether build -o out prog.go`; S1 rows at *Supported
  (native)*.
- **Acceptance criteria:** the Milestone 1 acceptance test passes. Three-way
  agreement (gc / interpreter / native) holds on the whole S1 suite.
- **Required tests:**
  - end-to-end tests
  - provenance tests P1–P3 (Milestone 1)
  - unsupported, invalid, and pre-existing-output tests through `build` (P5)
  - determinism under the conditions of P6
  - tool-check tests: a missing or non-GNU `as`/`ld` gives a `tool`
    diagnostic, exit 5, and no output file
- **Depends on:** Phase 2.
- **Risks:**
  - stack alignment or syscall convention errors
  - an integer-printing edge case (`MinInt64`)
  - binutils version differences
- **Completion evidence:** the suite passes on a clean checkout, and primary
  checks P1–P6 of the Milestone 1 acceptance test pass.
- **Evidence recorded 2026-10-24** (go1.26.1, GNU as and ld 2.42,
  linux/amd64, WSL2):
  - **Delivered:** `internal/amd64` (backend, runtime in `rt/*.s`),
    `internal/toolchain`, and `aether build [-x] [-work] -o OUT FILE.go`
    (D-022). `aether check` is unchanged.
  - `go vet ./...` is clean, and `gofmt -l` reports nothing for non-testdata
    sources. `go test ./... -count=1` passes on a clean clone of the
    repository: 67 top-level tests and 598 subtests, with none failing or
    skipped. `go test -short ./...` also passes.
  - **Milestone 1:** `TestMilestone1`, `TestMilestone1Rejections`, and
    `TestMilestone1Determinism` pass, covering P1–P6 and the supporting
    evidence (`TESTING.md` §Provenance tests).
  - **Three-way agreement:** for the 12 corpus programs expected to run
    (S1-01 to S1-10 and two more) and 200 generated programs, the interpreter
    and the native executable match gc's stdout, stderr, and exit status.
    The 51 generated programs Aether classified `invalid` were all rejected by
    gc for a constant overflow.
  - **Backend and runtime:** every IR operation, run natively at the integer
    boundaries (0, ±1, 2, 7, −10, the 32-bit limits, 3037000500,
    `MaxInt64`, `MinInt64`), matches the interpreter. An ABI harness checks
    that the helpers preserve `%rbx`, `%rbp`, `%r12`–`%r15`, and `%rsp`, print
    the extreme values correctly, and ignore a write error.
  - **Tool and output handling:** missing, non-GNU, wrong-target, failing,
    and silent-failing tools each give exit 5 and leave the output path
    unchanged.
  - **Negative controls**, each detected: a runtime helper clobbering
    `%r12`; a driver assembling text other than the backend's output; an
    extra `ld` option; a backend multiply truncated to 32 bits.
- **Fix-up F1, 2026-10-25** (post-Phase-3 audit): a valid program with a
  frame over the 8 MiB process stack built but crashed with SIGSEGV, while gc
  ran it. `main.main` now runs on a stack the runtime maps to fit its frame
  (D-022). `TestBuildLargeFrame` and `TestRuntimeStack` cover this under
  reduced stack limits. Two negative controls each made both tests fail.
- **Closure hardening, 2026-10-25:** tests for the stack layout and guard
  page, refused output paths (symlinks, FIFO, hard link), cleanup after tool
  failures, and failures of the work directory and output directory
  (`TESTING.md`). Each was checked with a negative control. The limits of the
  output guarantees (races, signals, no `fsync`) are documented in
  `ARCHITECTURE.md` §8.
- **Known limitations:**
  - Native code is unoptimized: every value goes through memory.
  - If the stack mapping is refused, the program exits with status 2 and a
    fatal error (`SEMANTICS.md` V-1). The 1 GiB maximum frame was run on this
    host only, where the mapping was granted.
  - Native correctness is shown on the corpus, generated programs, and
    boundary tables, which are finite. `FuzzGenerated` exercises the
    interpreter only, because running `as` and `ld` per input is too slow.
  - The `-x` log includes the two identification commands (`as --version`,
    `ld -V`) besides the build commands.
  - Reproducibility is shown for one host and one binutils version only.
  - FI-1 (`TESTING.md`) remains unexplained (closed 2026-11-03 as not
    reproduced).

## Phase 4: Functions, control flow, integer types (S2) (design gate passed 2026-10-26; implemented 2026-11-01; accepted by the owner 2026-11-03)

- **Objective:** structured programs with functions run natively.
- **Scope:**
  - `bool` and comparisons, `&&`/`||`
  - `if`, `for` (three-clause, condition-only, infinite), `break`/`continue`,
    `switch` on integers
  - all sized integer types and conversions between them
  - `/ % << >> & | ^ &^`, with:
    - division-by-zero and negative-shift panics
    - the non-panicking `MinInt / -1 == MinInt` and `MinInt % -1 == 0` path
      (`IDIV` faults here, E10)
    - correct results for shift counts at or above the width (x86 masks the
      count, E10)
  - multiple top-level functions, parameters, multiple results, recursion
  - package-level `var` and `const` with `InitOrder`
  - `println` of `bool` (4.1), and `print` of integers and `bool` (4.4)
  - the minimal panic runtime path
- **Exclusions:** closures, methods, strings, the heap.
- **Prerequisites** (design gate, 2026-10-26: D-009 Phase 4 amendment, D-011,
  and D-023 accepted):
  - **4.1** needs D-023 (its 4.1 subset). It does not depend on D-011.
  - **4.2 and later** need D-011 (ABI-S0) and the D-009 Phase 4 stack
    amendment. No calling code is written before them.
- **Increments**, in dependency order, each kept under about 800 changed
  lines (D-023 lists the IR parts of each):
  1. **4.1: control flow and `bool`.** `bool` locals and constants,
     comparisons of `int` and `bool`, `!`, `&&`, `||`, `if`/`else`, the three
     `for` forms, unlabeled `break` and `continue`, `println` of `int` and
     `bool`. Runtime: `aether.printbool`. Still unsupported: functions,
     `switch`, labels, `goto`, `for range`, sized types, `/ % << >>`,
     `print`.
     **Status (2026-10-29):** part 1 done: `bool`, the comparisons, `not`,
     `jump`, and `branch` in the IR, the verifier (invariants 1–5, with
     definite assignment as a greatest fixed point), the printer, the
     interpreter (with the step budget, `interp.RunSteps`), the backend,
     and `aether.printbool`, all tested on hand-built IR. Negative controls
     run by hand and reverted: swapped branch targets, `setb` for signed
     `<`, `printbool` printing `1`, and definite assignment accepting a
     store on any path each fail a test. Part 2 done: the gate and
     lowering (`SEMANTICS.md` §Control flow and bool), corpus programs run
     against gc, the interpreter's step budget and a 2-minute timeout for
     every gc-built and Aether-built program in the differential and build
     tests, and 4.2's last two tests: recursion 50,000 calls deep and
     short-circuit side effects through calls (`s2_c02_bool`,
     `s2_c03_recursion`). Part 3 done: the generator (`TESTING.md`) and
     the last two controls: `||` lowered as `&&` fails the gc comparison,
     and a `continue` that skips the post statement is stopped by the step
     budget.
  2. **4.2: functions.** `int` parameters, one `int` result, recursion,
     ABI-S0 with the prologue bound check, and the runtime stack of at least
     256 MiB (`aether.stacklimit`, `aether.stackoverflow`). The interpreter
     gains an exit status and a call-depth limit that reports a stack
     overflow with exit 2 (D-023). The interpreter's frame stack is a hard
     prerequisite for any IR call, and 4.2 is not accepted until the depth
     limit's value is chosen, recorded in D-023, and tested. Short-circuit
     side effects first become observable here and are tested here.
     **Status (2026-10-29):** started before 4.1, because calls do not
     depend on control flow. Done: the IR, verifier, and printer parts; the
     interpreter's frame stack, exit status, and depth limit (value proposed
     in D-023, pending owner approval); ABI-S0 in the backend; the 256 MiB
     stack, `aether.stacklimit`, and `aether.stackoverflow`; the gate and
     lowering of functions (`SEMANTICS.md` §Functions); the gc overflow
     comparison. Without 4.1 every recursion is unbounded, so tests of
     bounded recursion wait for 4.1.
  3. **4.3: multiple results** (`tuple`, `extract`).
     **Status (2026-10-29):** done in one part: the IR, verifier, printer,
     interpreter, backend (tuple cells filled right after the call), gate,
     and lowering, with `s2_t01_multiple_results` run against gc. Negative
     control run by hand and reverted: an `extract` that reads the
     outgoing area instead of the tuple's cells fails `TestNativeTuples`,
     because a second call overwrites the area first.
  4. **4.4: sized integer types**, conversions, `& | ^ &^`, unary `^`, and
     `print` (no separators, no newline) of every integer type and `bool`.
     Observed in gc: `int` (E1), `bool`, `uint8`, `int8` (E13), and the
     other types in 4.4 (`s2_i02_conversions_print`, D-023).
     **Status (2026-10-29):** part 1 done: the eight integer types in
     canonical form, `and or xor andnot com conv print` in the IR, verifier
     (canonical constants), printer, interpreter, and backend (a
     canonicalizing move after each narrow operation, unsigned condition
     codes), and `aether.printuint`. Tested on hand-built IR against Go's
     own typed arithmetic: every operation on every type's edge values,
     and every conversion. Negative controls run by hand and reverted:
     no canonicalization, signed condition codes for unsigned types,
     `printint` for unsigned values, and a signed comparison in the
     interpreter each fail a test. Part 2 done: the gate and lowering
     (`SEMANTICS.md` §Integer types), and per-type tables of every
     operator and conversion, and `print` of every type, run against gc
     (`s2_i01_integer_tables`, `s2_i02_conversions_print`). Part 3 done:
     the generator (`TESTING.md`), with conversions lowered as no-ops and
     `&^` lowered as `&` as negative controls.
  5. **4.5: `/ % << >>`** with the panic path.
     **Status (2026-10-30):** part 1 done: `div`, `rem`, `shl`, `shr`, and
     `panic K` in the IR, verifier, printer, interpreter, and backend (a
     divisor of -1 handled without `idivq`, shift counts compared with the
     width), and `aether.panicdivide` and `aether.panicshift`. Tested on
     hand-built IR against Go's own arithmetic for every type, and the
     panics against the messages gc prints (observed 2026-10-30:
     `panic: runtime error: integer divide by zero` and `... negative shift
     amount`, exit 2). Negative controls run by hand and reverted:
     `idivq` for every divisor (SIGFPE), no width check on shifts, zero
     instead of the sign fill, and an interpreter dividing unsigned values
     as signed each fail a test. Part 2 done: the gate and lowering with the
     explicit checks (a divisor compared with 0, a signed count with 0,
     each branching to `panic`), the corrected panic comparison rule
     (acceptance criteria above), and division tables for every type and
     five panicking programs run against gc. Part 3 done: the generator
     (`TESTING.md`), with three negative controls.
  6. **4.6: package-level `var` and `const`** with `InitOrder`; `_start`
     calls `main.init` before `main.main` (D-009, D-023).
     **Status (2026-10-30):** part 1 done: `Globals`, `gload`, `gstore`,
     and `Init` in the IR, verifier (invariant 8; `Init` is named `init`,
     has no parameters or results, and is never called), printer,
     interpreter (`Init` runs first, sharing the step budget), and backend
     (globals in `.bss`, `main.init`, a stack covering both entry frames),
     and `_start` calls `main.init`. Tested on hand-built IR, natively and
     in the interpreter, including a panic in `Init`. Part 2 done: the gate
     and lowering (`Init` built in `InitOrder`, at the package clause), and
     four programs run against gc (`s2_g01` to `s2_g04`: every kind of
     global, initialization order through calls, a panic during
     initialization, and globals in recursion). gc reads a global after a
     call in the same expression where Aether reads it before; both are
     allowed (`SEMANTICS.md` V-4). Part 3 done: the generator
     (`TESTING.md`), with two negative controls.
  7. **4.7: `switch` on integers**, the S2 suite, Phase 4 acceptance.
     **Status (2026-10-31):** part 1 done: the gate and lowering (a chain of
     `eq` and `branch` tests, no new IR; `break` leaves the innermost `for`
     or `switch`), and two programs run against gc (`s2_s01_switch`,
     `s2_s02_switch_panic`: case evaluation order, a single tag evaluation,
     `default` anywhere, `break` and `continue`, nested switches, and a panic
     in a case value). Negative controls run by hand and reverted: `break`
     leaving the enclosing `for`, the tag evaluated again for each case
     value, and `default` taken in source order each fail
     `TestDifferentialAgainstGc` natively and in the interpreter. Part 2
     done: the generator (`TESTING.md`), with three negative controls.
     Part 3 done: the S2 suite (`TESTING.md` §The S2 suite), with two
     programs that combine the features (`s2_a01_algorithms`, and in part
     4 `s2_a02_state_machines`), passed on 2026-11-01.
- **Acceptance status (2026-11-01; rerun 2026-11-03):** every criterion
  below has passing evidence in the S2 suite: differential agreement on 34
  corpus and 200
  generated programs, the panic rule (V-3) on the panicking ones, and the
  overflow rule (V-2) in `TestStackOverflowAgainstGc`. `SEMANTICS.md`
  lists V-2, V-3, V-4, and the D-009 stack limitations.
- **Owner review (2026-11-03, first pass):** Phase 4 was **not accepted
  yet**.
  - Decided: `MaxDepth` = 100,000 is approved, with D-023's memory figures
    corrected; this settles 4.2's depth-limit condition. V-4 is retained:
    lowering keeps strict left-to-right order (D-024).
  - Required before acceptance:
    1. The required negative controls, so far run by hand and reverted,
       become reproducible automated tests.
    2. Fuzz incident FI-1 (`TESTING.md`) is investigated, and its
       resolution or a defensible disposition is documented.
    3. D-023's unstated `Init` rules (a program may have no `Init`; `Init`
       is never called) are resolved.
  - Resolved (2026-11-03):
    1. `TestNegativeControls` runs the 29 controls on copies of the
       module, each detected, with an unmodified baseline (`TESTING.md`
       §The S2 suite, which lists the detecting tests). Accepted by the
       owner, including two controls detected by tests other than those
       first recorded.
    2. FI-1 closed by the owner as investigated, unexplained, and not
       reproduced (`TESTING.md`); not fixed. It is reopened if it recurs.
    3. The `Init` rules approved and recorded in D-023, with tests.
- **Accepted by the owner (2026-11-03).** Evidence: the S2 suite run of
  2026-11-03 (`TESTING.md`): `go test -count=1 ./...` exit 0 with 880
  passing tests and subtests, none failing or skipped; 34 corpus and 200
  generated programs agreeing with gc natively and in the interpreter; the
  29 automated negative controls detected; `gofmt` and `go vet` clean.
- **Acceptance criteria:**
  - Differential agreement on the S2 suite.
  - Panicking programs (divergence V-3; corrected in 4.5, since gc writes
    `1panic: …` after `print(1)`):
    For a program that panics with a run-time error, let Q be the exact
    bytes of the gc-built binary's stderr up to and including the first
    newline after the first occurrence of the text `panic: `; the line from
    that occurrence must be `panic: runtime error: ` and a message. The text is
    found anywhere, not at a line start, because a program that last used
    `print` leaves no newline before it. The stderr of the Aether-built
    executable and of the interpreter must each be exactly Q, with nothing
    after it, and the gc-built binary, the Aether-built executable, and the
    interpreter must each write nothing to stdout and exit with status 2.
    gc's traceback after Q is not compared.
  - Stack overflow (planned divergence V-2):
    The rule applies to test programs whose recursion never ends, so that the
    gc-built binary, the Aether-built executable, and the interpreter all
    overflow. The program prints nothing during its recursion. Let D be the
    text `runtime: goroutine stack exceeds`, which begins gc's stack-overflow
    diagnostic. Let P be the exact byte prefix of the gc-built binary's stderr
    before the first occurrence of D. P holds everything the program printed
    before the recursion and is compared exactly; it need not end in a newline,
    because `print` writes none. The gc-built binary's stderr must contain D.
    Its bytes from that occurrence on must begin with the stack-limit line: D,
    one space, one or more ASCII digits, the text `-byte limit`, and a newline.
    After the stack-limit line, the first newline-terminated line that begins
    with `fatal error: ` must exist and must be exactly
    `fatal error: stack overflow`. Beyond P and these checks, gc's stderr is
    not compared: the `runtime: sp=` line, the traceback, and any other lines
    are ignored. The stderr of the Aether-built executable and the stderr of the
    interpreter must each be exactly P followed by `fatal error: stack overflow`
    and one newline, with nothing after it. The gc-built binary, the
    Aether-built executable, and the interpreter must each write nothing to
    stdout and exit with status 2. If any of these checks fails, the test fails.
    A program that overflows in Aether but not under gc shows the V-2 depth
    difference and is not compared with gc by this rule.
- **Required tests.** Run so far (2026-10-29), for 4.2: the overflow
  comparison with gc (`TestStackOverflowAgainstGc`, four programs, serial,
  2-minute timeout, skipped only under `-short`; about 17 s here); on
  hand-built IR, the boundary test, the reserve test for the helpers at `L`,
  unbounded recursion end to end, the interpreter depth limit with its
  low-Go-stack subprocess, argument offsets for 0 to 4 parameters, the
  `NewFrame` bound, and the updated `TestRuntimeStackGuard`; the mapping
  test (`TestStackMapping`), the overflow handler entered at `L` − 8 with
  stderr open and closed (`TestOverflowHandlerReserve`), a frame larger than
  S (`TestFrameLargerThanStack`, its size enlarged in the assembly), and
  `ulimit -v` at 128 MiB and 1 GiB (`TestRuntimeStack`). Negative controls
  run by hand and reverted: without the `jb` or without storing `L`, the
  overflow, boundary, and large-frame tests die with a signal; with flags
  `0x24022`, the mapping test fails on `nr`; with a changed overflow
  message, the gc comparison fails natively and in the interpreter. Of
  4.2, only the tests that need bounded recursion (4.1) were then not yet
  run: depth within the limit and short-circuit side effects. Those, and
  the tests below for the other increments, have since been run, as each
  increment's status records; the S2 suite runs them all (2026-11-01).
  - **All increments:**
    - every gc-built and Aether-built program in the differential and build
      tests runs **with a timeout** (done in 4.1: `runExe`, 2 minutes; the
      interpreter runs with a step budget), so a bug that loops fails the
      suite instead of hanging it;
    - the Milestone 1 test's exact `nm` symbol set is updated whenever the
      runtime gains a symbol: `aether.printbool` in 4.1 (the whole runtime is
      linked into every program); `aether.stacklimit` and
      `aether.stackoverflow` in 4.2;
    - `FuzzCheck` and `FuzzGenerated` after gate, lowering, IR, or
      interpreter changes, with the complete output saved (FI-1);
    - Milestone 1 P1–P6 and the reproducibility checks, which are rerun
      because the runtime and the generated assembly change.
  - **4.1:**
    - corpus `.go`, `.golden`, and `.ir` files for each new construct, and
      `unsupported` cases for labeled `break`, `goto`, `switch`, `for range`,
      and functions;
    - a verifier negative test for each new invariant, including a slot
      stored on only one path before a load, and a slot stored only inside a
      loop body and loaded after the loop;
    - a verifier positive test of a loop whose header reads a slot stored
      before the loop (the fixed-point rule);
    - interpreter tests on hand-built IR, and the step budget;
    - the generator extended to bounded loops, `if` trees, and comparisons
      including negative operands; gc, interpreter, and native agree on
      corpus and 200 or more generated programs;
    - negative controls, each applied, run, and reverted: swapped branch
      targets; unsigned `setb` for signed `<`; a definite-assignment check
      that accepts a store on any path; `||` lowered as `&&`; `printbool`
      printing `1`; and a `continue` that skips the post statement, which
      must fail by timeout rather than hang.
  - **4.2:**
    - **mapping:** a harness `main.main` writes its `%rsp` and `L`, then
      blocks reading stdin; the test reads `/proc/<pid>/smaps` and checks that
      the guard page is `---p`, the stack is `rw-p` with no `nr` in
      `VmFlags`, and its size is `total`, by containment, because the kernel
      can merge adjacent mappings. Under overcommit mode 2 the `nr` check
      proves nothing (the kernel ignores `MAP_NORESERVE` there), so the test
      logs the mode. Negative control: flags `0x24022` must fail it;
    - **boundary:** a function entered at E = T (D-011) runs; at E = T − 16
      it exits 2 with exactly `fatal error: stack overflow` and no signal;
    - **reserve:** with `%rsp` = `L`, `aether.printint(MinInt64)`,
      `aether.printsp`, and `aether.printnl` print correctly; the overflow
      handler entered at `L` − 8 exits 2, also with stderr closed;
    - **end to end:** unbounded small-frame recursion, and one non-`main`
      frame larger than S, each with exact stderr and exit 2;
    - **depth within the limit:** recursion using no more than S/4 bytes of
      stack matches gc exactly;
    - **interpreter depth limit:** unbounded recursion in the interpreter
      writes `fatal error: stack overflow` after any earlier output and
      returns exit status 2; a recursion within the limit returns exit
      status 0, both at the limit value recorded in D-023. Run it again in
      a subprocess with `debug.SetMaxStack` set far below what Go recursion
      to the limit would need: it must still reach the limit cleanly. This
      subprocess test is supporting evidence for the frame-stack design
      (D-023) and does not by itself prove that Go stack exhaustion is
      impossible;
    - **overflow comparison** (required): a few programs that print before
      an unbounded recursion are compared with gc by the V-2 rule, natively
      and in the interpreter.
      - **Cost:** each gc binary took about 1 GB of memory and 4 s to
        overflow (E14), and each Aether executable can touch up to S bytes
        of stack, at least 256 MiB.
      - **Serial:** these binaries run one at a time, and the test does not
        call `t.Parallel`. That makes only this test serial: under
        `go test ./...`, tests of other packages can run at the same time
        and add to the memory pressure.
      - **Timeout:** each run has a 2-minute timeout, as
        `TestBuildLargeFrame` uses; that is far above the measured 4 s, so
        a run that hits it is treated as a bug.
      - **Never weakened to a skip:** like the other gc-building tests, it
        is skipped only under `-short`. In the full suite, a timeout, a
        signal, or an out-of-memory kill of any of the three runs fails the
        test, and no automatic skip based on free memory or other host
        resources is added.
      - **Memory:** about 1.5 GB of free memory is an estimate, not a
        guarantee: one gc binary at about 1 GB, from a single observed run
        (E14), plus one Aether stack. It does not include the other
        packages' tests, and a host with less free memory may fail the
        test;
    - **argument offsets** for several parameter and result counts, not only
      P = 1;
    - **negative controls:** `_start` never stores `L`, or the `jb` is
      removed; the boundary and end-to-end tests must then fail with
      SIGSEGV;
    - `NewFrame` keeps Size, outgoing area included, at 2³⁰ or less;
    - `TestRuntimeStackGuard` (whose usable size assumes today's formula) and
      the `ulimit -v` test of V-1 are updated to the 256 MiB policy.
  - **4.3–4.7:** per-type wraparound and conversion tables generated against
    gc; `print` output of every integer type and `bool` against gc, including
    mixed `print` and `println` calls; `MinInt / −1` and `MinInt % −1` for
    every signed type; shift counts at and above the width; division-by-zero and negative-shift panics with
    output printed before them; `InitOrder` against gc; `switch` cases.
  - **Not tested:** out-of-memory termination while the stack is in use. It
    cannot be tested safely without cgroups or root, and is a documented
    limitation (D-009).
- **Depends on:** Phase 3.
- **Risks:** calling-convention bugs; `IDIV` edge cases; flags handling.
- **Completion evidence:** the suite passes; `SEMANTICS.md` lists the panic
  and stack-overflow divergences and the D-009 stack limitations.

## Phase 5: SSA, register allocation, first optimizations

- **Objective:** better generated code with **no behavior change**.
- **Scope:**
  - SSA construction (D-006, Accepted 2026-11-05; contract D-025). The
    D-006 slot-promotion experiment, authorized 2026-11-03 (Phase 4
    accepted the same day), is **complete and closed**. It ran on the
    existing load/store IR (dominators, φ placement, renaming, verifier
    invariants) with no register allocation. It settled the algorithm
    (dominance frontiers, after lowering) and kept a single IR package.
    - Part 1 (2026-11-04): `ir.Dominators` computes the dominator tree,
      predecessors, and dominance frontiers of a function's CFG
      (Cooper–Harvey–Kennedy), in `internal/ir/dom.go`. It is an analysis
      only and changes no IR contract. Tested on hand-built CFGs, on every
      CFG of up to four blocks against the definitions, and on the lowered
      IR of the corpus and 200 generated programs. Accepted by the owner
      2026-11-04.
    - Part 2 (2026-11-04): the `phi` instruction (one value per incoming
      edge), `Func.SSA`, the printed form, and the SSA-level verifier of
      D-025 (Accepted 2026-11-05), with positive, negative, and mutation
      tests. No promotion yet; lowering, the interpreter, and the backend
      unchanged.
    - Part 3 (2026-11-05): `ir.Promote`, pruned SSA construction
      (liveness, iterated dominance frontiers, renaming over the dominator
      tree), and φ execution in the interpreter. On the S2 suite the
      interpreter's results are identical before and after promotion, and
      the promoted IR verifies. `FuzzGenerated` checks the same. Lowering
      and the backend unchanged.
    - Part 4 (2026-11-05): the amd64 backend consumes SSA functions,
      lowering φ to a parallel copy on each incoming edge's path. On the
      S2 suite the slot-based and promoted executables and the
      interpreter agree. The static figures, the findings, and the
      remaining limitations are in D-006.
    - Closed 2026-11-05: D-006 accepted.
      - SSA is still used only in tests. No command promotes, and built
        executables are unchanged.
      - Run-time performance and run-time stack usage were not measured.
      - The remaining Phase 5 items below were not started at closure.
  - register allocation
    - Baseline measured 2026-11-05 under WSL2 at `a3b64c7`
      (`benchmarks/2026-11-05-regalloc/REPORT.md`). It also measured the
      run time and run-time stack that the D-006 experiment left open.
    - Experiment RA-0 (D-026) approved and completed 2026-11-06. All of its
      criteria and thresholds are met
      (`benchmarks/2026-11-06-ra0/REPORT.md`).
    - Shipped 2026-11-06 (D-027): `aether build` promotes to SSA and allocates
      registers, with size limits above which a function keeps the earlier
      paths. Built executables changed. `-O0` selects the slot-based path
      (D-028).
  - instruction selection for comparisons, branches, and constants, shipped
    2026-11-06 and accepted by the owner the same day as the default (D-029,
    `benchmarks/2026-11-06-isel/REPORT.md`). `-O0` is unchanged and stays the
    unoptimized fallback; the ABI and the runtime did not change.
    - Measured against the same build without selection, under WSL2: dynamic
      instructions -21% to -73% on all nine workloads; CPU time -11% to -36% on
      six, unchanged on b01 and b05, and +20% on b08_ackermann.
    - **Open: the b08_ackermann regression.** Its cause is not established.
    - Block alignment was tried and is out of scope; its trade-offs are in the
      report.
    - Register forms of arithmetic and conversions, the default since
      2026-11-07 (`internal/amd64/arith.go`, each sequence checked by
      `checkArith`). Chosen before constant folding by measurement: after
      promotion and selection the workloads have no dead values, no copies,
      and 17 instructions with all-constant operands: 15 `conv`s that
      selection already makes immediates, and 2 outside any loop. Register-
      to-register moves were 27–43% of the dynamic instructions of seven
      workloads (`2026-11-07-abir1/final/abi_summary.tsv`), many of them the
      copies in and out of `%rax`. ABI, runtime, and `-O0` unchanged.
  - register-based internal convention (D-011 follow-up)
    - Investigated 2026-11-06 with no compiler change
      (`benchmarks/2026-11-06-abi/REPORT.md`). It proposed experiment ABI-R1.
    - Experiment ABI-R1 approved 2026-11-06 (D-030); all criteria met, and the
      default of `aether build` since 2026-11-07 (D-031). `-O0` keeps ABI-S0.
  - constant folding, copy propagation, dead code elimination
    - Constant folding (`opt.Fold`), in `aether build` after promotion since
      2026-11-08. Checked against the interpreter on every foldable operation,
      type, and boundary operand pair, and on the S2 suite and `FuzzGenerated`
      after promotion, with the verifier after the pass.
      - Measured: the workloads' machine code is unchanged except b05_hash's,
        whose two removed instructions run once; it was not timed. Static
        machine instructions on the S2 suite and workloads fell 51.0%, mostly
        in the generated programs; on the 34 corpus programs, 4.8%. No
        function grew.
    - Copy propagation: nothing to do after promotion, which leaves no copies
      in the IR (measured after folding and DCE on the S2 suite and the
      workloads). The copies are the backend's register moves, which
      `aether build` reduces since 2026-11-08 by coalescing in register
      allocation (`EmitOptions.Coalesce`), checked by `checkAllocation` as
      before (`benchmarks/2026-11-08-copy/README.md`).
      - Measured against `dce`: executed instructions 0.90–1.00× on the
        workloads, all of them register moves; static register moves on the
        S2 suite and workloads −2.3%, no function larger. CPU time unchanged
        beyond code placement (median over eight offsets 0.967–1.013×).
    - Dead code elimination (`opt.DCE`), after folding since 2026-11-08,
      with the verifier after each pass on the S2 suite and `FuzzGenerated`.
      - Measured: after promotion and folding, the workloads and the corpus
        programs have no dead instruction, so their code is unchanged; it
        was not timed. On the generated programs it removes 331 IR
        instructions; static machine instructions on the S2 suite and
        workloads fell 1.1% from folding's. No function grew.
  - benchmark harness (`BENCHMARKS.md`)
    - Checked in 2026-11-06: the nine workloads of the baseline with their
      gc outputs, dynamic counts by instrumentation, register pressure,
      timing, and tests of the harness in the normal suite. The benchmarks
      themselves run only on request (`AETHER_BENCH_OUT`).
    - Phase 5 report 2026-11-08
      (`benchmarks/2026-11-08-phase5/README.md`): every step against the
      Phase 4 baseline (`slot`), whose CPU time the current build cuts to
      16–53% on the nine workloads, and compile latency by stage, which
      meets D-008's first revisit trigger: `as`/`ld` take 91–98% of the
      build on every workload. Revisiting D-008 is the owner's decision.
    - Compiler memory and scalability 2026-11-08
      (`benchmarks/2026-11-08-memory/README.md`). Peak RSS of `aether build`
      is 4.6–8.4 MiB on the workloads and largest corpus programs. Compile
      cost is linear in functions and statements, apart from the cliffs
      where the backend limits apply. Deep block nesting is superlinear:
      promotion's live-slot fixpoint grows about as n³ (299 ms at depth
      512, until `maxPromoteBlockSlots` stops it), and the IR verifier's
      definite-assignment check and go/types about as n².
  - optimization flags (`-O0`/`-O1` or similar)
    - `-O0` added 2026-11-06 (D-028), with a cross-check against the default
      build on the S2 suite. No other level exists yet.
- **Exclusions:** inlining, escape analysis, loop optimizations, unless
  measurements justify them.
- **Acceptance criteria:**
  - All earlier suites pass at every optimization level.
  - No pass reorders calls, panic checks, or global loads and stores (D-024).
  - The verifier runs after every pass in tests.
  - `-O0` vs `-O1` cross-check agreement.
  - Benchmark report showing measured effect versus the Phase 4 baseline,
    whatever the result.
- **Required tests:**
  - per-pass unit tests on IR golden files
  - optimization cross-checks
  - IR-transform fuzzing
  - register-allocator stress tests
- **Depends on:** Phase 4.
- **Risks:** subtle allocator bugs; passes that assume no overflow.
- **Completion evidence:** cross-check and benchmark reports committed. D-010
  revisited with data. Compile-latency data checked against D-008's revisit
  triggers.

## Phase 6: Composite value types without the heap (S3)

- **Scope:**
  - arrays, structs (value semantics, copying, comparison)
  - `float64`/`float32` (SSE)
  - string constants (static data, `len`, indexing with bounds-check panics)
  - printing of strings and floats
- **Exclusions:** `&`, pointers, slices, string concatenation.
- **Acceptance criteria:** differential agreement, including the gc float
  print format.
- **Required tests:** layout tests (`unsafe.Sizeof`/`Offsetof` agree with
  `types.Sizes`), copy-semantics tests, NaN/±0/Inf tests.
- **Depends on:** Phase 5.
- **Risks:** ABI handling of aggregates; float formatting fidelity.

## Phase 7: Heap, pointers, slices (S4)

- **Scope:**
  - `&`, pointers, `new`
  - heap allocation of address-taken variables
  - slices, `make`, `append`, `copy`
  - string concatenation and conversion, and (owner decision, 2026-11-16)
    string comparison and rune conversions
  - nil checks
  - the interim allocator per D-010 (resolved before this phase)
- **Exclusions:** garbage collection, maps, interfaces.
- **Acceptance criteria:**
  - Differential agreement.
  - Memory growth is documented if the allocator does not collect.
- **Required tests:** aliasing tests, `append` growth-semantics tests (only on
  behavior the spec defines), bounds and nil panic tests.
- **Depends on:** Phase 6, D-010.
- **Risks:** escape semantics; relying on gc's unspecified `append` capacity.
- **Increments** (split by the owner): 7.1 pointers and the heap, 7.2 slices,
  7.3 string concatenation and conversions, widened on 2026-11-16 to string
  comparison and rune conversions (D-037).
- **Status of 7.1 (every item below done; owner review pending):**
  - `alloc`, `padd`, pointer `eq`/`ne`, `panic nil`, the interpreter's heap,
    and the bump allocator in the runtime (D-035; commit ee1a049).
  - Gate and lowering (`SEMANTICS.md` §Pointers): pointer types, `&`, `new`,
    `*p`, auto-dereference, nil checks, address-taken variables on the heap,
    and the corpus programs `s3_p01` to `s3_p08`, checked against gc by
    `TestDifferentialAgainstGc`.
  - Pointers in the program generator (`gen_ptr_test.go`, `TESTING.md`), so
    `FuzzGenerated` and the 200 generated programs exercise them; checked
    against gc on 892 programs with pointers on 2026-11-15.
  - Memory growth measured 2026-11-15
    (`docs/benchmarks/2026-11-15-heap/README.md`): peak RSS grows by every
    byte allocated, garbage included, while gc's levels off; documented as
    divergence V-5 (`SEMANTICS.md`).
- **Status of 7.2 (done; owner review pending):**
  - `move`, the slice bounds and `makeslice` panics in the IR, interpreter,
    backend, and runtime (D-036).
  - Gate and lowering (`SEMANTICS.md` §Slices), with the corpus programs
    `s3_l01` to `s3_l08`, checked against gc by `TestDifferentialAgainstGc`.
  - Slice programs from their own generator (`gen_slice_test.go`,
    `TESTING.md`): 100 in `TestDifferentialAgainstGc` and one per
    `FuzzGenerated` seed; Aether's growth rule tested apart
    (`TestAppendGrowthRule`); benchmarks in
    `docs/benchmarks/2026-11-15-slices/README.md`.
- **Status of 7.3 (in progress):**
  - Strings made at run time (D-037, `SEMANTICS.md` §Strings at run time):
    program strings as read-only objects in the interpreter; `+`, `+=`,
    `s[i:j]`, `string(b)`, `[]byte(s)`, `append(b, s...)`, and `copy(b, s)`,
    with the corpus programs `s3_c01` to `s3_c06` and string operations in
    the program generator (`gen_str_test.go`), checked against gc by
    `TestDifferentialAgainstGc`.
  - 7.3b: `==` and `!=` of strings by their bytes, `switch` on strings, and
    `==` of arrays and structs holding strings, through the generated IR
    function `.streq` (D-037); corpus programs `s3_c07` to `s3_c10`,
    `TestStringEquality` against Go's own `==`, and comparisons and switches
    in `gen_str_test.go`.
  - 7.3c: the ordering of strings, `< <= > >=`, through the generated IR
    function `.strcmp`; rune literals; `string(x)` of integers,
    `[]rune(s)`, and `string(rs)`, through generated UTF-8 functions
    (D-037); corpus programs `s3_c11` to `s3_c14`, `TestStringOrder` and
    `TestRuneConversions` against Go's own operations, and rune statements
    from their own random stream in `gen_str_test.go`.
  - Every item of 7.3 is done; owner review pending.

## Phase 8: Methods, interfaces, closures, maps, defer/panic/recover, generics (S5)

- **Scope:** each item gets its own design note before implementation:
  - methods and method values
  - interfaces and type assertions/switches
  - closures
  - maps (including the randomized-iteration-order policy)
  - `defer`, `panic(v)`, `recover`
  - generics (monomorphization vs. dictionaries: undecided)
- **Acceptance criteria:** differential agreement; panic-value printing
  matched or documented as a divergence.
- **Depends on:** Phase 7.
- **Risks:** this is the largest scope jump. Split it into sub-phases if any
  item proves large.
- **Increments:** 8.1 methods (D-038, owner approval 2026-11-16); 8.2 func
  values, with method values and method expressions (D-039, 2026-11-17);
  8.3 closures (D-040, 2026-11-18); 8.4 interfaces, type assertions, and
  type switches (D-041, 2026-11-18); 8.5 maps (D-042, 2026-11-18), with
  `for range` over maps as 8.5b; 8.6 defer, panic, and recover (D-043,
  2026-11-19), as 8.6a defer and panic and 8.6b recover; 8.7 named results
  (D-044, 2026-11-20); 8.8 generics, by monomorphization (D-045,
  2026-11-20), which completes the scope listed above.
- **Status of 8.1 (done; owner review pending):**
  - Method declarations on defined array and struct types, value and
    pointer receivers, calls with the implicit `&` and `*`, and promotion
    through embedded fields and pointers, as ordinary IR functions `T.M`
    with no IR, runtime, or calling-convention change (`SEMANTICS.md`
    §Methods). Method values and method expressions stay unsupported.
  - Corpus programs `s5_m01` to `s5_m04`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestMethodPrograms`; Aether's receiver order (V-4) pinned by
    `TestMethodReceiverOrder`.
  - Method programs from their own generator (`gen_method_test.go`,
    `TESTING.md`): 100 in `TestDifferentialAgainstGc` and `TestFrameBound`,
    30 in `TestMethodPrograms`, and one per `FuzzGenerated` seed.
- **Status of 8.2 (done; owner review pending):**
  - Func types, functions as values, calls of func values with their nil
    check, comparison with `nil`, method values, and method expressions
    (`SEMANTICS.md` §Func values), through the IR operations `FuncAddr`
    and `CallInd` and generated wrappers, with no calling-convention
    change (D-039). Function literals stay unsupported.
  - Corpus programs `s5_f01` to `s5_f04`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestFuncValuePrograms`; divergence V-7 pinned by
    `TestNilMethodExpression`; `TestIndirectCalls` and
    `TestVerifyIndirect` for the IR.
  - Func value programs from their own generator
    (`gen_funcvalue_test.go`, `TESTING.md`): 100 in
    `TestDifferentialAgainstGc` and `TestFrameBound`, 30 in
    `TestFuncValuePrograms`, and one per `FuzzGenerated` seed.
- **Status of 8.3 (done; owner review pending):**
  - Function literals, capturing the variables around them by reference
    on the heap, as generated functions `.litN` whose closures hold the
    captured variables' Ptrs, with no IR, runtime, or calling-convention
    change (`SEMANTICS.md` §Closures, D-040). Capturing a variable declared
    in a for statement's init stays unsupported.
  - Corpus programs `s5_c01` and `s5_c02`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestClosurePrograms`.
  - Closure programs from their own generator (`gen_closure_test.go`,
    `TESTING.md`): 100 in `TestDifferentialAgainstGc` and `TestFrameBound`,
    30 in `TestClosurePrograms`, and one per `FuzzGenerated` seed.
- **Status of 8.4 (done; owner review pending):**
  - Interface types, conversions, method calls through itabs, method values
    and expressions, comparisons, type assertions, and type switches
    (`SEMANTICS.md` §Interfaces), with the run-time error `PanicMsg` for
    gc's messages (D-041). Interfaces embedded in structs and switch
    statements on interfaces stay unsupported.
  - Corpus programs `s5_i01` to `s5_i06`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestInterfacePrograms`; `TestGcName` checks type names against gc's.
  - Interface programs from their own generator (`gen_iface_test.go`,
    `TESTING.md`): 100 in `TestDifferentialAgainstGc` and `TestFrameBound`,
    30 in `TestInterfacePrograms`, and one per `FuzzGenerated` seed.
- **Status of 8.5 (done; owner review pending):**
  - Maps (`SEMANTICS.md` §Maps): a Ptr to a heap
    header over an insertion-ordered entry array and a linearly probed
    index, handled by generated IR functions, with gc's panic messages
    through `PanicMsg` and a hash function word in type descriptors
    (D-042); no IR, runtime, or calling-convention change.
  - Corpus programs `s5_k01` to `s5_k08`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestMapPrograms`.
  - Map programs from their own generator (`gen_map_test.go`,
    `TESTING.md`): 100 in `TestDifferentialAgainstGc` and `TestFrameBound`,
    30 in `TestMapPrograms`, and one per `FuzzGenerated` seed.
  - 8.5b: `for range` over maps, in insertion order (V-8), through the
    generated step function `.mapnextN`, which follows D-042's rules
    when the map grows or is cleared during the range; `_` is accepted
    for a range variable. Corpus program `s5_k09`, ranges in the
    generated map programs, and `TestMapRangeOrder` for Aether's order.
- **Status of 8.6 (done; owner review pending):**
  - 8.6a: `defer` of calls of functions, methods, func values, literals,
    interface methods, `print`, and `println`, and `panic(v)`
    (`SEMANTICS.md` §Defer and panic, D-043). A program with `defer`
    unwinds through checks of `.unwinding` after calls that may raise,
    added by a pass once lowering ends; run-time errors raise there too.
    The panics are written as gc's `printpanics` does, then the new
    run-time error `PanicExit` ends the program with status 2. V-9
    records the values written by address.
  - Corpus programs `s5_d01` to `s5_d07`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestDeferPrograms`; `TestPanicMsg` checks `PanicExit`. No program
    generator yet.
  - 8.6b: `recover`, through `.rframe`, set while a deferred call runs
    for a panic and copied at entry by every function of the source;
    run-time errors recovered as `error` values of six types Aether
    declares with gc's names and messages; the `[recovered]` and
    `[recovered, repanicked]` marks. Corpus programs `s5_d08` to
    `s5_d11`, also in `TestDeferPrograms`.
- **Status of 8.7 (done; owner review pending):**
  - Named results of functions, methods, and literals, as local variables
    zero at entry, with bare `return`; in a function with `defer`, a
    return assigns them and the exit returns their values after the
    deferred calls, also when the function recovers (`SEMANTICS.md`
    §Named results, D-044). No IR, runtime, or calling-convention change.
  - Corpus programs `s5_n01`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestNamedResultPrograms`, and `s5_d12` and `s5_d13`, also in
    `TestDeferPrograms`.
  - Named-result programs from their own generator (`gen_named_test.go`,
    `TESTING.md`): 100 in `TestDifferentialAgainstGc` and `TestFrameBound`,
    30 in `TestNamedResultPrograms`, and one per `FuzzGenerated` seed.
- **Status of 8.8 (done; owner review pending):**
  - Generic functions and types, methods of generic types, explicit and
    inferred instantiation, constraints with type sets, and instances as
    func values (`SEMANTICS.md` §Generics), by a new stage, `internal/mono`,
    that copies the generic code per instance at the source level and
    type-checks the copies again before the gate (D-045). Instantiated
    types have gc's names. No IR, runtime, or calling-convention change;
    the backend quotes symbols with characters such as `[`.
  - Corpus programs `s5_g01` to `s5_g04`, checked against gc by
    `TestDifferentialAgainstGc` and, with `-O0` and ABI-R1, by
    `TestGenericPrograms`; five unsupported corpus programs for the
    rejections; `TestInstantiate`, `TestMaxInstances`, and `TestTypeName`
    (names measured from gc) in `internal/mono`.
  - Generic programs from their own generator (`gen_generic_test.go`,
    `TESTING.md`): 100 in `TestDifferentialAgainstGc` and `TestFrameBound`,
    30 in `TestGenericPrograms`, and one per `FuzzGenerated` seed.
  - Fixed on the way, found by `TestFrameBound` on `s5_g02`: the gate's
    frame bound counted a type assertion indexed or selected
    (`e.([2]int)[1]`) as used in place, while lowering copies its value
    into a temporary; a non-generic case is now in `TestFrameBound`.

## Phase 9: Garbage collection (done 2026-11-20; owner review pending)

- **Scope:** the collector chosen in D-010, with root scanning (stack maps or
  conservative scanning) and write barriers if required.
- **Acceptance criteria:** long-running allocation workloads stay within a
  documented memory bound; all earlier suites pass.
- **Required tests:** GC stress tests, a finalizer-free subset first,
  randomized allocation fuzzing.
- **Depends on:** Phases 5 and 7.
- **Risks:** missing roots, which are silent memory corruption.
- **Status (done; owner review pending):**
  - D-046 chose D-010's option 2: a conservative, non-moving mark-sweep
    collector in `internal/amd64/rt/heap.s`, with size-class pages, a page
    table for interior pointers, and free pages released to the kernel.
    Roots: the stack and `.bss`, complete because no value stays in a
    register across `aether.alloc`. No IR, lowering, or backend change; the
    interpreter is unchanged. No write barriers: the collector stops the
    world and does not move objects.
  - `TestGCStress` runs every corpus program expected to run, 60 generated
    allocation programs (`gen_alloc_test.go`, `TESTING.md`), and 10
    programs of each other generator, built with and without `-O0`, under
    `AETHER_GCSTRESS=1`, against gc, and checks that `.bss` is the only
    writable section. Negative controls, run by hand and reverted: not
    scanning the stack, not scanning `.bss`, or marking only through
    pointers to an object's start each make it fail.
  - `TestGCMemoryBound`: two workloads that allocate several GiB in all
    stay below 64 MiB of peak resident memory, with gc's output. Measured
    through a fresh helper process, whose own peak is included: at most
    7 MiB on 2026-11-20. Without collection they would need gigabytes.
- **Increment 9.2 (done; owner review pending):** allocations of
  pointer-free types are not scanned (D-047): the noscan flag on `Alloc`,
  set by lowering from the Go type, and `aether.allocnoscan`. A program
  keeping a 1 GiB `[]byte` live while allocating 2 GB of small objects
  ran in 0.05 s instead of 0.40 s (one run each, 2026-11-20, this host).
  `TestHasPointers`, `TestAllocNoScan`; `TestGCStress` with negative
  controls (every type noscan, strings noscan), each detected.
- **Increment 9.3 (done; owner review pending):** allocation fuzzing,
  `FuzzGC`: the allocation program of each fuzzed seed, built by `aether
  build` and run under `AETHER_GCSTRESS=1`, must give the interpreter's
  output (the interpreter never frees, so it is the oracle, with no gc
  build per input); a program longer than the interpreter's step budget is
  skipped. A 60 s run made 1,112 executions on 2026-11-20. Negative
  control: strings noscan was found within 2 s.

## Phase 10: Concurrency (done 2026-11-20; owner review pending)

- **Scope:**
  - goroutines on one OS thread, scheduled cooperatively (D-048)
  - each goroutine gets a fixed 64 MiB stack slot in one reserved region
  - the scheduler and channels as generated IR
  - channels, `select`
  - the optimizer constraint from `SEMANTICS.md`
  - `sync` and `sync/atomic` need imports, so they move to Phase 11. OS
    threads and preemption need a new decision (preemption at loop back
    edges: D-059; at function entries: D-060).
- **Acceptance criteria:**
  - Differential agreement with gc on concurrent programs whose output does
    not depend on the schedule.
  - Exact agreement between the interpreter and native code on every
    concurrent program.
  - gc's first deadlock line, with the remaining divergence documented.
- **Depends on:** Phase 9, D-011, D-043, D-046.
- **Risks:**
  - A missing root on a suspended stack corrupts memory silently.
  - A program that relies on preemption hangs.
  - The schedule is deterministic (D-048), so no seed is needed to
    reproduce a run.
- **Increments:**
  - **10.1** Runtime stacks and switching. *Done 2026-11-20, owner
    review pending:* `rt/goroutine.s`, the three IR ops in the verifier,
    printer, interpreter (one frame stack per goroutine, the same
    131,072-goroutine limit), and the backend; `.Lscangs` in `heap.s`.
    Tests: `TestGoroutineOps`, `TestGoroutineGC` (every backend variant,
    with and without `AETHER_GCSTRESS`), `TestGoroutineGCControl` (without
    `.Lscangs`, every variant prints wrong sums), `TestGoroutinePrograms`
    (132,072 goroutines run in turn, so stacks are reused; a goroutine
    started in `init`; overflow in a goroutine; the slot limit), and
    `TestGoroutineDefects`. Nothing in lowering or the gate uses them yet.
    - The `GoNew`, `GoSwitch`, and `GoExit` IR ops, with the verifier,
      printer, interpreter, both backends, and `rt/goroutine.s`.
    - The collector's roots across stacks.
    - Tests on hand-built IR, natively and in the interpreter, including
      `AETHER_GCSTRESS=1` with suspended stacks. Negative control: not
      scanning suspended stacks must fail.
  - **10.2** Channels and `go`.
    - `go` statements, channel types, and `make`, send, receive, comma-ok,
      `close`, `len`, `cap`, and `for range` on channels.
    - The generated scheduler, per-goroutine panic state, and deadlock
      detection.
    - Differential tests against gc, plus a deadlock comparison rule.
    - *Done 2026-11-20, owner review pending:* `lower/chan.go`,
      `gate/chans.go`, `callRecord` shared with `defer`, the run-time error
      `PanicFatal`. Tests: `s6_g01` to `s6_g07` (interpreter and native
      against gc, and under `AETHER_GCSTRESS`), `TestScheduleOrder` (equal
      to gc's output with `GOMAXPROCS=1`), `TestGoNilFuncArgs`, and
      `TestPanicPrefix` with the fatal-error rule. Negative controls, run
      by hand and reverted: without the panic state's save and restore in
      `.park`, `s6_g05` fails; with woken goroutines queued at the tail,
      `TestScheduleOrder` fails.
  - **10.3** `select`, with `default` and nil channels.
    *Done 2026-11-20, owner review pending:* the gate's `selectStmt`,
    lowering's `selectStmt` and generated `.selectgo`, select waiters
    claimed once through a shared record and removed from their other
    queues when one completes. Tests: `s6_g08_select` and
    `s6_g09_select_deadlock` (against gc), `TestSelectChoice`, and the
    `select` workload of `TestGCMemoryBound`. Negative controls, run by
    hand and reverted: without removing the other waiters, the workload
    peaked at 328 MiB; with completed selects' waiters not skipped,
    `s6_g08` printed a wrong sum and crashed.
  - **10.4** Generated programs and stress tests.
    - A generator of programs whose output does not depend on the schedule,
      in `FuzzGenerated` and `FuzzGC`.
    - Stress tests: 100,000 blocked goroutines; a million goroutines run in
      sequence in bounded memory; stack overflow in a goroutine.
    - *Done 2026-11-20, owner review pending:* `gen_chan_test.go` in
      `TestDifferentialAgainstGc`, `TestChanPrograms`, `TestGCStress`,
      `FuzzGenerated`, and `FuzzGC`; the `goroutines` and `blocked`
      workloads of `TestGCMemoryBound`; the `goroutine` program of
      `TestStackOverflowAgainstGc` (`TESTING.md`). The gate's frame bound
      now counts the frame objects of sends, receives, ranges over
      channels, and select (`TestFrameBound` found it undercounting).
- **Phase validation (2026-11-20):**
  - `gofmt`, `go vet ./...`, and `go test -timeout 30m ./...` passed, the
    last after fixes to four tests that 10.1 to 10.3 had left stale: the
    runtime file list and defined symbols, a negative control's expected
    output, and the frame bound above.
  - `FuzzCheck` (60 s) passed.
  - `FuzzGC` (60 s) passed, with 969 executions.
  - `FuzzGenerated` passed, but neither its 60 s run nor a 300 s run got
    past gathering baseline coverage of its 2,673 cached inputs (993 in
    300 s), so it ran no new inputs: open.

## Phase 11: Packages, standard library, conformance (done 2026-11-21; owner review pending)

- **Scope:**
  - multi-file and multi-package compilation
  - an importer design consistent with D-002
  - compiling standard-library packages from source, starting with ones that
    have no assembly or `linkname` dependencies
  - reflection as required
  - `sync` and `sync/atomic`, moved here from Phase 10 because they need
    imports (D-048)
  - running `/usr/local/go/test` `// run` programs (the README states these
    are "applicable to gccgo and other Go tool chains")
- **Acceptance criteria:** a published, reproducible pass rate on the GOROOT
  test corpus, with every failure classified (`unsupported` vs. bug).
- **Depends on:** all earlier phases.
- **Risks:**
  - the standard library depends on gc runtime internals
  - full compatibility may require ABI or runtime decisions that revisit D-009
- **Design (D-049, 2026-11-20):** a loader in `internal/frontend` as
  D-002's importer; GOROOT source with embedded overlays and intrinsics;
  the gate and lowering limited to what `main` can reach in imported
  packages; `TestGorootRun` and its golden file as the published pass
  rate. Baseline before any Phase 11 code: 207 of 1,010 `// run` files
  pass, 801 are `unsupported`, 2 are `internal`.
- **Increments** (D-049):
  - **11.1** The conformance harness, its golden baseline, directives, and
    the `internal` bugs it found. *Done 2026-11-20, owner review pending:*
    `TestGorootRun` and `testdata/goroot/run.golden` (265 of 1,005 pass,
    0 bugs); `//go:build` and `// +build` before the package clause and
    `//go:noinline`, `//go:norace`, `//go:nocheckptr`, and
    `//go:registerparams` before a function accepted; a `switch` on a
    slice and the address of a slice or map literal fixed (`s7_r01`,
    `s7_r02`, gate tests).
  - **11.2** Defined types of every supported underlying type, and the
    blank identifier. *Done 2026-11-20, owner review pending:* the gate
    and lowering treat a defined type by its underlying type; interface,
    method value, and method expression wrappers pass a receiver of any
    number of words; blank targets are evaluated and discarded.
    `TestGorootRun`: 395 of 1,005 pass, 0 bugs. Tests: `s7_t01`, `s7_t02`,
    `s7_b01` to `s7_b03`, gate tests.
  - **11.3** `for range` over integers, arrays, slices, and strings;
    labels and `goto`; `init` functions; local types. *Done 2026-11-20,
    owner review pending:* `lower/rangeloop.go`; labels as statement
    targets and goto blocks; `init.N` functions called at the end of
    Init. Local types of every kind came with 11.2. `TestGorootRun`: 439
    of 1,005 pass, 0 bugs. Tests: `s7_g01` to `s7_g04`, gate and
    lowering tests.
  - **11.4** Several files of `package main`; packages of the main module.
    *Done 2026-11-20, owner review pending:* `frontend.Load`, the
    importer; qualified identifiers resolved to their objects after type
    checking; the gate's package tests extended to every package of the
    program; one IR program with symbols qualified by import path, and
    Init calling `.initN` for initializers in other files. `TestGorootRun`:
    439 of 1,005 pass, 0 bugs (it has no multi-package `run` tests).
    Tests: `TestPackagePrograms` against gc, `TestPackageRejects`, loader
    tests.
  - **11.5** The standard library from GOROOT source: overlays,
    intrinsics, reachability. *Done 2026-11-20, owner review pending:*
    the GOROOT check; standard-library packages loaded from
    `$GOROOT/src` with embedded overlays (`internal/frontend/_overlay`)
    and gc's portable variants of assembly-backed files; float-bits
    intrinsics; reachability pruning of every imported package; `iota`,
    implicit constants, integer `min`/`max`, `fallthrough`, variadic
    functions, and interface switch tags, which these packages use.
    `unicode/utf8`, `unicode`, `math/bits`, `math` (not `Exp`/`Log`),
    and `strconv` match gc. Tests: `TestStdPrograms`, `TestStdRejects`,
    `TestGOROOTVersion`, `s7_l01`, `s7_l02`. `TestGorootRun`: 467 of
    1,005 pass, 0 bugs.
  - **11.6** `runtime`, `os`, `sync`, and `sync/atomic` overlays.
    *Done 2026-11-20, owner review pending:* the four packages as
    Aether's own overlay files; the IR's `sys` operation and its runtime
    helpers; intrinsics for `runtime.GC`, `Gosched`, `NumGoroutine`,
    `os.Exit`, the arguments, writes, and `sync`'s fatal error; names gc's
    packages have and Aether's lack classified `unsupported`; `_start`
    reopening closed standard file descriptors as gc does. Tests:
    `TestStdPrograms` (now also in the interpreter, and with fatal
    errors), `TestStdRejects`, `TestStdoutErrors`, `TestSys`,
    `TestSysNative`, `TestSysOps`, `TestInitOrder`. `TestGorootRun`: 516 of
    1,005 pass, 0 bugs.
  - **11.7** `unsafe` and generics across packages, in two parts.
    *First part done 2026-11-20, owner review pending:* instances of
    another package's generic code, made in that package (wants), with
    type arguments it can name; each package checked twice (original and
    prepared); `clear` of a slice; `cmp`, `slices`, `sort`, `maps`, and
    `errors` (not `As`) from GOROOT, `iter` and `internal/reflectlite` as
    Aether's. Tests: `TestPackagePrograms` (`cmd/generic`),
    `TestPackageRejects`, `TestStdPrograms` (`generics`, `errors`),
    `TestStdRejects`, gate tests. `TestGorootRun`: 518 of 1,005 pass,
    0 bugs. *Second part done 2026-11-20, owner review pending:*
    `unsafe` (`Sizeof`, `Alignof`, `Offsetof`, `Pointer` and its
    conversions, `Add`, `String`, `StringData`, `Slice`, `SliceData`);
    `strings` and `bytes` from GOROOT with gc's `internal/stringslite`,
    an `internal/bytealg` of gc's portable files and Aether's, and an
    `internal/abi` of `NoEscape`; `sync.Pool`. Tests: `TestStdPrograms`
    (`strings`, `unsafe`, `unsafepanic`), `TestStdRejects`.
    It found and fixed two differences from gc, the address of an empty
    slice expression and assertion messages between types of the same
    name. `TestGorootRun`: 548 of 1,005 pass, 0 bugs.
  - **11.8** A `reflect` subset and `fmt` from source, in two parts.
    *First part done 2026-11-20, owner review pending:* complex numbers as
    values without arithmetic; `reflect` as Aether's package over full
    type descriptors; blank struct fields left zero, as gc's. Tests:
    `s7_c01_complex`, `unsupported_complex_arithmetic`, `TestStdPrograms`
    (`reflect`), gate tests. *Second part done 2026-11-21, owner review
    pending:* `fmt` from GOROOT; `os.Stdin` and `File.Read` over a new
    `sys` kind, `read`; `internal/fmtsort` sorting indices;
    `reflect.MakeSlice`. Tests: `TestStdPrograms` (`fmt`), `TestStdin`, `TestSysRead`,
    `TestSysReadNative`, `TestSysOps`.
- **Final validation (2026-11-21):** `TestGorootRun` gives 715 of 1,005
  `run` tests passing (71.1%), 290 `unsupported`, 0 bugs, identical on a
  rerun: the acceptance criterion. It found six bugs in existing scope,
  fixed with regression tests (D-049: map `/=` and `%=` order, nil
  value-method wrappers, `reflect` `PkgPath`, untyped shift counts, `=`
  into interface variables from range and select, local generic types). The
  full suite, `go vet`, `FuzzCheck` and `FuzzGC` (60 s), and
  `FuzzGenerated` (35 minutes with 8 workers, after fuzz incident FI-2)
  passed.

---

## Reliability campaign (closed 2026-11-24, owner review pending)

Validation of the compiler and runtime that exist, after Phase 11: no new
language features. It looks for bugs in supported programs and fixes their
causes with regression tests.

- **Scope:**
  - fuzzing for longer, with a fixed worker count (`tools/fuzz.sh`, FI-2);
  - more differential testing against gc, of edge cases and feature
    interactions;
  - collector stress (`AETHER_GCSTRESS`) and concurrency stress;
  - larger programs that combine the supported features
    (`TestReliability`);
  - triage of the `unsupported` GOROOT tests, for bugs in existing scope,
    misclassified tests, and cheap wins;
  - reproducible bug reports, regression tests, root-cause fixes, and
    retesting.
- **Increments:**
  - **R.1** The harness and first programs. *Done 2026-11-21, owner
    review pending:* `TestReliability` runs each program of
    `testdata/reliability` in the interpreter and natively, with and
    without `-O0` and `AETHER_GCSTRESS`, against gc (`-reliability.runs`
    repeats native runs); 13 programs. `TestGorootTriage`
    (`-goroot.triage=FILE`) reports each `unsupported` GOROOT test with
    its first diagnostic, grouped by cause. `tools/fuzz.sh`. It found
    that a type argument the copy of generic code cannot write was
    rejected at each use of the type parameter in the generic code,
    instead of once at the instance (`TestInstantiate`,
    `unsupported_generic_local_type_arg`; `typeparam/nested.go` now
    stops at its first such instance). `TestGorootRun`: 715 of 1,005
    pass, 0 bugs.
  - **R.2** Triage of generic and builtin rejections. *Done 2026-11-21,
    owner review pending:* an embedded field of an instance type, `E[int]`,
    was named `E[int]` in the copy, so `s.E` and `S{E: ...}` were rejected
    (`typeparam/genembed2.go`, `issue48253.go`); it is now selected and
    keyed as `E`, and reflect names it `E`. `defer` of `close` and
    `delete`, and `defer` and `go` of variadic functions. Out of scope:
    tagged struct type arguments (`issue46591.go`), interfaces embedded in
    structs (`issue44688.go`), aliases (`struct.go`), `new(expr)`, `max`
    of strings, builtins of a call's results. Tests: `s5_g05`, `s5_d14`,
    `TestStdPrograms` (`reflect`), gate tests. `TestGorootRun`: 720 of
    1,005 pass, 0 bugs.
  - **R.3** Triage of instance type tests and switch comparisons. *Done
    2026-11-22, owner review pending:* a copy whose type switch case
    duplicates an earlier one, or whose type assertion or case can never
    succeed, failed the second type check, though gc accepts the generic
    code (`typeparam/typeswitch1.go` to `typeswitch4.go`, `issue50002.go`,
    `issue51700.go`, `issue52228.go`, `issue65962.go`); mono now accepts
    those errors, and lowering tests an impossible assertion as false
    without an itab. A `switch` on an array or struct, and case values of
    interface type with a tag that is not, were rejected (`switch.go`,
    `issue8947.go`, `issue9006.go`, `issue51522b.go`); both are lowered
    now. Other instance errors, such as a constant index out of range,
    stay `unsupported`. Tests: `s5_g06`, `s7_w01`,
    `unsupported_generic_constant_index`, gate tests. `TestGorootRun`:
    732 of 1,005 pass, 0 bugs.
  - **R.4** Variadic calls. *Done 2026-11-22, owner review pending:* a
    call of a variadic function as a statement with `s...`, accepted by
    the gate, was an internal error in lowering; fixed. A variadic call
    with the results of a call (`fixedbugs/bug184.go`, `bug271.go`), and
    variadic methods, interface methods, func types, func values, and
    function literals (`issue4167.go`, `typeparam/issue50690a.go`), were
    `unsupported`, lifted as D-049's other variadic limits were in R.2.
    `ddd.go` stays `unsupported` for its interface embedded in a struct.
    Tests: `s7_l03`, gate tests.
  - **R.5** Reliability programs, second batch. *Done 2026-11-22, owner
    review pending:* five programs combining R.2 to R.4's forms with
    goroutines, panics, and allocation: `eventbus` (embedded generic
    bases, variadic subscribers, overlapping generic type switches),
    `grid` (struct and array switches and map keys, interface case
    values, an uncomparable comparison), `logger` (variadic methods,
    interfaces, func values, deferred variadic calls), `numeric`
    (generic arithmetic, promoted methods of embedded instances,
    impossible assertions, overflow and division panics), and `jobs`
    (variadic func values over channels, defer records the only
    references to their arguments under a panic); 18 programs. All
    match gc in every mode, five native runs each; no bugs found.
    `sort.Slice` is `unsupported` (`reflectlite.Swapper` has no body).
  - **R.6** `sort.Slice`, `SliceStable`, and `SliceIsSorted`. *Done
    2026-11-22, owner review pending:* an existing-scope gap (`sort` is
    supported; `reflectlite`'s bodies were missing). Aether's
    `internal/reflectlite` has `ValueOf`, `Len`, and `Swapper` in Go over
    the type descriptors, which a program with it has in full, as one
    with `reflect`. Reliability program `sorting` (19 programs): elements
    of many sizes, with pointers, sorted while the collector runs, and
    gc's panics for a non-slice. GOROOT unchanged (736/1005): no test
    was blocked only by `sort.Slice`.
    Follow-up: std program `sortonly` covers full descriptors from
    `reflectlite` alone, in a program without `reflect`.
- **Final validation (2026-11-24):** `TestGorootRun` 736 of 1,005 pass
  (73.2%), 269 `unsupported`, 0 bugs. Every remaining cause is out of
  scope or a builtin form ruled out in R.2; `unsafe.Sizeof` of a type
  parameter (`issue60601.go`, `issue65417.go`) is constant in the copy
  and stays `unsupported`. 19 reliability programs match gc in every
  mode. The full suite found one bug, in a test tool: the profile
  instrumenter did not recognize the quoted labels of instances
  (D-045), so the sample of `TestBenchInstrumentOnlyInserts` and
  `TestBenchInstrumentedRuns` failed once the campaign's corpus files
  moved it onto generic methods; fixed. The full suite, `go vet`,
  `FuzzCheck` (60 s), `FuzzGenerated` (35 minutes), and `FuzzGC`
  (10 minutes), 6 workers each, passed.

---

## Phase 12: Terminal UI (done 2026-11-28; owner review pending)

- **Scope:** `aether tui [DIR]` (D-061): choosing a program in a
  workspace, browsing its source, configuring and running `check` and
  `build`, their progress and output as they run, and their diagnostics,
  linked to the source. No compilation of its own, no new dependency.
- **Done:** `internal/tui` and `cmd/aether/tui.go`. Tests: `internal/tui`
  (key decoding, drawing, the painter, colors, highlighting, discovery,
  and the model's flows at many terminal sizes, with a fake runner);
  `TestTUICheckMatchesCLI` (the same diagnostics and exit status as
  `aether check`), `TestTUIBuild` (the steps in order, `-x`'s log, an
  executable identical to `aether build`'s), `TestTUIUsageErrors`,
  `TestTUICommand`, `TestTUIIsSeparate`.
- **Mouse** (2026-11-28): clicks on rows, tabs, key hints, and dialog
  rows do what the keyboard does there; the wheel scrolls the list under
  the pointer; `m` turns reports off. Tests: `mouse_test.go` (SGR and X10
  reports, hit zones, scrolling, dialogs, the modes `loop` writes).
- **Not done:** running the built program (only `internal/toolchain`
  starts processes), editing files, cancelling a run, dragging.
- **Final validation (2026-11-28):** the full suite (38 minutes),
  `go vet`, gofmt, the dependency-boundary tests, `FuzzCheck` (60 s),
  `FuzzGenerated` (35 minutes), and `FuzzGC` (10 minutes), 6 workers
  each, passed. The frozen evaluations: v1 212 of 212, v2 250 of 250.
  In tmux, with the real binary: check and build give `aether check`'s
  diagnostics and exit statuses and `aether build`'s executable, byte for
  byte; keys, dialogs, clicks, the wheel, `m`, and sizes from 10×3 to
  200×60 work. On `q`, ctrl+c (also during a build), SIGTERM, SIGHUP,
  SIGINT, and a panic in the event loop (in a copy built to panic) the
  terminal is restored: main screen, cursor, mouse reports off, wrap,
  and the saved `stty` state. No bugs found.
- **Limitations:** a panic in another goroutine of the TUI, or a fatal
  runtime error such as stack exhaustion in the compiler, ends the
  process without restoring the terminal; the input reader and signal
  goroutines do no more than read, decode keys (`parseKeys`, fuzzed 4.3
  million inputs without a panic), and send, and a panic in a run is
  recovered as an internal diagnostic. SIGQUIT keeps Go's stack dump and
  leaves the terminal raw. A panic in the event loop exits with status 2,
  the status of a usage error.

---

## Milestone 1 acceptance test

**Implemented in Phase 3** by `cmd/aether/m1_test.go`. The program is the
corpus file `cmd/aether/testdata/check/s1_03_milestone1.go`, copied by the test
to `m1_arith.go`, so its IR golden file is the reviewed
`s1_03_milestone1.ir`.

**Program** `testdata/e2e/m1_arith.go` (illustrative content):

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

**Expected:** stdout empty; stderr equal to the following. This was verified in
Phase 0 by building this exact program with go1.26.1 and running it.

```
-6 42
6 -9223372036854775808
```

Exit status 0. This must be confirmed against the gc-built binary as part of
the test itself, not hard-coded alone.

**What the test must establish.** Each item names the check that establishes
it:

| # | Requirement | Check |
|---|---|---|
| 1 | The source is inside S1 and is accepted | P1 |
| 2 | Aether parses and type-checks it | P1 |
| 3 | Aether lowers it to its own IR | P1 |
| 4 | Aether's backend selects the instructions and emits them as assembly | P2 |
| 5 | GNU `as` assembles that output | P3 |
| 6 | GNU `ld` links the resulting objects and the runtime | P3 |
| 7 | The executable runs and produces the expected behavior | P4 |
| 8 | Invalid and unsupported programs fail clearly | P5 |
| 9 | Failed builds leave no misleading artifacts | P5 |
| 10 | The build is reproducible under documented conditions | P6 |
| 11 | The official Go compiler does not generate the executable | P3 (with P2) |

**Procedure:**

1. Build the reference with gc: `go build -o ref m1_arith.go`. Run `ref` and
   capture stdout, stderr, and exit status. gc is used here only as the
   oracle (D-014). It never touches `out`.
2. In a fresh test directory where the output path does not exist, run
   `aether check m1_arith.go` (exit 0), then
   `aether build -x -work -o out m1_arith.go` (exit 0). This keeps the work
   directory (`ARCHITECTURE.md` §8) and the command log.
3. Run `out` and capture stdout, stderr, and exit status. Apply checks P1–P6.

**Primary checks** (all required):

- **P1: Accepted, checked, and lowered by Aether.**
  - `aether check` accepts the program.
  - In-process, the frontend and gate accept it.
  - Lowering produces IR that passes the verifier and matches the reviewed IR
    golden file for this program.
  - The interpreter, run on that IR, reproduces the gc reference output.
- **P2: Aether emitted the program's instructions.**
  - In-process, the amd64 backend applied to the P1 IR produces assembly
    byte-identical to `prog.s` in the kept work directory.
  - `prog.s` defines `main.main`.
  - The runtime `.s` files in the work directory are byte-identical to
    `internal/amd64/rt/*.s` in the repository, and none defines `main.main`.
  - A dependency test confirms that `internal/amd64` imports no `go/*`
    package, so the backend works from IR alone.
- **P3: Independent reconstruction with GNU `as` and `ld`.**
  - In a separate fresh directory, the **test harness itself**, not Aether,
    reconstructs the executable:
    - It resolves `as` and `ld` to absolute paths.
    - It checks their version lines start with `GNU assembler` and `GNU ld`.
    - It runs them with the documented command lines and fixed environment
      (`ARCHITECTURE.md` §8).
    - Its inputs are the P2 in-process backend output and the repository
      runtime sources.
  - The reconstructed executable must be **byte-identical** to `out`.
  - The reconstruction uses only Aether-generated assembly, Aether's runtime
    sources, and GNU `as`/`ld`, with no Go toolchain involved. Byte identity
    therefore establishes that `out` is exactly what those inputs produce
    (requirements 5, 6, 11), without relying on Aether's own command log.
- **P4: The executable behaves correctly.**
  - `out`'s stdout, stderr, and exit status equal both the gc reference and the
    P1 interpreter result.
  - The values recorded in `SEMANTICS.md` (case S1-03) are a cross-check only.
    The live gc result is authoritative.
- **P5: Failures are clear and leave nothing misleading.** See the rejection
  checks below.
- **P6: Reproducible under documented conditions.** See the determinism check
  below.

**Supporting evidence.** Recorded and checked, but not sufficient on its own:
- The `-x` log lists exactly one `as` invocation per assembly file and one
  `ld` invocation, with the same tools, arguments, and environment the harness
  used in P3. The only other processes are the two identification commands,
  `as --version` and `ld -V`, which come first.
- The dependency test (`ARCHITECTURE.md` §8) shows that `os/exec` enters the
  dependency graph only through `internal/toolchain`, and that `go/importer` and
  `go/build` are not imported.
- **Restricted `PATH` rebuild.**
  - Set `PATH` to a fresh directory containing only symlinks to the resolved
    `as` and `ld` (both real binaries; E9).
  - Invoke Aether by absolute path, with the rest of the environment
    unchanged.
  - The build must succeed and produce an identical `out`.
  - If it fails, treat it as a driver bug to investigate. It is not, by
    itself, evidence for or against provenance.
- `readelf -h out` shows an ELF64 x86-64 executable, statically linked.
- `readelf -S out` shows none of `.go.buildinfo`, `.note.go.buildid`,
  `.gopclntab`. These sections are present in gc binaries (E1). Their absence
  is consistent with a non-gc build but does **not** prove one.
- `nm out` defines no `runtime.*` symbols. The defined symbols are only:
  - `main.main` and `_start`
  - the runtime-interface symbols (`ARCHITECTURE.md`)
  - linker-defined symbols (`__bss_start`, `_edata`, `_end`; E2)
- `objdump -d` shows the `main.main` instructions in `prog.o` and in `out`
  corresponding to `prog.s` (relocated addresses may differ).
- `go version out` is **not** used: it exits 0 even for non-Go files (E1).

**Rejection checks (P5).** Unless stated otherwise, the output path does not
exist before the build.
1. Each of these variants exits with code 3 (`unsupported`):
   - `/`
   - `import "fmt"`
   - `if`
   - a second function
   - `println("hi")`
   - `var x int = 1.0`
   - `package foo`

   These were Phase 3's. Each variant that later became supported is
   replaced in `TestMilestone1Rejections` by a construct still
   `unsupported` (in Phase 11, `import "fmt"` by an import that no module
   provides).

   Each must:
   - print an `unsupported` diagnostic naming the construct and its
     `file:line:col` position
   - create no file at the output path
   - produce no `.s`, `.o`, or executable in the work directory, because the
     gate stops before lowering
2. Invalid cases S1-N01 to S1-N05 (`SEMANTICS.md`) exit with code 1
   (`invalid`), with the same no-artifact checks.
3. A build whose `ld` step fails, simulated by a failing `ld` stand-in found
   first on `PATH`, exits with code 5 (`tool`) and creates no file at the
   output path.
4. **Pre-existing output.** The output path already holds a file with known
   content, and the build fails (any of the cases above). The file must be
   byte-for-byte unchanged afterwards: the driver neither deletes it nor
   partially overwrites it (`ARCHITECTURE.md` §8).

**Determinism check (P6).** Two builds are compared. The conditions are:

| Category | Requirement |
|---|---|
| Controlled: identical in both builds, recorded and asserted equal by the test | the Aether binary; the source bytes; command-line flags; resolved `as`/`ld` paths and version lines |
| Fixed by the driver | the tool environment (`LC_ALL=C` only); relative file names in the work directory |
| Deliberately varied by the test | the work-directory location; the test's current directory; the output path; one unrelated variable added to the invoking environment |

The program `.s` files and the executables must both be byte-identical.

**Not claimed:** reproducibility across different binutils versions, different
Aether builds, or different hosts.
