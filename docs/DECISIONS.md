# Aether Decision Register

This register records architectural decisions, why they were made, and what
would cause them to be revisited. Other documents refer to entries by ID
(`D-NNN`). If a document and this register disagree, this register wins and the
other document must be corrected.

**Statuses**

- **Proposed**: a recommendation with reasoning, but missing evidence or owner
  approval. Implementation must not depend on it without first resolving it.
- **Accepted**: adopted. Changing it requires a new entry that supersedes it.
- **Rejected**: considered and declined. Kept so it is not re-litigated without
  new evidence.
- **Superseded**: replaced by a later entry (named in the entry).

**Evidence conventions.** "Local source" means files in the installed Go
distribution at `/usr/local/go` (go1.26.1, linux/amd64), which is the
version-matched authoritative source for this environment. "Experiment" means a
throwaway check run outside the repository: E1–E11 during Phase 0, and later
experiments in the phase their note names (E12 in Phase 1, E13 and E14 at
the Phase 4 design gate). Their results are summarized in
[Phase 0 research notes](#phase-0-research-notes) at the end of this file,
which also holds the later experiments. Benchmarks were first measured on
2026-11-05, the register-allocation baseline
(`benchmarks/2026-11-05-regalloc/REPORT.md`). Only D-026 and D-027 cite them.

## Summary

| ID | Title | Status |
|----|-------|--------|
| D-001 | Reuse `go/parser`, `go/ast`, `go/token` for the initial frontend | Accepted |
| D-002 | Reuse `go/types` and `go/constant` for initial type checking | Accepted |
| D-003 | Explicit subset gate and diagnostic classification | Accepted |
| D-004 | Aether-owned typed CFG IR, non-SSA at first | Accepted |
| D-005 | Reference interpreter for the IR | Accepted |
| D-006 | SSA timing and construction method | Accepted (2026-11-05, after the resolving experiment) |
| D-007 | Executable path: GNU assembler text, `as`, `ld` | Accepted |
| D-008 | GNU `as`/`ld` as the long-term encoding and linking path; no in-house encoder, ELF writer, or linker without a concrete requirement | Accepted |
| D-009 | Aether-owned minimal runtime; no gc runtime, no libc | Accepted (early phases only; Phase 4 stack amended 2026-10-26) |
| D-010 | Memory management and garbage collection | Accepted (2026-11-14, owner decision: bump allocator for Phase 7; collector open until Phase 9) |
| D-011 | Calling convention for Aether-compiled functions | Accepted (ABI-S0, 2026-10-26); since D-031 the convention of `aether build -O0` only |
| D-012 | Initial supported Go subset (S1) | Accepted |
| D-013 | Dependency policy | Accepted |
| D-014 | Testing strategy with the official toolchain as oracle | Accepted |
| D-015 | Go toolchain version and module creation | Accepted |
| D-016 | Package layout: create packages only when code needs them | Accepted |
| D-017 | Reuse `golang.org/x/tools/go/ssa` as Aether's IR | Rejected |
| D-018 | CLI exit codes and diagnostic output | Accepted |
| D-019 | `func main() ()` is `unsupported`, not `invalid` | Accepted |
| D-020 | `func main()` without a body is `unsupported` | Accepted |
| D-021 | The S1 IR instruction set and its contract | Accepted |
| D-022 | The Phase 3 backend, runtime interface, and `aether build` | Accepted |
| D-023 | The S2 IR extension, introduced in stages | Accepted (staged, 2026-10-26; `MaxDepth` and `Init` rules 2026-11-03) |
| D-024 | Strict left-to-right evaluation order | Accepted (2026-11-03) |
| D-025 | The SSA form of the IR: φ and the SSA-level invariants | Accepted (2026-11-05) |
| D-026 | Register-allocation experiment RA-0 | Accepted (2026-11-06, owner approval; experiment complete, criteria met; shipped by D-027) |
| D-027 | `aether build` promotes to SSA and allocates registers | Accepted (2026-11-06, owner direction; its "no flag" clause superseded by D-028) |
| D-028 | `aether build -O0` selects the slot-based backend | Accepted (2026-11-06, owner direction) |
| D-029 | Instruction selection for comparisons, branches, and constants | Accepted (2026-11-06, owner direction; accepted as the default with one unresolved regression, b08_ackermann) |
| D-030 | Experiment ABI-R1, a register calling convention for internal calls | Accepted (2026-11-06, owner approval; experiment complete, all criteria met; shipped by D-031) |
| D-031 | `aether build` uses ABI-R1; `-O0` keeps ABI-S0 | Accepted (2026-11-07, owner approval) |
| D-032 | Floating point in the IR and the runtime (Phase 6 increment 6.1) | Accepted (2026-11-09, owner approval) |
| D-033 | String constants in the IR and the runtime (Phase 6 increment 6.2) | Accepted (2026-11-10, owner approval) |
| D-034 | Arrays and structs in memory objects (Phase 6 increment 6.3) | Accepted (2026-11-12, owner approval) |
| D-035 | Pointers and heap memory in the IR (Phase 7 increment 7.1) | Accepted (2026-11-14, owner approval of its outline) |
| D-036 | Slices (Phase 7 increment 7.2) | Accepted (2026-11-15, owner decision) |
| D-037 | Strings made at run time (Phase 7 increment 7.3) | Accepted (2026-11-16, owner decision) |
| D-038 | Methods (Phase 8 increment 8.1) | Accepted (2026-11-16, owner approval as proposed) |
| D-039 | Func values (Phase 8 increment 8.2) | Accepted (2026-11-17, owner's instruction to proceed without an approval cycle; owner review pending) |
| D-040 | Closures (Phase 8 increment 8.3) | Accepted (2026-11-18, owner's instruction to proceed without an approval cycle; owner review pending) |
| D-041 | Interfaces, type assertions, and type switches (Phase 8 increment 8.4) | Accepted (2026-11-18, owner's instruction to proceed without an approval cycle; owner review pending) |
| D-042 | Maps (Phase 8 increment 8.5) | Accepted (2026-11-18, owner's instruction to proceed without an approval cycle; owner review pending) |
| D-043 | Defer, panic, and recover (Phase 8 increment 8.6) | Accepted (2026-11-19, owner's instruction to proceed with the design-first rule; owner review pending) |
| D-044 | Named results (Phase 8 increment 8.7) | Accepted (2026-11-20, owner's instruction to proceed with the design-first rule; owner review pending) |
| D-048 | Goroutines, channels, and the scheduler (Phase 10) | Accepted (2026-11-20, owner's instruction to proceed with the design-first rule; owner review pending; increment 10.1 implemented) |
| D-049 | Packages, the standard library, and conformance (Phase 11) | Accepted (2026-11-20, owner's instruction to proceed with the design-first rule; owner review pending) |
| D-050 | Interface checks at run time for internal/reflectlite (Batch 1) | Accepted (2026-11-24; owner review pending) |
| D-051 | One system-call primitive and the environment for package os (Batch 2) | Accepted (2026-11-24; owner review pending) |
| D-052 | Instances of another package's generic code, hosted (Batch 3) | Accepted (2026-11-25; owner review pending) |
| D-053 | gc's amd64 Exp and Log in Go, the processor's FMA, GODEBUG, and math/rand (Batch 5) | Accepted (2026-11-25; owner review pending) |
| D-054 | gc's time over Aether's syscall, with its timers in the scheduler (Batch 4) | Accepted (2026-11-26; owner review pending) |
| D-055 | Practical evaluation v2 batch: range over functions, per-iteration loop variables, embedded interfaces, slice-to-array conversions, aliases, and reflect for the encoders | Accepted (2026-11-26; owner review pending) |

## Review log

| Date | Event | Decisions affected |
|---|---|---|
| 2026-10-24 | Phase 0 register created | D-001 – D-017 |
| 2026-10-24 | Owner Phase 0 review: S1 accepted with clarifications; module path confirmed; GNU `as`/`ld` accepted as initial and potentially long-term dependencies; Milestone 1 provenance checks restructured | D-007, D-008, D-012, D-015 |
| 2026-10-24 | Pre-Phase 1 audit (E7–E11), covering the items below. No status changed. | D-001, D-002, D-003, D-006, D-009, D-010, D-011, D-012, D-013 |
| 2026-10-25 | Phase 3 fix-up F1: the runtime maps `main`'s stack from a size the compiler declares. No status changed. | D-009, D-022 (D-011 noted) |
| 2026-10-26 | Phase 4 design gate (E13), owner approval: the D-009 Phase 4 stack amendment accepted (256 MiB default, `mmap` flags `0x20022` without `MAP_NORESERVE`, documented failure limitations); D-011 accepted as ABI-S0; D-023 accepted with staged introduction and its 4.1 subset. No Phase 4 code exists yet. | D-009, D-011, D-021, D-022, D-023 |

The pre-Phase 1 audit made these corrections and clarifications:
- Corrected the `/` and `%` rationale in D-012.
- Added the `ParseComments` parser mode to D-001 (the gate needs directive
  comments).
- Added Aether-side program checks that `go/types` does not perform (D-002).
- Added the `tool` diagnostic class and a classification precedence (D-003).
- Pinned down ambiguous S1 forms in D-012: constant-expression operands,
  redeclaration, `println` arguments, and the blank identifier.
- Recorded runtime `println` behavior (D-009).
- Stated a resolving experiment for each Proposed decision.

| Date | Event | Decisions affected |
|---|---|---|
| 2026-10-24 | Phase 1 implementation (E12): D-018 added; D-003 precedence recorded as implemented; `go.mod` created per D-015; S1 gate edge cases found by tests, the GOROOT sweep, and fuzzing recorded | D-002, D-003, D-012, D-015, D-018 |
| 2026-10-24 | Phase 1 closure audit: D-019 and D-020 record two implemented classifications; D-018 corrected and implemented for syntax-error positions under `//line`; fuzz incident FI-1 recorded in `TESTING.md` | D-018, D-019, D-020 |
| 2026-11-03 | Owner Phase 4 review: Phase 4 not accepted yet (conditions in `ROADMAP.md` Phase 4); `MaxDepth` = 100,000 approved and D-023's memory figures corrected; V-4 order retained as D-024; D-006 slot-promotion experiment authorized, conditional on Phase 4 acceptance | D-006, D-023, D-024 |
| 2026-11-03 | Owner final Phase 4 review: Phase 4 accepted; the 29 automated negative controls accepted; FI-1 closed as investigated, unexplained, and not reproduced (`TESTING.md`); D-023's `Init` rules approved; the D-006 experiment may start | D-006, D-023 |
| 2026-11-04 | Owner review of the D-006 experiment plan: part 1 (dominator analysis) accepted; SSA in `internal/ir`, marked per function; φ operands tied to explicit incoming edges; pruned SSA with no `undef`; D-025 created for the SSA contract | D-006, D-025 |
| 2026-11-05 | Owner review of part 2: the implemented SSA contract accepted as D-025, including parallel edges and SSA functions without φ; `ARCHITECTURE.md` §4 invariant 8 corrected to one operand per incoming edge | D-006, D-025 |
| 2026-11-05 | Owner closes the D-006 experiment after parts 3 and 4: D-006 accepted with the resolution recorded in its entry; the planted φ-lowering bugs are not added to the negative controls, since the permanent tests detect them | D-006 |
| 2026-11-06 | Register-allocation baseline and benchmark harness checked in (`BENCHMARKS.md`); D-026 created as Proposed. No owner decision yet. | D-026 |
| 2026-11-06 | Owner approves D-026: experiment RA-0 may start, under the plan, criteria, and thresholds recorded in the entry | D-026 |
| 2026-11-06 | Owner directs that RA-0 ship to `aether build` after its results; D-027 created | D-026, D-027 |
| 2026-11-06 | Owner directs that `aether build` gain `-O0`; D-028 created | D-027, D-028 |
| 2026-11-06 | Owner directs that the roadmap stop showing Phases 1 and 2 as pending review; their acceptance is recorded in `ROADMAP.md`. No earlier record of it exists. | — |
| 2026-11-06 | Owner accepts instruction selection as the default; the b08_ackermann regression is recorded as unresolved, and block alignment stays out of scope | D-029 |
| 2026-11-06 | Owner approves experiment ABI-R1 under the scope and criteria recorded in D-030. Shipping needs a new entry. No code exists yet. | D-011, D-030 |
| 2026-11-07 | Owner settles three D-030 criteria: frame sizes may shrink while the stack check's mechanism, frame chain, and epilogue stay unchanged; the 2% limit applies to aggregates, with per-offset results reported and significant outliers investigated; peak stack stays within the `isel` baseline, and b03 and b04 stay byte-identical only if they avoid ABI-R1's call paths. Implementation had not started. | D-030 |
| 2026-11-07 | Owner approves ABI-R1 as the default convention of `aether build` after the D-030 criteria were met; `-O0` keeps ABI-S0. D-031 created. | D-011, D-028, D-030, D-031 |
| 2026-11-09 | Phase 6 started with floating point; D-032 created as Proposed. Only its runtime formatter exists, with tests; no IR or gate change yet. | D-011, D-032 |
| 2026-11-09 | Owner accepts D-032 as proposed, with its three constraints | D-032 |
| 2026-11-09 | Phase 6.2 started with string constants; D-033 created as Proposed. Its IR, interpreter, backend, and runtime parts exist with tests; the gate does not accept strings yet. | D-033 |
| 2026-11-10 | Owner accepts D-033 | D-033 |
| 2026-11-12 | Phase 6.3 started with arrays and structs; owner accepts D-034 as proposed before any code depended on it. Its IR, verifier, and interpreter parts exist with tests; the backend and gate do not handle them yet. | D-034 |
| 2026-11-14 | Phase 7 starts. Owner resolves D-010 (a non-collecting bump allocator for Phase 7), splits Phase 7 into 7.1 pointers and heap, 7.2 slices, and 7.3 string concatenation and conversions, chooses gc's exact `append` growth for 7.2, and approves D-035's outline before any code depends on it. | D-010, D-035 |
| 2026-11-15 | Owner accepts D-036: Aether's own growth rule (V-6), `move` through `aether.memmove`, and its scope. | D-036 |
| 2026-11-16 | Owner widens 7.3 to string comparison and rune conversions, with looping operations as generated IR functions; D-037 accepted before any code depends on it. | D-037 |

---

## D-001: Reuse `go/parser`, `go/ast`, `go/token` for the initial frontend

**Status:** Accepted

**Context.** Aether needs a correct Go parser with accurate source positions.
Writing one is well understood but large. It does not advance the parts of the
project that make Aether an independent compiler: IR, optimizer, and backend.

**Decision.** Parse with `go/parser` into `go/ast`, using mode
`parser.ParseComments | parser.SkipObjectResolution`:
- `SkipObjectResolution` because `ast.Object` is deprecated.
- `ParseComments` because without it comments, including `//go:` and
  `//line` directives, are dropped from the AST (E11), and the subset gate
  could not reject them.

Use `go/token.FileSet` for positions inside the frontend.

**Alternatives considered.**
1. A hand-written lexer and parser from day one. This gives full ownership but
   costs significant time before any IR or codegen work, and adds a large
   surface for parser bugs that the official package does not have.
2. `cmd/compile/internal/syntax`. It is internal and cannot be imported.
   Copying it would conflict with the rule against copying the official compiler.

**Rationale.** Parsing Go is not the risky or educational core of this project.
`go/parser` accepts the full grammar of the installed Go version. Reusing it
means "accepted by the parser" says nothing about Aether's support, which keeps
the support boundary in one place (D-003).

**Consequences.**
- Aether does **not** own its lexer or parser. Documentation must say so.
- Syntax errors are worded by `go/parser`.
- `go/ast` is a tool-oriented tree. Aether must not leak `go/ast` types past
  lowering (D-004), so the frontend stays replaceable.

**Evidence.** `cmd/compile/README.md` (local source) states that the `go/*`
packages are "mostly unused by the compiler" and exist for tools, so reusing
them is not reusing gc's frontend. `go doc go/ast.Object` reports the deprecation.
Experiment E3 parsed and rejected a syntax error with a positioned message.

**Revisit when.** Parsing becomes a measured compile-latency bottleneck (see
`docs/BENCHMARKS.md`); a `go/parser` limitation blocks a needed feature; or the
owner decides that frontend ownership is a project goal in its own right.

---

## D-002: Reuse `go/types` and `go/constant` for initial type checking

**Status:** Accepted

**Context.** Go's type system includes untyped constants with arbitrary
precision, assignability, method sets, embedding, generics with inference, and
initialization order. Reimplementing it correctly takes years of work.

**Decision.** Type-check with `go/types.Config.Check` using
`GoVersion: "go1.26"` and `Sizes: types.SizesFor("gc", "amd64")`. Consume
`types.Info` (`Types`, `Defs`, `Uses`, `Implicits`, `Selections`, `Scopes`, and
later `Instances` and `InitOrder`). Constant values come from `go/constant`.

**Alternatives considered.**
1. An Aether type checker from the start. Full ownership, but it delays the
   backend and risks diverging from the specification in subtle ways.
2. No type checker, with lowering inferring types. Rejected: Go programs cannot
   be lowered correctly without full type information.

**Rationale.** `go/types` implements the same type-checking rules as gc's
checker (`types2` is a port of `go/types`, per `cmd/compile/README.md`).
Experiment E3 showed that it reports "declared and not used", out-of-range
constant conversion, and constant division by zero. These are compile-time
rules Aether would otherwise need to reimplement before it could reject
invalid programs.

**Consequences.**
- Compile-time semantics, including the values of *constant expressions*,
  come from `go/types`. Aether must not claim to own them.
  - Lowering reads a constant's value from `types.Info.Types[e].Value`. That
    value is already converted to the expression's type: `1.0` used as `int`
    is recorded as kind `Int`, value 1 (E8).
  - Lowering extracts the value with `constant.Int64Val` and treats a
    non-exact result as an `internal` error. It never re-evaluates the
    expression with machine arithmetic.
- `go/types` is **not** all of gc's compile-time checking. Some program-level
  rules are enforced elsewhere in gc, so Aether's frontend must check them
  itself. For example, `go/types` accepts `package main` with no `func main`,
  while `go build` rejects it with "function main is undeclared in the main
  package" (E8, E9). These checks run only when type checking succeeded
  (E12).
- `go/types` and gc's checker are not identical. `go/types` wrongly rejects
  `func main() ()`, which gc and the spec accept (E12). Where they disagree,
  the gate's pre-check intercepts the construct, so valid Go is never
  classified as `invalid`. New disagreements are bugs to record and handle
  the same way.
- `go/types` implements no run-time semantics. What remains Aether's job:
  - deciding layouts for codegen (using the same `Sizes`, so `unsafe.Sizeof`
    agrees)
  - lowering semantics
  - evaluation order of non-constant expressions
  - all run-time behavior
- **No importer** is installed (`Config.Importer` stays nil) until Phase 11.
  Imports are rejected by the subset gate's pre-check (D-003).
  - Aether must not import `go/importer` or `go/build`. Both transitively
    depend on `os/exec` (E9), and gc's importer can run the `go` command. That
    would put the Go toolchain inside the compiler and bypass the process
    choke point (`ARCHITECTURE.md` §8).
  - The Phase 11 importer design must preserve this.

**Evidence.** `go doc go/types.Config`, `go doc go/types.Info`,
`go doc go/types.SizesFor` (local source); experiments E3, E8, E9.

**Revisit when.** Type checking dominates compile latency, Aether needs
information `types.Info` does not expose, or the owner wants semantic analysis
ownership as a project goal.

---

## D-003: Explicit subset gate and diagnostic classification

**Status:** Accepted

**Context.** Aether will support only a subset of Go for a long time. Valid
programs outside the subset must be rejected explicitly, never miscompiled.
Tests must be able to tell a missing feature apart from a compiler bug.

**Decision.** A dedicated *subset gate* runs between type checking and
lowering. It has two parts:
- A pre-type-check syntactic check for constructs that would make `go/types`
  fail for the wrong reason, such as `import` declarations when no importer
  exists.
- A typed check that walks the AST with `types.Info`.

Every diagnostic Aether emits falls into exactly one class:

| Class | Meaning | Source |
|---|---|---|
| `invalid` | The program is not valid Go | `go/parser`, `go/types`, and Aether's program-level checks that `go/types` does not perform (D-002) |
| `unsupported` | Valid Go outside Aether's declared subset | subset gate |
| `internal` | Aether malfunctioned (an ICE) | any later stage |
| `tool` | A required external tool is missing, unidentified, or failed (D-008) | toolchain driver |

Command-line usage errors are not diagnostics about the program. They have
their own exit code (`ARCHITECTURE.md` §Diagnostics).

**Precedence**, so classification is deterministic:
1. Pre-check `unsupported`: file-level constructs rejected before type
   checking, listed in `ARCHITECTURE.md` §2. Imports must be among them,
   because `go/types` cannot check them without an importer.
2. `invalid`.
3. Typed `unsupported`.

A program that is both invalid and uses an unsupported type is therefore
`invalid`. A program with an import is `unsupported` even if it has other
errors.

**As implemented in Phase 1** (`cmd/aether/check.go`), each step runs only if
every earlier step reported nothing:
1. More than one source file → `unsupported` (checked on the arguments).
2. Syntax errors → `invalid`. The pre-check needs a parsed file; running it
   on a partial AST would make the result depend on parser error recovery.
3. File-level pre-check → `unsupported`.
4. Type errors, then program-level checks → `invalid`. Program-level checks
   run only if type checking succeeded, because after type errors the
   package scope can be incomplete (E12).
5. Typed walk → `unsupported`.

Lowering and later stages treat any construct the gate should have rejected as
an `internal` error, not a silent fallback.

**Alternatives considered.** Let lowering reject unknown nodes as it meets them.
This is simpler, but the support boundary ends up spread across the code and
cannot be checked against `docs/SEMANTICS.md`.

**Rationale.** It gives one authoritative implementation of the support matrix
in `docs/SEMANTICS.md`, and the classification lets tests distinguish
limitations from bugs (`docs/TESTING.md`).

**Consequences.** The gate and lowering can drift apart. Any mismatch shows up
as an `internal` error and is treated as a bug with a regression test.

**Evidence.** Phase 1 tests: the precedence cases in
`cmd/aether/testdata/check/precedence_*.go`, the GOROOT `// run` sweep (zero
`internal` results), and fuzzing of the whole check pipeline (E12).

**Revisit when.** The subset becomes broad enough that the gate is mostly a
list of exceptions. It may then shrink to a deny-list.

---

## D-004: Aether-owned typed CFG IR, non-SSA at first

**Status:** Accepted for the overall shape. The concrete instruction set grows
with each supported subset and is defined during Phase 2.

**Context.** The IR is the main contract between frontend and backend, and the
place where Aether's ownership of compilation begins.

**Decision.** Aether defines its own IR:
- **Program → functions → basic blocks → instructions.** Each block ends in
  exactly one explicit terminator (`jump`, `branch`, `return`, later `panic` and
  `unreachable`).
- **Instructions produce typed values.** IR types are Aether's own, translated
  from `go/types` during lowering (`int64`, `int32`, …, `bool`, later pointers
  and aggregates). Go's `int` lowers to a 64-bit integer on amd64.
- **Locals start as explicit stack slots** (`alloc`/`load`/`store`) rather than
  SSA values. This is the simplest correct lowering of Go's mutable variables.
- **Positions:** every instruction carries an Aether-owned position (file
  index, line, column), not `token.Pos`, so the IR does not depend on `go/token`.
- **Evaluation order is explicit:** lowering serializes side effects into
  instruction order. Later stages may not reorder observable effects.
- **Textual form and verifier:** the IR has a deterministic text printer (for
  golden tests) and a verifier that checks structural and type invariants
  (`docs/ARCHITECTURE.md` §4, Invariants).

**Alternatives considered.**
1. `golang.org/x/tools/go/ssa`. Rejected in D-017.
2. Generating code directly from the typed AST. This is the fastest route to a
   first executable, but it leaves no place for an interpreter, optimizations,
   or a second backend, so it would need rewriting.
3. SSA from the start. Deferred by D-006.

**Rationale.** A load/store CFG is simple to produce and to interpret, and easy
to check. Standard SSA construction can be layered on top of it without
changing the frontend.

**Consequences.** The first backend works on unoptimized, memory-heavy code.
That is acceptable because the first milestone measures correctness, not speed.

**Evidence.** The `go/ssa` doc (in module cache, x/tools v0.49.0) describes the
same strategy: a naive load/store form followed by a "lifting" pass. This shows
the approach is established practice. It does not prove anything about Aether.

**Revisit when.** Phase 2 shows the load/store form makes lowering of some
construct unreasonably complex.

**Phase 2 note.** The load/store form was implemented without difficulty for
S1. D-021 fixes the concrete S1 instruction set and refines three details
above: slots are declared on the function instead of by an `alloc`
instruction, positions record the file once per function, and the only S1
terminator is `ret`.

---

## D-005: Reference interpreter for the IR

**Status:** Accepted

**Context.** When a natively compiled program misbehaves, the bug could be in
the frontend, lowering, optimization, or backend.

**Decision.** Build a small IR interpreter in Phase 2. It covers exactly the
supported subset and grows with it. It is a testing oracle, not a product
feature, and it has no performance goals.

**Alternatives considered.** Skip it and rely only on differential tests against
gc. That is cheaper at first, but every failure then needs manual bisection
across stages.

**Rationale.** Three-way comparison (gc output vs. interpreter vs. native) puts
each failure on one side of the IR boundary. The interpreter also serves as an
executable definition of IR semantics, which optimization passes are checked
against (`docs/TESTING.md`).

**Consequences.** It must be maintained alongside the IR. Runtime-heavy features
(goroutines, GC) may be interpreted with simplified models, and those must be
documented as such.

**Evidence.** Design reasoning only.

**Revisit when.** Maintenance cost exceeds its diagnostic value. Measure this by
whether failures are being localized with it.

---

## D-006: SSA timing and construction method

**Status:** Accepted (2026-11-05). The owner closed the resolving
experiment (parts 1–4) and accepted the resolution below.

**Context.** SSA is needed for credible optimization and register allocation,
but it is not needed for the first executable.

**Proposal.** Introduce SSA in Phase 5, after control flow and functions work
natively (Phase 4). Build it from the load/store IR by promoting non-address-taken
local slots, in the same spirit as `go/ssa` "lifting". The SSA form is a stricter
invariant level of the same IR package, not a separate IR, unless Phase 5
experience shows the two need different data structures.

**Alternatives.** (a) SSA from Phase 2, which front-loads complexity before
anything runs. (b) Never use SSA and rely on dataflow over the non-SSA IR, which
makes register allocation and most optimizations harder.

**Missing evidence.**
- The construction algorithm (dominance-frontier based vs. direct construction
  during lowering) has not been chosen.
- It is unknown whether one IR package can hold both forms cleanly.
- It is unknown whether the backend should consume SSA directly or a separate
  machine IR.

**Resolving experiment.** On the completed Phase 4 IR:
- Implement promotion of non-address-taken slots on the S2 suite.
- Confirm that the interpreter gives identical results before and after
  promotion, and that the verifier passes.
- Record the implementation complexity, and the static instruction counts
  against the Phase 4 slot-per-value backend.

**Revisit / resolve when.** Phase 4 is complete. Resolve with a design note
added to this entry.

**Owner review (2026-11-03).** The status stays Proposed. The owner
authorized the resolving experiment as the first Phase 5 work, starting only
after Phase 4 is accepted (accepted 2026-11-03, so it may start):
- It runs on the existing load/store IR and covers dominators, φ placement,
  renaming, and the verifier invariants of the SSA form.
- The construction algorithm, and whether SSA lives in the same IR package
  or a second one, stay open until the experiment gives evidence.
- No register allocation is part of it.

**Experiment record.** D-006 was Proposed throughout parts 1–4.
- Part 1 (2026-11-04): the dominator tree and dominance frontiers
  (`ir.Dominators`, `internal/ir/dom.go`). It is an analysis over the
  current IR and changes no contract. Accepted by the owner 2026-11-04.
- Owner decisions on the plan (2026-11-04): the SSA form lives in
  `internal/ir` and is marked per function; φ operands name their incoming
  edges explicitly; SSA is pruned, with no `undef`. The SSA contract is
  D-025; this entry stays the experiment decision.
- Part 2 (2026-11-04): the `phi` instruction, its printed form, and the
  SSA-level verifier of D-025, with hand-built tests. No slot promotion
  yet; lowering, the interpreter, and the backend are unchanged. The owner
  accepted D-025 on 2026-11-05. D-006 itself stayed Proposed.
- Part 3 (2026-11-05): `ir.Promote` converts an ordinary function to
  pruned SSA. It computes slot liveness, places φs in the iterated
  dominance frontiers (Cytron et al.) where the slot is live, and renames
  over the dominator tree. The construction is the dominance-frontier
  algorithm on the load/store IR, after lowering, which is unchanged. The
  interpreter executes φ as D-025 specifies.

  On the S2 suite the interpreter gives identical stderr and exit status
  before and after promotion, and the promoted IR verifies
  (`TestPromoteSuite`). The suite has 239 programs: 34 corpus `run`
  programs, 200 generated, and 5 that overflow the stack. It has 418
  functions and 9,351 slots: promotion removed 22,065 loads and 12,652
  stores, added 2,578 φs, and took IR instructions from 89,116 to 56,977.
  These are static IR counts, not machine instructions.

  `FuzzGenerated` now checks the same equivalence. The pass is
  `internal/ir/promote.go`, 221 lines.
- Part 4 (2026-11-05): the amd64 backend consumes SSA functions directly,
  with no machine IR. A φ has a frame cell like any value and emits no
  code. Each edge into a block with φs copies the operands for that edge
  into the φs' cells as one parallel copy: a copy is emitted once no
  remaining copy reads its destination, and a cycle is broken by saving
  one destination in `%rcx`. A `branch` puts each edge's copies only on
  the path for that edge: after the conditional jump, or under a label of
  its own (`.L<f>.b<n>.1`) when both targets have φs. Critical and
  parallel edges are thereby split in the emitted code; the CFG is not
  changed. Value cells are numbered by rank of value number, so the gaps
  promotion leaves take no frame space. For ordinary functions, whose
  numbering is dense, this is the same layout, and the slot-based assembly
  is byte-identical to that of the previous backend on all 384 programs
  compared (the corpus `run` programs, generated seeds 1–600, and the
  overflow programs). The change is in `internal/amd64/amd64.go`.

  Tests:
  - `internal/amd64/ssa_test.go`, run natively and in the interpreter:
    - a loop header whose φs swap, rotate three ways, fan out from an
      overwritten φ, and keep their own value;
    - every `branch` shape: φs only at the true target, only at the false
      target, at both, and parallel edges to one block, along critical
      edges;
    - a loop that exits from the block its back edge assigns.
  - `TestNativeSSASuite` builds every S2-suite program (239) twice, as
    lowered and with every function promoted. Both executables and the
    interpreter give the same stderr and exit status.
  - Six bugs were planted in the φ lowering:
    - Four were detected: sequential copies with no cycle breaking,
      operands looked up per predecessor instead of per edge, the wrong
      edge's copies, and a dropped copy.
    - Copies made before the branch was decided were detected only after
      the loop-exit test was added for it.
    - Saving a cycle's source instead of its destination is equivalent,
      since in a cycle every source is a destination.

  **Measurement.** `go test ./cmd/aether -run TestNativeSSASuite -v`
  (setting `AETHER_SSA_REPORT=FILE` also writes per-function figures).
  - Same programs, same Aether build, same flags, and the same runtime.
  - Promotion is the only difference.
  - Environment: go1.26.1, GNU as and ld 2.42, WSL2.
  - Instructions are counted in the emitted assembly; code bytes are the
    sizes of the `main.*` function symbols in the linked executable.

  On 547 functions (418 compiled functions plus 129 empty `main.init`
  stubs):

  | Static measure | Slot-based | SSA | Change |
  |---|---|---|---|
  | Machine instructions | 234,359 | 176,641 | −24.6% |
  | Code bytes | 1,419,429 | 1,034,373 | −27.1% |
  | Frame bytes, summed over functions | 563,520 | 332,928 | −40.9% |
  | Largest frame | 17,200 | 10,480 | −39.1% |
  | `aether.mainstack`, summed over programs | 545,056 | 324,144 | −40.5% |

  - No function is larger under SSA by any of these measures. 287
    functions are smaller, and 260 are unchanged: the stubs and the
    functions without slots.
  - Per function with more than one instruction, the ratio of SSA to
    slot-based instructions ranges from 0.48 to 1.00, with median 0.81.
  - No cycle of φ copies occurs in the suite (no `%rcx` save), so cycles
    are covered only by the hand-built tests.
  - These are static counts. Run time was not measured, and no run-time
    improvement is claimed. The stack used at run time scales with the
    frame sizes of the active calls; it was not measured.

**Resolution (design note, accepted 2026-11-05).**
- **Timing.** SSA arrives in Phase 5, after control flow and functions work
  natively, as proposed.
- **Construction.** SSA is built after lowering, by promoting the slots of
  the load/store IR (`ir.Promote`). The method is Cytron et al.: dominance
  frontiers (Cooper–Harvey–Kennedy dominators), φ placement in the
  iterated frontiers, pruned by slot liveness, and renaming over the
  dominator tree. Lowering is unchanged. Construction during lowering was
  not needed.
- **One IR package.** Both forms share `internal/ir`: the instruction set,
  printer, verifier, interpreter, and backend. They are distinguished by
  `Func.SSA`; D-025 is the SSA contract. No case needed a different data
  structure.
- **Backend input.** The current backend consumes SSA IR directly. Whether
  register allocation needs a separate machine IR is not decided here; it
  belongs to the register-allocation work.

**Final results.**
- Part 1: the dominator tree and dominance frontiers.
- Part 2: `phi` with explicit incoming edges, and the SSA verifier
  (D-025).
- Part 3: promotion and φ execution in the interpreter. Identical
  interpreter results on the 239 S2-suite programs.
  - IR instructions went from 89,116 to 56,977: 22,065 loads and 12,652
    stores removed, 2,578 φs added.
- Part 4: φ lowering in the backend. On the same suite, the slot-based
  and SSA executables and the interpreter agree, and the slot-based
  assembly is unchanged.
  - The static figures are in the table under part 4: 24.6% fewer machine
    instructions, 27.1% fewer code bytes, 40.9% fewer frame bytes, and no
    function larger under SSA.

**Measurement methodology.** The static method of part 4 is kept as the
method for later comparisons:
- the same programs, Aether build, flags, runtime, and tools;
- instructions counted in the emitted assembly;
- code bytes from the function symbols of the linked executable;
- frame sizes from each prologue;
- the environment recorded.

**Run-time performance and run-time stack usage were not measured.** The
figures are static counts, and no run-time improvement is claimed from them.

**Remaining limitations.**
- **No register allocation.** The SSA backend is as naive as the
  slot-based one. Every value, including each φ, is in memory, and the
  parallel copies go through `%rax` and `%rcx`. A φ copy runs on every
  edge into its block, even when the value is unchanged along that edge,
  except where the operand is the φ itself.
- **SSA is test-only.** Nothing in `aether build` or `aether check`
  promotes, and no flag selects it. Built executables are those of the
  slot-based path. `FuzzGenerated` checks promotion in the interpreter
  only, not natively.
- **φ cycles are covered only by hand-built tests.** No S2-suite program
  produces a cycle of φ copies, so the `%rcx` cycle breaking is exercised
  only by `TestNativePhiCopies`.
- There are no corpus golden files for SSA IR or SSA assembly.

**Negative controls.** The planted φ-lowering bugs were not added to the
controls of `TESTING.md`. Each one that changes behavior is detected by a
permanent test: `TestNativePhiCopies`, `TestNativePhiEdges`,
`TestNativePhiLoopExit`, or `TestNativeSSASuite`. The one bug the first
tests missed, copies made before a branch is decided, led to
`TestNativePhiLoopExit`.

---

## D-007: Executable path: GNU assembler text, `as`, `ld`

**Status:** Accepted. D-008 (owner review, 2026-10-24) extends this path beyond
the early phases.

**Context.** The first milestone must produce a native Linux x86-64 executable
whose program logic comes from Aether's backend.

**Decision.** The amd64 backend emits GNU assembler source in AT&T syntax. The
driver runs `as --64` on it and on Aether's runtime assembly (D-009), then links
with `ld -static -nostdlib`, entry symbol `_start`. No libc, no C compiler, no
Go toolchain in the build path.

**Ownership boundary.** Aether chooses every instruction, register, stack slot,
symbol, and data layout. `as` only encodes instructions Aether has fully
specified and writes an ELF relocatable object. `ld` only resolves symbols
and lays out the static executable. D-008 defines the details.

**Alternatives considered.**
1. Emit ELF directly now, which needs an instruction encoder and ELF writer
   before the first executable (cost in D-008).
2. Emit C and use gcc. Rejected: gcc would do instruction selection and register
   allocation, so the backend would not be Aether's.
3. Emit Go assembler and use `go tool asm`/`go tool link`. Rejected: it brings
   the gc toolchain into the build path and ties Aether to gc's object format
   and runtime expectations.

**Rationale.** It is the smallest route to an executable. It keeps generated code
human-readable for debugging, and both tools were verified locally (E2).

**Consequences.**
- Builds depend on GNU binutils on the host. Verified: GNU as 2.42 and GNU ld
  2.42 on Ubuntu 24.04. Missing tools must produce a clear error.
- The Phase 3 backend may assign every IR value a stack slot (no register
  allocation). That is correct but slow, and it is replaced in Phase 5.
- AT&T is GAS's native syntax. Intel syntax with `.intel_syntax noprefix`
  also assembled in E2. AT&T was chosen to avoid GAS's Intel-mode ambiguity
  between symbol names and register or keyword names.

**Evidence.** Experiment E2.

**Revisit when.** A trigger listed in D-008 occurs.

---

## D-008: GNU `as`/`ld` as the long-term encoding and linking path

**Status:** Accepted (owner review, 2026-10-24). This was originally registered
as a Proposed evaluation of an in-house encoder, ELF writer, and linker. That
option is kept below as an alternative that was considered and not
prioritized.

**Context.** D-007 put GNU binutils in the build path for the first milestone.
The open question was whether to plan to replace them.

**Decision.**
1. GNU `as` and `ld` are accepted as the initial, and potentially long-term,
   tools for encoding and linking.
2. **Aether owns:**
   - instruction selection
   - register allocation
   - stack layout
   - calling convention
   - assembly emission
   - symbol naming
   - data layout
   - the runtime
   - the semantics of the generated program
3. **`as` only:** translates Aether-generated assembly into ELF relocatable
   objects.
4. **`ld` only:** combines Aether's objects and runtime objects into the final
   static executable.
5. No custom assembler, ELF object writer, or linker is to be prioritized
   unless a concrete engineering requirement justifies one. That requirement
   must be recorded as a new decision that supersedes this one.

**Tool requirements.** These are binding on the driver (`internal/toolchain`,
`ARCHITECTURE.md` §8).
- **Availability check before use.**
  - Locate `as` and `ld` (on `PATH` by default; an explicit override mechanism
    is defined in Phase 3).
  - Confirm they are GNU tools: the first line of `as --version` starts with
    `GNU assembler`, and `ld -v` starts with `GNU ld` (both observed in E6).
  - Confirm they can target x86-64 ELF.
  - The host and target platform is checked too: Aether only targets
    linux/amd64, and running produced executables requires a linux/amd64 host.
- **Clear errors.** A missing, non-GNU, or failing tool produces a diagnostic
  of class `tool` (exit code 5, per the proposal in `ARCHITECTURE.md`). The
  diagnostic names the tool, the path searched or used, the version line when
  available, and the tool's stderr. No executable is left at the output path
  (`ARCHITECTURE.md` §Diagnostics).
- **Version recording.** The tool version lines are recorded in `-x`/verbose
  output and in test logs.
- **Reproducible builds.** With identical inputs and configuration, output is
  byte-identical:
  - Identical inputs means the same Aether binary, source bytes, flags, and
    `as`/`ld` versions.
  - Tools run by absolute path, with fixed argument lists and a fixed
    environment (`LC_ALL=C` only; E9), in a fresh work directory, with fixed
    relative file names.
  - Generated assembly must not contain absolute or temporary paths,
    timestamps, or host-dependent data. In particular, any `.file` directive
    may name only the source path as given on the command line.
  - No build-id or other nondeterministic linker option is passed.

**Alternatives considered.**
1. **An in-house x86-64 encoder plus an ELF relocatable writer, keeping `ld`.**
   - It would need correct encoding (REX prefixes, ModRM/SIB, displacement
     sizes, immediates) for every emitted instruction, plus branch relaxation,
     section, symbol, and string tables, and relocations (`elf(5)`, gABI,
     psABI).
   - **Benefit:** no `as` dependency, and encoding becomes testable byte for
     byte against `as`.
   - **Not prioritized:** large cost; it does not change any semantic
     decision Aether makes.
2. **A full in-house linker as well.**
   - **Benefit:** fully hermetic builds.
   - **Not prioritized:** adds static-linking and layout work on top of
     option 1, with no current requirement.
3. **Use binutils only through Phase 5, then reassess.** This was the original
   Proposed plan. It was replaced by this decision so that early backend work
   is not shaped around a replacement that may never be needed.

**Rationale.** The project's ownership goal is about the decisions that
determine the generated program. Under this boundary every one of those
decisions stays with Aether. `as` and `ld` are mature, well-documented, and
available on the target platform. Phase 0 experiments (E2, E6) showed they
produce static, libc-free executables reproducibly.

**Consequences.**
- GNU binutils is a host prerequisite for `aether build`, and it is documented
  in `README.md`.
- Hosts without GNU binutils are unsupported. Tests that need the tools skip
  with a visible message (`TESTING.md`).
- Milestone 1 provenance is established by having the test harness rebuild
  the executable independently from Aether's emitted assembly with GNU
  `as`/`ld` and comparing bytes (`ROADMAP.md` §Milestone 1, check P3). It does
  not rely on Aether owning the encoder.
- Debug info (DWARF), if added, would also be emitted as assembler directives.

**Revisit when** any of these concrete requirements appears:
- `as`/`ld` time measurably dominates compile latency on recorded workloads
  (`BENCHMARKS.md`).
- A required platform lacks GNU binutils.
- Hermetic, tool-free builds become a stated requirement.
- A needed encoding or linking feature cannot be expressed through GAS or GNU
  ld.

---

## D-009: Aether-owned minimal runtime; no gc runtime, no libc

**Status:** Accepted for Phases 3 and 4. Each later runtime feature is decided
in its own phase (D-010 and others).

**Context.** Generating machine code is not the same as implementing Go. Even
`println`, process start, and exit need runtime support. Go's runtime
(`/usr/local/go/src/runtime`) assumes gc's ABI (for example R14 holding the
current goroutine and X15 being zero on amd64, per `abi-internal.md`), gc
linker-generated metadata (gc binaries carry `.gopclntab`, verified in E1), and
the full G/M/P scheduler model (`runtime/HACKING.md`).

**Decision.** Aether ships its own runtime, starting tiny:
- `_start`: establish 16-byte stack alignment, call `main.main`, then
  `exit_group(0)`. Amended below: since F1, `main.main` runs on a stack the
  runtime maps, and from Phase 4 increment 4.2 that stack has a fixed
  minimum size and a software bound.
- Printing support for `println` of integers (signed decimal, space-separated,
  trailing newline, to file descriptor 2, matching gc; see E1), using the raw
  `write` syscall.
  - Short writes are continued and `EINTR` is retried.
  - Any other write error is ignored, and the program continues. gc
    ignores write errors too: with stderr closed or on `/dev/full`, a gc-built
    `println` program still exits 0 (E7).
- For Phase 4, a minimal panic path: print the message, `exit_group(2)`.

**Amendment (2026-10-25, F1, detailed in D-022).** `_start` no longer runs
`main.main` on the process stack. It maps a stack sized from the compiler's
`aether.mainstack` datum, with a guard page, and exits with status 2 and a
fatal error if it cannot. The process stack limit no longer decides whether a
valid program runs. This covers Phase 3 only, where `main.main` is the only
function and its stack need is known exactly at build time. It is not a
general stack strategy: with calls of unknown depth (Phase 4 recursion) no
size is known at build time, and overflow must be detected rather than
excluded. The Phase 4 amendment below replaces it from increment 4.2.

**Amendment (2026-10-26, Phase 4 stack; accepted by the owner, E13).** From
Phase 4 increment 4.2, when functions and recursion arrive, `_start` maps one
runtime stack and the generated code enforces its bound. The guard page is
not what detects overflow.
- **Size.** S = max(DEFAULT, `aether.mainstack`) with DEFAULT = 256 MiB. The
  `max` keeps Phase 3 programs whose `main` frame is larger than DEFAULT
  running.
- **Mapping.**
  - `total` = 4096 + round_up(S + 4096, 4096): a guard page, then the stack
    rounded up to whole pages.
  - `mmap(NULL, total, PROT_READ|PROT_WRITE, 0x20022, -1, 0)`, where `0x20022`
    is `MAP_PRIVATE|MAP_ANONYMOUS|MAP_STACK`, the flags Phase 3 already uses.
    `MAP_NORESERVE` (`0x4000`) is deliberately not used.
  - `mprotect(base, 4096, PROT_NONE)`: the lowest page is the guard.
- **Layout.** [`base`, `base`+4096) is the guard page. [`base`+4096,
  `base`+8192) is a 4096-byte reserve, used only as stated in D-011. The stack
  limit is `L` = `base` + 8192, and frames may use [`L`, `top`), where `top` =
  `base` + `total`. Since `total` − 8192 ≥ S ≥ `aether.mainstack`, the check
  in `main.main`'s own prologue always passes.
- **Startup order.** `_start` stores `L` in `aether.stacklimit`, a writable
  8-byte `.bss` word, **before its first call into Aether code**. If it did
  not, the word would be 0 and every bound check would pass. `_start` then
  sets `%rsp` to `top` and calls `main.main`. From increment 4.6, which adds
  package initialization (D-023), it calls `main.init` first, then
  `main.main`. It then calls `exit_group(0)`.
- **Overflow.** A prologue check that fails jumps to `aether.stackoverflow`,
  which writes `fatal error: stack overflow` to fd 2 and exits with status 2
  (`SEMANTICS.md`, planned divergence V-2).
- **Mapping failure.** As in Phase 3: `fatal error: cannot allocate the main
  stack`, exit 2 (V-1).

**What is guaranteed:**

| Failure | Outcome | Guaranteed |
|---|---|---|
| Overflow detected by a prologue check | `fatal error: stack overflow`, exit 2 | Yes, deterministically for a given program and stack size. Write errors are ignored, so the message can be lost if fd 2 is unwritable, but the status is still 2. |
| `mmap` or `mprotect` fails | V-1 message, exit 2, before any Aether code runs | Yes |
| Memory runs out while stack pages are first written | Can be killed by SIGKILL (the out-of-memory killer, system-wide or a memory cgroup), or get SIGSEGV or SIGBUS; no message | **No.** SIGKILL cannot be caught, and the runtime installs no signal handlers. |
| A compiler or runtime defect writes below the reserve | SIGSEGV if the write hits the guard page; a write more than 4096 bytes below can corrupt other memory instead | **No.** This is a bug, not supported behavior. |

**Why no `MAP_NORESERVE`.** Neither flag set guarantees physical memory.
Pages are allocated on first write, and `mmap(2)` warns that without a
reservation "one might get SIGSEGV upon a write if no physical memory is
available". The flag only changes when the kernel may refuse the mapping:
- **Overcommit mode 0** (the default; measured on this host, E13): an ordinary
  mapping larger than about RAM plus swap is refused (14 GiB succeeded,
  16 GiB failed with `ENOMEM`). With `MAP_NORESERVE` even 1024 GiB succeeded.
  The kernel marks the two as `ac` (accounted) and `nr` in the `VmFlags` of
  `/proc/<pid>/smaps`.
- **Mode 1:** neither is ever refused. **Mode 2:** the kernel ignores
  `MAP_NORESERVE` and charges both against `CommitLimit`. Both statements come
  from the kernel's overcommit documentation and were not run here (changing
  the mode needs a system setting change).

At 256 MiB the flag changes nothing on a host with enough RAM and swap. On a
small host it would turn a clean startup failure (V-1) into a possible later
kill, so it is not used.

**Limitations (documented, not handled):**
- Out-of-memory termination while the stack is in use cannot be made clean.
- A guard-page fault means a defect, and produces no diagnostic.
- With a stack of at least 256 MiB, a small `ulimit -v` makes every program
  fail at startup with V-1. Phase 3 programs ran under such limits. Measured
  on 2026-10-29 by bisection on this host, for the 9,240-byte executable of
  `s1_03_milestone1`: it runs with `ulimit -v 262328` (KiB) and fails with
  V-1 at 262327, a threshold of 256 MiB plus 184 KiB. Other programs and
  hosts can differ slightly. `TestRuntimeStack` checks a failure at 128 MiB
  and a run at 1 GiB.
- Runaway recursion uses up to S bytes of memory before it overflows.
- Aether frames are larger than gc's, so Aether overflows at a smaller
  recursion depth than gc does at its 1e9-byte limit. The limit is stated in
  bytes, not calls.

**Required tests** (none has run yet; they belong to increment 4.2): see
D-011 and `ROADMAP.md` Phase 4.

In Phases 3 and 4 the runtime is hand-written GNU assembly kept in the
repository. Once Aether can compile a large enough subset, runtime routines
should move to Go source compiled by Aether itself. Linux syscalls follow the
kernel convention in the psABI (`kernel.tex`: number in `rax`, arguments in
`rdi, rsi, rdx, r10, r8, r9`, `rcx`/`r11` clobbered).

**Alternatives considered.**
1. Link against gc's runtime. This needs gc ABI compatibility and gc metadata
   formats, and would make Aether a gc-compatible backend rather than an
   independent compiler. It is not ruled out forever, but rejected for now.
2. Runtime in C linked with libc. This adds a C compiler and libc to the
   trusted path and hides syscalls and startup behind libc.

**Rationale.** It is the smallest runtime that can support the first milestone.
The boundary between compiler and runtime stays visible and owned.

**Consequences.** Every runtime feature is Aether's work. Panic messages,
tracebacks, and formatting will differ from gc's until implemented. Each
difference is listed in `docs/SEMANTICS.md`.

**Evidence.** `abi-internal.md`, `runtime/HACKING.md` (local source);
psABI `kernel.tex` (see research notes); experiments E1 and E2.

**Revisit when.** Phase 9 or 10, when GC and the scheduler are designed, and
reusing or adapting gc's runtime must be re-evaluated explicitly.

---

## D-010: Memory management and garbage collection

**Status:** Accepted (2026-11-14, owner decision): option 1 for Phase 7, without
the resolving experiment. The choice between options 2 and 3 stays open until
Phase 9. Phase 9: option 2, by D-046.

**Decision (Phase 7).** A non-collecting bump allocator. The runtime reserves a
64 GiB heap with `MAP_NORESERVE` on the first allocation and hands out
8-byte-aligned, zeroed blocks from it in order; nothing is ever freed. A
zero-size allocation returns one fixed address, `aether.zerobase`. When the
reservation is used up, the program writes `fatal error: runtime: out of memory`
and exits with status 2. Memory therefore grows with every allocation: a
documented divergence from gc (`SEMANTICS.md`), not conforming Go, until Phase 9.
The interpreter allocates the same way, with the same limit.

**Context.** Heap allocation enters with pointers, slices, and closures
(Phases 7 and 8). Go requires automatic memory management, but no program in
the early subsets needs the heap.

**Options under consideration.**
1. A non-collecting bump allocator as an interim step. This is simple and
   correct for short programs, but memory grows without bound. It is
   acceptable only if documented as non-conforming.
2. A conservative mark-sweep collector. It needs no stack maps, but it can
   retain garbage and cannot move objects.
3. A precise collector. This requires pointer maps for stack frames and globals
   and safe points, which places requirements on the backend and register
   allocator.

**Recommendation.** Use option 1 in Phase 7. Choose between 2 and 3 before
Phase 9. Even if option 3 is deferred, the backend design in Phase 5 should
leave room for stack maps.

**Missing evidence.** The cost of retrofitting stack maps onto the Phase 5
register allocator. The owner's tolerance for a non-conforming interim
allocator.

**Resolving experiment.**
- Emit a pointer map for one function in the Phase 5 backend, then check it
  against a hand-written expected map.
- Measure peak RSS of Phase 7 workloads under a bump allocator (`/usr/bin/time
  -v`).
- The owner decides whether that growth is acceptable as an interim step.

**Resolve when.** Before Phase 7 begins.

---

## D-011: Calling convention for Aether-compiled functions

**Status:** Accepted (2026-10-26, owner approval after the Phase 4 design
gate, E13): option 3, as the stack-based convention **ABI-S0**. Since D-031,
ABI-S0 is the convention of `aether build -O0` only; the default build uses
ABI-R1 (D-030), which keeps ABI-S0's frame chain, stack check, and caller-saved
registers. It is required
before Phase 4 increment 4.2, which introduces calls; increment 4.1 does not
depend on it.

**Context.** Phase 3 has only two kinds of calls:
- `_start → main.main`, with no arguments.
- `main.main →` the runtime print helpers. These use the narrow
  runtime-helper interface in `ARCHITECTURE.md` §Runtime integration boundary,
  which is fixed in Phase 3 and does not pre-empt this decision.

Phase 4 adds Aether-compiled functions with parameters and multiple results.
This decision covers those.

**Options.**
1. **System V AMD64** (integer arguments in `rdi, rsi, rdx, rcx, r8, r9`;
   `rbx, rbp, r12–r15` callee-saved; stack 16-byte aligned before `call`; per
   the psABI). Well documented and interoperable with C. Only two integer
   return registers, so Go multi-results need memory.
2. **Go ABIInternal** (`RAX, RBX, RCX, RDI, RSI, R8, R9, R10, R11` for integer
   arguments and results; R14 for the goroutine; X15 zero; per
   `abi-internal.md`). It matters only if gc interop is ever wanted, and its
   fixed registers presuppose gc's runtime.
3. **An Aether-internal convention**, initially all stack-based (simplest),
   later register-based.

**Decision: ABI-S0.** Calls between Aether-compiled functions are direct calls
to the symbol `main.<name>`, defined in one documented place in the amd64
backend. A register-based successor follows in Phase 5 with the register
allocator. There is no foreign (System V) boundary; adding one needs its own
decision.
- **Words.** Each argument and result is one 8-byte word in canonical form
  (D-023): signed integers sign-extended to 64 bits, unsigned integers
  zero-extended, `bool` as 0 or 1.
- **Outgoing area.** A caller reserves A = 8·max(P+R) bytes over all its call
  sites (P arguments, R results; 0 without calls) at the **bottom** of its
  frame. A is part of the frame size, Size = round_up(8·(slots + values) + A,
  16), and **Size ≤ 2³⁰** (`maxFrame`), outgoing area included; a larger frame
  is an internal error.
- **Offsets.** The caller stores argument i at `8i(%rsp)`, calls, and reads
  result j from `8(P+j)(%rsp)`. The callee sees the same words at
  `16+8i(%rbp)` and `16+8(P+j)(%rbp)`, because `call` and `pushq %rbp` lower
  `%rsp` by 16 before `movq %rsp, %rbp`.
- **Caller.** It never moves `%rsp` after the prologue, so nothing is cleaned
  up after a call. It copies every result into a value cell before its next
  call (D-023 tuple storage), and assumes nothing about the argument words
  after the call.
- **Callee.** It may write anywhere in its argument and result words, and must
  write every result word before `ret`. It restores `%rbp` and `%rsp`, so
  `ret` pops only the return address.
- **Alignment.** `%rsp` ≡ 0 (mod 16) at every call; so 8 at entry and 0 after
  `pushq %rbp`. Size is a multiple of 16, so every call made from a body,
  including calls to runtime helpers, is aligned.
- **Registers.** The callee preserves only `%rbp` and `%rsp`. Every other
  general-purpose register, the flags, and the vector registers may be
  clobbered. The direction flag is clear at entry and exit. The frame-pointer
  chain (`0(%rbp)` holds the caller's `%rbp`) is mandatory.
- **Prologue.** Before anything is written below the return address:

  ```
  f:  movq  aether.stacklimit(%rip), %rax
      addq  $Size+8, %rax
      cmpq  %rax, %rsp
      jb    aether.stackoverflow
      pushq %rbp
      movq  %rsp, %rbp
      subq  $Size, %rsp      # omitted when Size is 0
  ```

  `%rax` is free at entry because ABI-S0 passes nothing in registers. The
  jump is a `jb`, not a call, so nothing is pushed. The epilogue is unchanged
  from Phase 3: `movq %rbp, %rsp; popq %rbp; ret`.
- **Recursion** needs nothing special: every activation has its own frame,
  and every prologue, including `main.main`'s, is checked.
- **Boundaries.**
  - Aether to Aether: ABI-S0.
  - Aether to runtime helpers: the existing helper interface (argument in
    `%rdi`; the helper preserves `%rbx`, `%rbp`, `%r12`–`%r15`). It is
    stricter than ABI-S0, so it is compatible. Every helper must state its
    stack use below `%rsp`, which must fit the reserve (below).
  - Process entry: `_start` calls `main.main` (and from increment 4.6
    `main.init`) as ABI-S0 calls with no arguments or results, and relies on
    no register surviving them.
- **Compatibility.** There is no separate compilation, so the compiler and
  runtime always change together, and ABI-S0 carries no stability promise.

**Why the bound check is correct.** With `L` the stack limit and `top` the
stack top (D-009 Phase 4 amendment):
- **Invariant I:** `%rsp` ≥ `L` at every call into Aether code. `_start`
  calls with `%rsp` = `top` ≥ `L`.
- The `call` writes the return address at [`rsp_call` − 8, `rsp_call`), at
  least `L` − 8: inside the reserve, above the guard page. The callee's entry
  `%rsp` is E = `rsp_call` − 8 ≥ `L` − 8.
- The callee writes the saved `%rbp` at [E−8, E) and its frame, outgoing area
  included, at [E−8−Size, E−8). Its lowest write is E − 8 − Size, so the
  requirement is E − 8 − Size ≥ `L`, that is **E ≥ T = `L` + Size + 8**.
- The four check instructions do not touch the stack, so `%rsp` = E when it
  compares, and execution falls through exactly when E ≥ T.
- After the prologue, `%rsp` = E − 8 − Size ≥ `L`, and the body never moves
  `%rsp`, so every call the body makes satisfies invariant I.
- **No wraparound.** `L` < 2⁴⁷ (a user-space address from `mmap` with no
  hint), and Size + 8 ≤ 2³⁰ + 8 < 2³¹, so the sign-extended 32-bit immediate
  is exact and positive. T < 2⁴⁷ + 2³¹ cannot carry out of 64 bits. The only
  way to get a false "safe" result is a wrong `L`, which is why `_start` must
  store it before its first call (D-009).
- **Reserve.** Below `L`, only these are written: a return address (8 bytes);
  the helpers, from a checked body (`aether.printint`: 8 + 40 + 8 = 56 bytes;
  `aether.printsp` and `aether.printnl`: 8); and `aether.stackoverflow`,
  entered at `%rsp` ≥ `L` − 8, which aligns `%rsp` (up to 8 bytes) and calls
  `aether.write` (8 bytes), at most 24 bytes. `aether.write` uses no stack.
  All fit in the 4096-byte reserve. A new helper, such as Phase 4's panic
  path, must state its own bound.

**Phase 3 basis (F1, D-022).** `main.main` runs on a stack the runtime maps
itself. ABI-S0 keeps that model, and D-009's Phase 4 amendment fixes its size
and limit.

**Rationale.** A stack-only convention is the smallest one that supports
parameters, any number of results, and recursion with the existing
slot-per-value backend, which keeps no value in a register across
instructions. The check makes overflow a clean, deterministic error for any
frame size, including frames larger than the guard page.

**Consequences.**
- Every call costs a memory load, an add, a compare, and a branch in the
  prologue.
- The backend's `NewFrame` must include the outgoing area in its 2³⁰ bound.
- The runtime gains `aether.stacklimit` and `aether.stackoverflow` (D-009).

**Evidence (E13).** A hand-written assembly prototype of this convention, run
outside the repository:
- a recursive function with one argument and two results, checking the
  callee's result and `%rsp` alignment at every level: depths 0, 1, 1000, and
  1,000,000 exit 0;
- 1.5 million frames of 48 bytes in a 64 MiB stack, and unbounded recursion
  with 1 MiB frames: `fatal error: stack overflow`, exit 2;
- with the check removed, both overflow cases die with SIGSEGV instead;
- a `jb` to `aether.stackoverflow` defined in another object file links with
  static `ld` (an `R_X86_64_PLT32` relocation) and works taken and not taken.

**Not yet executed** (required tests in `ROADMAP.md` Phase 4): the boundary
entries E = T and E = T − 16, the helpers and the overflow handler at the
reserve's edge, argument offsets with P other than 1, and the D-009 sizing.
The prototype mapped with `MAP_NORESERVE` (`0x24022`); rerun with `0x20022`,
its results were identical.

**Revisit when.**
- Phase 5 adds the register-based successor. It must keep a scratch register
  free at function entry for the check.
- Multi-word values (strings and structs, Phase 6).
- Closures need a context register (Phase 8).
- `defer`, `recover`, and unwinding (Phase 8).
- The runtime installs signal handlers: they then need an alternate signal
  stack, since only the reserve lies below `L`.
- Goroutines (Phase 10): the limit becomes per goroutine; the prologue keeps
  its shape.
- Stack maps for garbage collection (D-010).

---

## D-012: Initial supported Go subset (S1)

**Status:** Accepted (owner review, 2026-10-24, with the clarifications below)

**Decision.** Subset S1 is defined precisely in `docs/SEMANTICS.md` §Subset S1:
- A single file, `package main`, no imports, and only `func main()`.
- Local `var`/`:=`/`const` declarations of type `int`, assignment, `+= -= *=`,
  and `++`/`--`.
- Binary `+ - *`, unary `+ -`, parentheses, and nested blocks.
- `println` with `int` arguments.
- Everything else is rejected as `unsupported`.

**Owner clarifications (binding):**
1. **`println`.** It is supported in S1 as an explicitly supported compiler
   builtin. This is not a guarantee that `println` stays in the Go language,
   nor a commitment to any `println` behavior beyond what `SEMANTICS.md`
   specifies.
   - Output goes to **stderr**, matching gc, which was re-verified on the full
     S1 case catalog (E4).
2. **Specification fidelity.** S1 follows the Go specification for:
   - integer overflow (wraparound)
   - constant expressions
   - evaluation order
   - type checking
3. **Constants versus run-time arithmetic.** Constant-expression semantics are
   **never** inferred from run-time arithmetic.
   - Constant expressions are exact, and their values come from `go/types`
     (D-002).
   - A constant that does not fit `int` is a compile error (`invalid`), even
     where the same arithmetic on variables would wrap at run time (E5).
4. **Rejection.** Unsupported constructs are rejected explicitly, never
   silently miscompiled (D-003).
5. **Documentation.** S1's limitations and the exact verified test cases are
   documented in `SEMANTICS.md` §Subset S1.
6. **Imports.** The no-import restriction stays until package compilation is
   a separately scoped milestone (Phase 11 in `ROADMAP.md`, or an earlier
   milestone if the roadmap is re-scoped).

**Audit clarifications (2026-10-24).** These remove ambiguities in the accepted
scope. They do not add features. Details are in `SEMANTICS.md` §Subset S1.
- **Constant-expression operands.** The S1 operator and literal restrictions
  apply to constant expressions too.
  - A constant expression may use only integer literals, S1 constants, `+ - *`,
    unary `+ -`, and parentheses.
  - Float, imaginary, rune, and string literals are `unsupported` even where
    the resulting constant is an `int`, as in `var x int = 1.0`, which
    `go/types` accepts (E8).
- **Short variable redeclaration** (`a, c := 3, 4` with `a` already declared)
  is part of `:=` and is supported. A redeclared identifier is recorded in
  `types.Info.Uses`, not `Defs`, and must be lowered as an assignment to the
  existing variable. Treating it as a new variable would be a silent
  miscompilation (E8; case S1-10).
- **`println` arguments** must have type `int` in `types.Info`. Untyped
  integer constants default to `int` there (E8) and are accepted. Arguments of
  type `rune`, `float64`, or any other type are `unsupported`.
- **The blank identifier** is `unsupported` in every position, declaration as
  well as assignment.
- **Program-level checks.**
  - A package name other than `main` is `unsupported`: Aether builds programs,
    not libraries.
  - `package main` without `func main` is `invalid`. `go/types` does not report
    this, so Aether checks it (D-002, E8).

**Phase 1 implementation (2026-10-24).**
- The gate enforces S1 by default-deny. Testing found forms that need explicit
  rules (E12), now listed in `SEMANTICS.md` §Subset S1:
  - `func main() ()`
  - `func main()` without a body
  - `iota`
  - implicit constant values
  - parenthesized assignment targets
  - uses of package-level declarations
- All of these are rejected as `unsupported`, so S1's scope is unchanged.

**Rationale.**
- The program is observable without imports: `println` is a predeclared builtin
  defined in the spec's Bootstrapping section, and gc writes its output to
  stderr (E1). This allows byte-exact differential testing against gc.
- `/` and `%` are excluded for two **different** reasons, and both need work
  that S1 does not otherwise require (spec §Arithmetic operators, §Run-time
  panics; behavior confirmed in E1 and E7):
  - **Division by zero.** A zero divisor at run time causes a run-time panic,
    which needs the Phase 4 panic path. A constant zero divisor is already a
    compile error (E3).
  - **`MinInt / -1` and `MinInt % -1`.** These do **not** panic. The spec
    defines `q = x` and `r = 0`, and the gc-built binary printed
    `-9223372036854775808 0` and exited 0. x86-64 `IDIV` faults on this
    case, and Linux kills the process with SIGFPE (E10). So the backend needs
    an explicit check and a separate code path, not panic support.
  - Division truncates toward zero, and the remainder has the sign of the
    dividend (`-7/2 == -3`, `-7%2 == -1`, E7). This matches `IDIV` apart from
    the two cases above.
  - Deferring both operators keeps S1 free of run-time panics and special
    cases.
- Shifts are excluded because a negative shift count panics at run time, and
  x86 shift instructions mask the count (E10), so counts at or above the width
  need explicit handling.
- Wraparound overflow (`+ - *`) is included deliberately to test that Aether
  never treats signed overflow as undefined.

**Alternatives.** Observing results through the process exit status instead of
`println`. That avoids runtime output code, but Go cannot set an exit status
without `os.Exit` (an import), so a valid Go program could not express it.

**Risk.** The spec says `print`/`println` "are not guaranteed to stay in the
language". If they are removed from Go, Aether may keep supporting `println`
as an Aether builtin for its own tests, but differential testing of S1 would
then need another output channel (for example `os`, once imports exist). This
is accepted.

**Revisit when.** S1 turns out to be unimplementable as specified, or `println`
is removed from Go or changes its gc behavior.

---

## D-013: Dependency policy

**Status:** Accepted

**Decision.**
- **Compiler code:** Go standard library only. Adding any module dependency
  requires a decision entry stating its purpose, alternatives, and long-term
  consequences.
- **External tools in the build path:** only GNU `as` and `ld` (D-007). The
  official Go toolchain must never be invoked to compile the input program.
- **External tools in tests:**
  - the official Go toolchain, as a semantic oracle
  - `readelf`, `nm`, and `objdump`, for inspection
  - GNU `as` and `ld`, run by the test harness itself to reconstruct
    executables independently for the provenance checks (`ROADMAP.md`
    §Milestone 1)

  These are host tools, not module dependencies.
- **Standard-library packages Aether must not import:** `go/importer` and
  `go/build`. Both transitively depend on `os/exec` and can invoke the `go`
  command (E9; D-002).
- Candidates noted but **not adopted**: `golang.org/x/tools/go/ssa` (D-017),
  `golang.org/x/tools/go/packages` (only relevant for multi-package loading,
  Phase 11), `golang.org/x/perf/cmd/benchstat` (benchmark statistics, decided
  when benchmarking starts).

**Rationale.** Reusing standard-library packages is still reuse, and each one
is documented as such (D-001, D-002). Third-party modules would spread that
reuse without review.

**Revisit when.** A concrete need is blocked by the policy.

---

## D-014: Testing strategy with the official toolchain as oracle

**Status:** Accepted

**Decision.**
- The official Go toolchain, at a recorded version, is the semantic oracle for
  differential tests.
- The reference program is built with `go build` and then executed, never
  with `go run`. E1 showed `go run` reports exit status 1 when the program
  exited with 2.
- Comparison covers stdout, stderr, and exit status, with documented
  normalization only where Aether's runtime is known to differ.
- Full details are in `docs/TESTING.md`.

**Rationale.** gc is the de facto reference implementation. The spec is the
normative reference (`docs/SEMANTICS.md`), and gc is how spec interpretations
are checked mechanically.

**Consequences.** Behavior the spec leaves unspecified (for example some
evaluation orders) must not be differentially tested without marking it as such.

**Revisit when.** gc and the spec are found to disagree. The spec wins, and the
test is marked.

---

## D-015: Go toolchain version and module creation

**Status:** Accepted

**Decision.**
- Aether is implemented with, and targets the language version of, **Go 1.26**.
  This environment has go1.26.1 installed, and its spec reads "Language version
  go1.26 (Jan 12, 2026)".
- `go.mod` was **not** created in Phase 0 or the Phase 0 review, because there
  was no Go code. It was created with the first real code in Phase 1, with
  `go 1.26` and module path `github.com/stevenstank/aether`, and no `require`
  or `toolchain` lines.
- The module path was confirmed by the owner on 2026-10-24. Both the fetch and
  push URLs of the `origin` remote were checked on that date and are exactly
  `https://github.com/stevenstank/aether.git`.
- No `toolchain` line unless a reason appears.

**Rationale.** A `go.mod` without code would only make the repository look
initialized, which the project rules forbid.

**Revisit when.** A Go release changes semantics Aether depends on, or the
repository moves.

---

## D-016: Package layout: create packages only when code needs them

**Status:** Accepted

**Decision.** `docs/ARCHITECTURE.md` lists *candidate* package boundaries. A
package is created only when it gets real code and tests. Everything is under
`internal/` except the command, so nothing becomes a public API by accident.
Architecture-specific code lives under a per-target directory from the start.
Shared abstractions (for example a target-description interface) are extracted
only when a second user exists.

**Rationale.** It avoids both a monolith and premature framework design.

**Revisit when.** A boundary proves wrong during implementation. Update
`docs/ARCHITECTURE.md` in the same change.

---

## D-017: Reuse `golang.org/x/tools/go/ssa` as Aether's IR

**Status:** Rejected

**Context.** `go/ssa` already lowers typed Go to an SSA form with basic blocks.

**Reasons for rejection.**
- Its own documentation states that the form "is intentionally close to the
  source language to facilitate construction of source analysis tools. It is
  not intended for machine code generation."
- It is a third-party module dependency (D-013).
- Adopting it would hand Aether's middle end to another project, which defeats
  a central goal.

**Possible future use.** It could serve as a test-only cross-check of lowering
semantics. That would need its own decision entry.

**Evidence.** `golang.org/x/tools@v0.49.0/go/ssa/doc.go` (module cache).

---

## D-018: CLI exit codes and diagnostic output

**Status:** Accepted (Phase 1). This finalizes the proposal that was in
`ARCHITECTURE.md` §Diagnostics.

**Context.** Tests and users must be able to tell, from the exit status alone,
whether a program was invalid, outside the subset, or hit an Aether bug
(D-003, `TESTING.md`).

**Decision.**

| Code | Meaning |
|---|---|
| 0 | success: for `check`, the program is inside the supported subset |
| 1 | `invalid` |
| 2 | usage error |
| 3 | `unsupported` |
| 4 | `internal` |
| 5 | `tool` |

- **Mixed classes.** If one run produces diagnostics of several classes, the
  code is chosen by precedence: `internal`, then `tool`, then `invalid`, then
  `unsupported`.
  - The classification order (D-003) normally yields a single class.
  - `internal` wins because no other result can be trusted once Aether has
    malfunctioned.
- **Streams.**
  - Diagnostics and usage errors go to **stderr**.
  - Only `aether help` writes to stdout.
  - A successful `check` prints nothing.
- **Rendering.**
  - Each diagnostic is one line: `file:line:col: class: message`.
  - Unsupported diagnostics are followed by ` [feature]`, using the feature
    names in `SEMANTICS.md`.
  - Diagnostics are sorted by position, then class, feature, and message.
  - Positions ignore `//line` directives, so they always name the real file,
    line, and column.
    - For type-checker and gate diagnostics, this uses unadjusted
      `token.Pos` positions.
    - For syntax errors, `go/parser` reports only adjusted positions. The
      frontend re-parses a copy with the directives disabled by a same-length
      substitution, which keeps offsets unchanged. Before the closure audit
      this was not done, and such errors could name a nonexistent file.
- **Usage errors (exit 2).** These are problems with the command line rather
  than the program:
  - no or unknown command
  - no input file
  - an unknown flag
  - a file name not ending in `.go`
  - an input file that cannot be read
- **Internal errors.** A panic anywhere in the check pipeline is recovered by
  the driver and reported as an `internal` diagnostic (exit 4). It is never
  reported as a problem with the program.

**Alternatives considered.**
- A single non-zero code for every failure. This is simpler, but tests could
  not tell a limitation from a bug without parsing messages.
- Reporting unreadable input files as `tool`. Rejected: `tool` is reserved for
  external tools (D-008).

**Rationale.** Distinct codes give the test harness a machine-readable
classification (`TESTING.md` table). Single-line, sorted diagnostics make
golden tests deterministic.

**Consequences.** The codes, streams, and rendering format are a contract.
Changing them requires a superseding decision.

**Evidence.** `internal/diag` tests (rendering, sorting, exit-code
precedence); `cmd/aether` tests (`TestRunUsage`, `TestRunMultipleFiles`,
`TestInternalErrorReporting`, `TestBinary`, the golden corpus).

**Revisit when.** A new class of failure appears that none of the codes
describes.

**Phase 3 note.** D-022 applies these codes to `aether build`: exit 5 for
`as`/`ld` problems, and exit 2 also for failures of Aether's own file
operations (the work directory and the output file).

---

## D-019: `func main() ()` is `unsupported`, not `invalid`

**Status:** Accepted (Phase 1 closure audit). It records the classification
implemented in Phase 1.

**Context.**
- An empty result list, `func main() ()` (likewise `func init() ()`), is
  valid Go: the spec requires only that `main` return no value, and gc builds
  it.
- `go/types` reports "func main must have no arguments and no return values",
  because it tests the result list for nil rather than for emptiness (E12).
- Left alone, a valid program would be classified `invalid`, contradicting
  D-003.

**Decision.** The gate's pre-check, which runs before type checking (D-003),
rejects an empty result list on `main` or `init` as `unsupported`, feature
`empty-result-list`.

**Alternatives considered.**
1. **Accept it as S1.** It means the same as `func main()`. But `go/types`
   would still report an error, so Aether would have to suppress that
   specific type-checker error, presumably by matching its message. That is
   fragile, and it means editing the output of a component Aether reuses.
2. **Classify it as `invalid`, following `go/types`.** Rejected: the spec and
   gc say it is valid Go, and the spec is normative (`SEMANTICS.md`).

**Rationale.** `unsupported` is accurate (valid Go, not accepted by Aether)
and safe (nothing is compiled). S1 is defined with the form `func main() { … }`,
so rejecting this alternate spelling does not narrow S1 as accepted.

**Consequences.** One valid spelling of an S1 program is rejected. If S1 ever
needs it, accepting it requires handling the `go/types` error.

**Evidence and tests.** E12. Corpus files
`unsupported_empty_result_list.go` and `unsupported_init_empty_result_list.go`
with goldens. `gate_test.go` cases "empty result list" and "empty result list
on init". `TestCorpusAgainstGc` confirms gc builds both files.

**Revisit when.** `go/types` changes its check, or S1 is extended to include
this form.

---

## D-020: `func main()` without a body is `unsupported`

**Status:** Accepted (Phase 1 closure audit). It records the classification
implemented in Phase 1.

**Context.**
- The spec allows a function declaration without a body: it "provides the
  signature for a function implemented outside Go, such as an assembly
  routine".
- `go/types` accepts `func main()` with no body.
- gc rejects it with "missing function body", because no assembly
  implementation is supplied.
- So the spec says the declaration is valid, gc says the build fails, and S1
  has no way to supply an implementation from outside Go.

**Decision.** The gate rejects a body-less `main` as `unsupported`, feature
`function-without-body`. The corpus records gc's differing verdict with
`// aether:gc invalid`.

A body-less `func init()` is a different case. It is invalid Go ("func init
must have a body"), reported by both `go/types` and gc, and Aether classifies
it `invalid`.

**Alternatives considered.**
1. **Classify it as `invalid`, following gc.** Rejected: the spec permits the
   declaration. gc's error concerns a missing external implementation, not the
   validity of the source, and the spec is normative.
2. **Report it as `internal`.** This was the original behavior, until fuzzing
   found it (E12). It is wrong: the case is reachable, not an Aether
   malfunction.

**Rationale.** The program is valid Go that needs a capability S1 lacks: a
function implemented outside Go. That is what `unsupported` means.

**Consequences.** Classification differs from gc for this one program shape.
The difference is recorded in the corpus header, so the gc cross-check stays
exact.

**Evidence and tests.** E12. Corpus files `unsupported_main_without_body.go`
(`// aether:gc invalid`) and `invalid_init_without_body.go`, with goldens.
`gate_test.go` case "main without body". Fuzz regression seed
`cmd/aether/testdata/fuzz/FuzzCheck/1b8f36b006382399`.

**Revisit when.** Aether supports functions implemented in assembly.

---

## D-021: The S1 IR instruction set and its contract

**Status:** Accepted (Phase 2). It refines D-004 and replaces the `println`
expansion previously described in `ARCHITECTURE.md` §3.
Its "no branches" rule, its single `i64` type, and the `println` operand rule
are extended by D-023 from Phase 4 increment 4.1; everything else stands.

**Context.** D-004 fixed the IR's shape and left the instruction set to
Phase 2. S1 needs integer values, mutable locals, wrapping `+ - *` and
negation, `println`, and the end of `main`. Anything more would be untested
speculation (D-016).

**Decision.** The IR for S1 (`internal/ir`) is:
- **Program → functions → slots and blocks → instructions.** The entry point is
  the function named `main`, whose entry block is `Blocks[0]`.
- **One type, `i64`.** Go's `int` lowers to it.
- **Slots, not `alloc`.** A function lists its local variable slots. Every S1
  local lives for the whole call, so an instruction would add nothing. A slot
  has **no initial contents**: lowering stores the zero value of `var x int`
  explicitly, and the verifier rejects a load not preceded by a store.
- **Instructions are values.** An instruction with a result is numbered
  `vN`, in creation order. Operands point at earlier instructions.
- **Nine operations:** `const`, `load`, `store`, `add`, `sub`, `mul`, `neg`,
  `println`, `ret`. Arithmetic wraps modulo 2⁶⁴ and never traps.
- **`println` is one instruction** whose operands are already-evaluated
  values. It writes them in signed decimal to standard error, separated by
  single spaces and followed by a newline, ignoring write errors. It is not
  expanded in the IR into print-int, print-space, and print-newline steps.
  The backend makes that expansion into calls to the runtime helpers, whose
  interface (`ARCHITECTURE.md` §Runtime integration boundary) is unchanged.
- **No branches.** `ret` is the only terminator. A function therefore has
  one reachable block, and the verifier rejects any other block as
  unreachable. Branch instructions come with control flow (S2).
- **Positions** are a line and column on every slot and instruction, with the
  file named once per function. Lowering gives every instruction a real
  source position, so there are no synthetic positions.
- The text format, the full list of invariants, and which of them lowering
  guarantees are in `ARCHITECTURE.md` §4.
- There is no `aether run-ir` command. Tests run lowered programs through the
  interpreter in-process, so the CLI and D-018 are unchanged.

**Alternatives considered.**
1. **Expand `println` in the IR** into print-int, print-space, and
   print-newline instructions, as Phase 0 planned. Rejected: every consumer
   would have to re-derive one output line from several instructions, and the
   rule that all arguments are evaluated before any output (E7) would depend
   on lowering's instruction order rather than on the instruction's meaning.
2. **Zero-initialize slots implicitly.** Rejected: an explicit store keeps
   every value the program observes visible in the IR, and lets the verifier
   catch a lowering bug that forgets an initializer.
3. **An `alloc` instruction per local** (D-004's wording). Deferred until a
   local's lifetime can be shorter than its function or its address can be
   taken.
4. **A user-facing `aether run-ir` command.** Not needed for Phase 2's
   purpose, testing, and it would add a CLI contract.

**Rationale.** It is the smallest instruction set that expresses S1 with
every operation's meaning stated on the operation. With no branches, "defined
earlier in the block" and "stored earlier in the block" are exact dominance
and definite-assignment checks, so the verifier is complete for S1.

**Consequences.**
- The backend must expand `println` itself (Phase 3).
- S2 adds branch terminators. The verifier's reachability, dominance, and
  load-before-store checks must then become control-flow aware.

**Evidence and tests.** `internal/ir` tests: the printer's exact output, and
29 verifier negative tests, one per invariant. `internal/lower` and the IR
goldens `cmd/aether/testdata/check/*.ir`. `internal/interp` unit tests.
`TestInterpAgainstGc` (now `TestDifferentialAgainstGc`): for the 12 corpus
programs expected to run and 200
generated S1 programs, the interpreter's stdout, stderr, and exit status
equal those of the gc-built binary.

**Revisit when.** S2 adds control flow, or a construct cannot be lowered to
this form without a new instruction.

---

## D-022: The Phase 3 backend, runtime interface, and `aether build`

**Status:** Accepted (Phase 3). It fixes what D-007, D-008, and D-009 left
to Phase 3: the runtime helper names and interface, the tool override
mechanism, and the `build` command's behavior. It does not decide D-011.

**Context.** Milestone 1 needs a backend, a runtime, and a driver. The
earlier decisions fixed their shape (GNU `as`/`ld`, AT&T syntax, a
slot-per-value backend, a hand-written assembly runtime) but not these
details.

**Decision.**
- **Backend** (`internal/amd64`). Every slot and every IR value has its own
  8-byte `%rbp`-relative stack slot; each instruction loads its operands into
  `%rax` (and `%rdi` for helper arguments), computes, and stores the result.
  Frames are rounded to 16 bytes and limited to 1 GiB; a larger frame is an
  internal error, never wrong assembly. The mapping is in `ARCHITECTURE.md`
  §7. `main` becomes the symbol `main.main`.
- **Main stack** (F1 fix-up, 2026-10-25). The backend emits the read-only
  datum `aether.mainstack = 16 + frame size`. `_start` maps that many bytes
  plus a 4096-byte helper reserve, rounded up to pages, with a `PROT_NONE`
  guard page below, and calls `main.main` on it. If `mmap` or `mprotect`
  fails, it prints `fatal error: cannot allocate the main stack` through the
  new runtime routine `aether.write` and exits with status 2 (`SEMANTICS.md`
  V-1). Before this, a frame larger than the process stack (8 MiB by
  default, less under a reduced `ulimit -s`) built successfully and crashed
  with SIGSEGV, while gc ran the same program. Lowering the 1 GiB limit was
  rejected: it would still fail under a smaller `ulimit -s`. Deriving a bound
  from `RLIMIT_STACK` was rejected: it needs the top of the kernel's stack
  mapping, which can only be inferred from the auxv layout, and it would
  still turn programs gc runs into failures.
- **Runtime helpers.** `aether.printint` (argument in `%rdi`),
  `aether.printsp`, and `aether.printnl`. They require `%rsp` 16-byte aligned
  at the call, return nothing, preserve `%rbx`, `%rbp`, and `%r12`–`%r15`, and
  may clobber every other general-purpose register. They write to fd 2,
  continue short writes, retry `EINTR`, and ignore other errors.
- **`println` expansion.** The backend expands each `println` instruction
  into one `aether.printint` call per operand, `aether.printsp` between
  operands, and `aether.printnl` at the end. The operands live in the frame,
  which the helpers do not touch, and are all computed before the first call
  (D-021).
- **Tools.** `as` and `ld` are found on `PATH` and resolved to absolute
  paths; `PATH` is the override mechanism. `as --version` must start with
  `GNU assembler` and name an `x86_64-` target; `ld -V` must start with
  `GNU ld` and list the `elf_x86_64` emulation (`-V` prints the `-v` version
  line followed by the emulations). A tool that exits 0 without writing its
  output is a tool failure.
- **`aether build [-x] [-work] -o OUT FILE.go`.**
  - `-o` is required. `OUT` may replace an existing regular file, only when
    the build succeeds. A directory, symbolic link, other non-regular file, or
    the input file itself is refused as a usage error, before building.
  - The program is classified, lowered, verified, and emitted before any tool
    is looked for, so invalid and unsupported programs never run a tool or
    create a work directory.
  - The executable is copied to a temporary file next to `OUT`, made mode
    0755, and renamed over `OUT`. It is always copied, never renamed from the
    work directory, which usually lies on another file system.
  - Failures of Aether's own file operations (creating the work directory,
    writing the output) are reported as `aether build: …` with exit 2, like
    D-018's unreadable input files.
- No `aether run-ir` command (D-021 stands).

**Alternatives considered.**
1. **One runtime call per `println`**, passing a count and a pointer to the
   values. Rejected: it needs a memory-passing convention for a variable
   number of arguments, which belongs to D-011.
2. **Tool override by flags or environment variables** (`-as`, `AETHER_AS`).
   Not needed: `PATH` already selects the tools, the identity check still
   applies, and the Milestone 1 tests use `PATH` stand-ins.
3. **A default output name** (as `go build` derives one). Deferred: an
   explicit `-o` avoids silently replacing a file the user did not name.
4. **Renaming the link output when it is on the same file system.** Copying
   always is simpler and has the same failure guarantees.

**Rationale.** Each choice is the smallest one that meets the Milestone 1
requirements, and keeps everything that determines the generated program on
Aether's side (D-008).

**Consequences.**
- Phase 4's calling convention (D-011) must coexist with the helper
  interface, which is not a general calling convention.
- Generated code is slow: every value goes through memory. Phase 5 replaces
  this.

**Evidence and tests.**
- `internal/amd64`: the assembly golden file, constant selection, frame
  layout and limits, native execution of every operation at integer
  boundaries against the interpreter, and an ABI harness that checks the
  preserved registers, `%rsp`, formatting of `MinInt64` and `MaxInt64`, and
  that a write to `/dev/full` is ignored. `TestRuntimeStack`: frames of 64
  MiB and 1 GiB under a 1 MiB stack limit, and the fatal error under
  `ulimit -v`. `TestRuntimeStackGuard`: the usable stack extends exactly to
  the documented size, the page below it faults, and the stack top is
  page-aligned.
- `internal/toolchain`: identification and rejection of tools, the fixed
  environment, and error contents.
- `cmd/aether`: `TestBuild*`, the Milestone 1 acceptance test (P1–P6), and
  `TestDifferentialAgainstGc` (gc, interpreter, and native on 212 programs),
  `TestBuildLargeFrame` (the F1 regression), and `TestBuildOutputRefusals`,
  `TestBuildCleanup`, and `TestBuildFileFailures` (output refusals, cleanup
  after tool failures, and failures of Aether's own file operations).

**Phase 4 note (2026-10-26).** D-011 is now accepted as ABI-S0, which
coexists with the helper interface. Phase 4 adds runtime symbols in stages:
`aether.printbool` in increment 4.1 (D-023), and `aether.stacklimit` and
`aether.stackoverflow` in 4.2 (D-009 amendment). Each enters the runtime
boundary table in `ARCHITECTURE.md` when it is implemented, and the exact
symbol set checked by the Milestone 1 test changes with it.

**Revisit when.** Phase 5 introduces register allocation.

---

## D-023: The S2 IR extension, introduced in stages

**Status:** Accepted (2026-10-26, owner approval after the Phase 4 design
gate, E13), with staged introduction. Each part enters the IR, verifier,
interpreter, and backend only in the increment named below, with its tests.
It extends D-004 and D-021 and supersedes D-021's "no branches" rule.

**Context.** S2 (`ROADMAP.md` Phase 4) needs control flow, `bool`, sized
integer types, calls with parameters and multiple results, run-time panics,
and package-level variables. The S1 IR has one block per function and one
type. SSA, φ-nodes, register allocation, and optimization stay in Phase 5
(D-006) and are not part of this decision.

**Decision.**
- **Values stay local to their block.** An operand must be defined earlier in
  the same block, as in S1. Anything that crosses blocks goes through a slot:
  variables, parameters, call results used later, and the temporaries of
  `&&` and `||`. The operand check stays exact, and the backend keeps one
  cell per value.
- **Types.** `bool`, `i8`, `i16`, `i32`, `i64`, `u8`, `u16`, `u32`, `u64`,
  and `tuple(T1, …, Tn)`, which only a multi-result `call` may have. `int`
  lowers to `i64`, `uint` and `uintptr` to `u64`, `byte` to `u8`, `rune` to
  `i32`. Signedness belongs to the type; an operation's meaning follows its
  operand type.
- **Canonical form.** Every value is held as 64 bits: signed types
  sign-extended from their width, unsigned types zero-extended, `bool` as 0 or
  1. A `const` holds this canonical 64-bit pattern in `Const` (an `int64`),
  which must be in range for its type: `bool` ∈ {0, 1}, `i8` ∈ [−128, 127],
  `u8` ∈ [0, 255], `u32` ∈ [0, 2³²), and so on; `u64` uses all 64 bits. Every
  operation on a type narrower than 64 bits produces the canonical form of
  its exact result reduced modulo 2^width. For example, `i8` −128 / −1 is 128
  in 64 bits, which is −128 in `i8`.
- **Terminators.** `jump bK`; `branch v, bT, bF` (v is `bool`); `ret v…`
  (operands match the function's results); `panic K`, where K is a closed set
  of run-time errors: `divide` ("integer divide by zero") and `shift`
  ("negative shift amount").
- **Operations.**
  - `const` (typed); `eq`, `ne`, `lt`, `le`, `gt`, `ge`, which produce `bool`
    (on `bool` operands, only `eq` and `ne`); `not` on `bool`.
  - `add`, `sub`, `mul`, `neg`: wrap at the type's width.
  - `and`, `or`, `xor`, `andnot`, `com` on integers.
  - `div`, `rem`: truncate toward zero; `Min / −1 = Min` and `Min % −1 = 0`.
    **Precondition:** the divisor is not zero.
  - `shl`, `shr`: the count is an unsigned value. A count at or above the
    width gives 0, or the sign fill for `shr` of a signed type.
  - `conv T→U` between integer types: the canonical form of the source's
    value modulo 2^width(U).
  - `param i` (entry block only); `call f(args…)` (direct calls only);
    `extract i` of a tuple.
  - `gload g`, `gstore g, v`.
  - `println`, whose operands may be any integer type or `bool`.
  - `print`, with the same operands and evaluation rule as `println`, but
    written with no separators and no trailing newline. Evidence: for `int`,
    E1 (`print(1, 2); print(3)` writes `123`); for `bool`, `uint8`, and
    `int8`, E13 (`true-1false255-128`). The other types (`int16`, `int32`,
    `uint16`, `uint32`, `uint64`, at their extremes) were established in
    increment 4.4 (2026-10-29): `s2_i02_conversions_print` prints each with
    `print` and `println`, and the interpreter's and the executable's
    output equal gc's in `TestDifferentialAgainstGc`: decimal, signed by
    type, as `println` prints them.
- **Explicit checks.** Lowering guards division by zero and negative signed
  shift counts with a comparison, a `branch`, and a block ending in
  `panic K`, then converts a checked count to an unsigned type. Every
  operation is therefore total on valid IR. If the interpreter meets a
  violated precondition, it reports an **internal error** (a lowering bug),
  never a Go panic.
- **Tuple storage.** A `call` with two or more results has a `tuple` type and
  its own R value cells, which the backend fills from the outgoing area
  immediately after the call, before any other call (D-011). `extract i`
  must take a tuple-typed `call` in the same block as its operand, with i in
  range, and copies cell i. A tuple is used only by `extract`.
- **Program.** `Globals` (name, type, position) start at zero, unlike slots,
  so loads of globals need no definite assignment. A synthetic `Init`
  function, emitted as `main.init` and called by `_start` before `main.main`,
  runs package initializers in `types.Info.InitOrder`. It cannot be inlined
  into `main`, because Go programs may call `main()` recursively (gc accepts
  it, E13). Functions gain `Params` and `Results`.
  **`Init` rules (approved by the owner 2026-11-03):**
  - A program has an `Init` only when a package-level variable has an
    initializer (`types.Info.InitOrder` is not empty). Zero-valued globals
    and constants do not by themselves require one.
  - A `call` of `Init` is rejected by the verifier, and lowering never
    emits one.
  - When present, `Init` runs before `main`, initializing in `InitOrder`.
    A panic or stack overflow during initialization ends the program before
    `main` is entered as the program's entry.
  - An initializer may call `main` (Go forbids referring to `init`, not to
    `main`).
  - That the backend emits a `main.init` that only returns when there is no
    `Init` is an implementation detail, not part of this contract.
  Tests: `TestVerifyGlobals`, `TestLowerInit`, `TestGlobalsAndInit`,
  `TestPanicInInit`, `TestNativeGlobals`, `s2_g02_init_order`,
  `s2_g03_init_panic`, `s2_g05_init_calls_main`, and the `init` program of
  `TestStackOverflowAgainstGc`.
- **Positions.** Every instruction keeps a line and column, with one file per
  function (programs remain single-file). `branch`: its `if` or `for`
  keyword, or the `&&`/`||` operator. `jump`: its `break` or `continue`, or
  the closing brace that ends the block. `call`: the call expression.
  `panic`: the operator that can panic. Temporary slots: the operator that
  creates them. Globals: their identifier.

**Verifier invariants** (added or changed):
1. Every block is reachable from the entry. Lowering removes unreachable
   code (after `return`, `break`, or `for {}`) and renumbers blocks so IDs
   still equal indices.
2. Every block ends in exactly one terminator; `jump` and `branch` targets
   are blocks of the function; a `branch` condition is `bool`.
3. Operands are defined earlier in the same block, and their types are
   exactly what the operation requires (both operands of a binary operation
   have the same type).
4. **Definite assignment** is a forward "must be stored" dataflow over the
   reachable blocks:
   - `in(entry)` = ∅; every other block starts with `in` = all slots.
   - `out(b)` = `in(b)` plus the slots `b` stores.
   - `in(b)` = the intersection of `out(p)` over b's predecessors.
   - Iterate in block order until nothing changes. The result is the greatest
     fixed point; starting the non-entry blocks at ∅ would reject valid loops.
   - Within a block, a `load` of slot s is valid if s is in `in(b)` or is
     stored earlier in the block.
5. Each `const` is in range for its type (canonical form).
6. `param` appears only in the entry block, with an index and type matching
   `Params`. `ret` operands match `Results`. `main` and `Init` have neither.
7. A `call`'s callee is a function of the program; its argument types match
   the callee's `Params`; its type is none, the single result type, or the
   tuple of `Results`. `extract` follows the tuple-storage rule above.
8. Globals have unique names and valid types, and every `gload` and `gstore`
   names a global of the program.
9. Every `panic` kind is in the closed set.

**Interpreter.** Frames hold their slots and current block; values are kept
in canonical form. Increment 4.1 adds a step budget, for tests only, so a
lowering bug that loops fails instead of hanging.

Increment 4.2 makes `Run` report an exit status (0 for a normal return from
`main`), and adds IR calls under two requirements:
- **An interpreter-managed frame stack.** `Run` executes calls and returns
  by pushing and popping frames on an explicit stack (a slice of frames) in
  one loop, never by a Go call per IR call. Its Go stack use therefore does
  not grow with IR call depth. A depth limit alone cannot be justified as Go
  stack protection: the interpreter's Go stack use per IR call is unknown
  until it is written. Go's own stack overflow is a fatal error that cannot
  be recovered and would end the test binary, which is itself a gc-built
  program; gc-built programs limit a goroutine's stack to 1e9 bytes by
  default, as the gc output in E13 and E14 states. The frame stack is a
  **hard prerequisite**: the interpreter executes no IR `call`, recursive or
  not, until it exists. Its Go-stack safety rests on this design (no Go call
  per IR call), not on any test; the low-stack subprocess test in
  `ROADMAP.md` 4.2 is supporting evidence only.
- **A call-depth limit,** a fixed number of active frames, `main`'s
  included, defined as a constant in `internal/interp`. It gives overflow a
  defined result and bounds the frame stack's heap memory, which is at most
  the limit times the largest frame of the program (8 bytes per slot and per
  value). Its value is not chosen yet: increment 4.2 is not accepted until
  the value is fixed, recorded here with the heap bound it implies for the
  largest frame in the 4.2 tests, and the 4.2 interpreter tests pass at that
  value.
  **Value (proposed 2026-10-29, approved by the owner 2026-11-03):**
  `MaxDepth` = 100,000 frames. Each frame is a 104-byte entry of the frame
  stack (`unsafe.Sizeof` of the current `frame` struct: function and block
  pointers, a program counter, three slice headers, and the tuple map) plus
  8 bytes per parameter, slot, and value, each array rounded up to a Go
  allocation size class. The largest frames run at depth in the 4.2 tests
  are those of `r(n) = r(n+1) + 1` (1 parameter, no slot, 5 values):
  104 + 8 + 48 = 160 bytes, so about 16 MB for 100,000 frames, plus the
  frame stack's spare capacity from slice growth. This is a computed
  estimate for that frame configuration only, not a maximum for every
  program: a frame with more slots or values costs more. Measured
  separately (2026-11-01, memory profile of `TestStackOverflow`, three
  subtests): 172.8 MB of **cumulative** allocations in `interp.run`,
  counting every intermediate frame-stack array; this is total allocation,
  not memory in use at once. **Peak memory (RSS or live heap) has not been
  measured.** `TestStackOverflow` runs at this value: 100,000 frames return
  normally, 100,001 overflow.
  A `call` that would exceed the limit is not executed: the
  interpreter writes `fatal error: stack overflow` and a newline to stderr,
  after any output already written, and returns exit status 2, the native
  program's result (D-009, V-2).

The interpreter's limit counts frames and the native limit counts bytes, so
the two overflow at different depths. Overflowing programs are compared by
one rule, the same in `SEMANTICS.md` V-2 and `ROADMAP.md` Phase 4:

> The rule applies to test programs whose recursion never ends, so that the
> gc-built binary, the Aether-built executable, and the interpreter all
> overflow. The program prints nothing during its recursion. Let D be the
> text `runtime: goroutine stack exceeds`, which begins gc's stack-overflow
> diagnostic. Let P be the exact byte prefix of the gc-built binary's stderr
> before the first occurrence of D. P holds everything the program printed
> before the recursion and is compared exactly; it need not end in a newline,
> because `print` writes none. The gc-built binary's stderr must contain D.
> Its bytes from that occurrence on must begin with the stack-limit line: D,
> one space, one or more ASCII digits, the text `-byte limit`, and a newline.
> After the stack-limit line, the first newline-terminated line that begins
> with `fatal error: ` must exist and must be exactly
> `fatal error: stack overflow`. Beyond P and these checks, gc's stderr is
> not compared: the `runtime: sp=` line, the traceback, and any other lines
> are ignored. The stderr of the Aether-built executable and the stderr of the
> interpreter must each be exactly P followed by `fatal error: stack overflow`
> and one newline, with nothing after it. The gc-built binary, the
> Aether-built executable, and the interpreter must each write nothing to
> stdout and exit with status 2. If any of these checks fails, the test fails.
> A program that overflows in Aether but not under gc shows the V-2 depth
> difference and is not compared with gc by this rule.

The rule fits gc's actual output (E14): gc writes `println` output before
the overflow unbuffered, then its diagnostic, which starts with D. The rule
finds D anywhere rather than at a line start because a program that last
used `print` (4.4) leaves no newline before it. S2 programs print only
integers and `bool`, so P cannot contain D. The rule does not fix gc's limit
in the diagnostic (1e9 bytes in E14), only its form. The
test harness already captures each binary's complete stderr and exit status
(`gcRun` in `cmd/aether/interp_test.go`). `TestStackOverflowAgainstGc`
applies the rule, as `overflowPrefix`, to four programs natively and in the
interpreter (2026-10-29); `TestOverflowPrefix` checks that it rejects
malformed, unrelated, and incomplete gc output.

Increment 4.5 adds panics to the same exit-status result: a panic writes
`panic: runtime error: <message>` and a newline to stderr and exits 2.

**Stages.**

| Increment | IR parts introduced |
|---|---|
| **4.1** | `bool`; `eq`…`ge`, `not`; `jump`, `branch`; invariants 1–4; `println` of `bool`; the interpreter's step budget; runtime helper `aether.printbool` |
| 4.2 | `Params`, `Results`, `param`, single-result `call`, `ret v`; the interpreter's exit-status result and depth limit (stack overflow, exit 2); ABI-S0 (D-011) and the stack amendment (D-009) |
| 4.3 | `tuple`, `extract`, tuple storage |
| 4.4 | sized integer types, canonical-form rules, `conv`, bit operations, `println` of unsigned values (a new helper), `print` of every integer type and `bool` |
| 4.5 | `div`, `rem`, `shl`, `shr`, `panic K`, panic results (exit 2); a runtime panic helper with a stated stack bound |
| 4.6 | `Globals`, `gload`, `gstore`, `Init`; `_start` calls `main.init` |
| 4.7 | `switch` on integers, lowered to the above (no new IR) |

The **4.1 subset** is `bool` locals and constants, comparisons of `int` and
`bool`, `!`, `&&`, `||`, `if`/`else`, the three `for` forms, unlabeled
`break` and `continue`, and `println` of `int` and `bool`. It needs neither
D-011 nor the D-009 stack amendment.

**Alternatives considered.**
1. **SSA with φ-nodes now.** Deferred to Phase 5 (D-006): block-local values
   plus slots need no dominator tree and keep the slot-per-value backend.
2. **Signless types with signed and unsigned operations** (as in LLVM).
   Rejected: Go types carry signedness, and `println` formatting depends on
   it.
3. **Trapping `div`, `rem`, and shift operations** that panic inside the
   operation. Rejected: explicit checks keep every operation total and
   visible in the CFG, and Phase 5 can remove checks it proves unnecessary.
4. **Calls whose results go straight into slots.** Rejected: values stay
   values, and `tuple` plus `extract` is the established form (`go/ssa` uses
   it).
5. **Package initialization inlined into `main`.** Rejected: `main` can be
   called recursively.

**Consequences.**
- The verifier gains a dataflow analysis and a CFG reachability check.
- Lowering removes dead code and emits explicit panic checks.
- The runtime gains `aether.printbool` (4.1), later an unsigned printer and a
  panic helper, each with a stated stack bound (D-011).
- The roadmap's prerequisite moves: D-011 is required before 4.2, not 4.1.

**Evidence (E13).** `go/types` records `true`, `1 < 2`, `x < 4`, `!b`, and
`b && x > 0` passed to `println` as type `bool`, with constant values where
the expression is constant. gc prints `println(true, 3 < 2)` as
`true false`, wraps `int8` 127 + 1 to −128, gives `MinInt64 / −1 = MinInt64`
and `MinInt64 % −1 = 0`, and panics with `panic: runtime error: integer
divide by zero` and `panic: runtime error: negative shift amount` (exit 2).
No Phase 4 code has been written.

**Required tests.** Listed per increment in `ROADMAP.md` Phase 4.

**Revisit when.** Phase 5 introduces SSA (D-006); a construct in S2 cannot be
lowered to this form; or programs become multi-file, which would need a file
in every position.

---

## D-024: Strict left-to-right evaluation order

**Status:** Accepted (2026-11-03, owner decision on divergence V-4)

**Context.** The spec leaves unspecified the order of calls relative to
other operands (§Order of evaluation). Aether's lowering evaluates operands
strictly left to right. gc (go1.26.1, observed 2026-11-01) evaluates every
call of a statement first and the remaining operands after them, so a
global read before a call that assigns it, and a division or shift that
panics before a call, behave differently (`SEMANTICS.md` §Evaluation order,
V-4).

**Decision.**
- Lowering keeps evaluating operands strictly left to right, with side
  effects (calls, panics, loads of globals) in that order in the IR. `&&`
  and `||` short-circuit as the spec requires. Lowering is not changed to
  match gc.
- The order in the IR is a contract: no later pass, including every Phase 5
  optimization, may reorder a call, a panic check, or a global load or
  store relative to another.
- V-4 remains a documented divergence. Differential tests must not depend
  on it (`TESTING.md`).

**Alternatives.** Match gc's calls-first order. Rejected: that order is gc's
implementation behavior, not a spec guarantee, and could change between
gc versions; a fixed left-to-right order is simple to state and to check.

**Consequences.**
- Differential tests keep avoiding statements that combine a call with an
  operand the call can change or with a panicking operation.
- `TestGlobalReadOrder` pins the order without gc. Phase 5 passes must
  preserve it, checked by the existing suites at every optimization level.

**Revisit when.** The spec defines the order, or a later subset needs
gc-identical output for these statements.

---

## D-025: The SSA form of the IR: φ and the SSA-level invariants

**Status:** Accepted (2026-11-05, owner approval of the implemented
contract). The representation choices were directed by the owner on
2026-11-04. It extends D-021 and D-023 for functions in SSA form only.
Ordinary functions and their contract are unchanged. The experiment
context is D-006, accepted on 2026-11-05 when the experiment closed.

The owner's approval covers these points, all stated below:
- SSA functions share `internal/ir` with ordinary IR, told apart by
  `Func.SSA`.
- φ operands name explicit incoming CFG edges, `ir.Edge{From, Index}`,
  ordered by source block and then target index. Parallel edges remain
  supported.
- SSA is pruned, with no `undef`.
- Definitions are unique per function. Ordinary uses require the
  definition to dominate them; a φ operand requires dominance at its
  incoming edge.
- φs come first, are forbidden in the entry block, and cover every
  incoming edge exactly once.
- SSA functions have no slots, loads, or stores.
- An SSA function without φ is valid.

**Context.** The D-006 experiment promotes slots to SSA values. That needs
values that cross blocks, and φ to merge them where control flow joins.
Both change the IR contract (`ARCHITECTURE.md` §4).

**Decision.**
- **One package, two forms.** `ir.Func.SSA` marks a function as being in
  SSA form. A program may mix forms. The printer writes `ssa` after the
  function's signature. `Verify` applies the rules below to SSA
  functions, and every other rule to every function.
- **Edges.** An edge is a block and a target index of its terminator,
  `ir.Edge{From, Index}`, printed `bN.I`. Parallel edges can be represented:
  a `branch` may name the same block as both targets (the verifier does not
  forbid it, though no lowered corpus program contains one). Such a branch
  makes two distinct edges. A φ therefore takes one value **per incoming
  edge**, not per predecessor block.
- **`phi`.** `vN = phi T, bA.I: vX, bB.J: vY` produces the value given
  for the edge along which control entered its block. `Args[k]` is the
  value for `Edges[k]`. All φs of a block take their values together on
  entry, reading each operand as it was at the end of the edge's source
  block, before any of them is written. `phi` is not a terminator and has
  no other operands.
- **Pruned SSA, no `undef`.** The promotion pass (part 3) places a φ only
  where its slot is live. The ordinary form's definite-assignment rule
  (D-023: every load is preceded by a store on every path) then guarantees
  a value on every incoming edge, so the IR has no undefined value.

**Invariants of an SSA function.** `Verify` checks each of these, in
addition to the ordinary invariants (types, operand counts, terminators,
reachability, positions, calls, globals, and panics):
1. **No slots.** `Slots` is empty, and there are no `load` or `store`
   instructions.
2. **Single definition.** Value numbers are unique in the whole function
   (in ordinary functions, uniqueness within a block is what is checked),
   and no instruction appears twice.
3. **Dominance of uses.** Each operand of an instruction other than `phi`
   is an instruction of the same function. It must be defined either
   earlier in the same block or in a block that strictly dominates the
   use's block. A tuple (a multi-result `call`) is used only by `extract`,
   in the call's block.
4. **φ placement.** φs come before every other instruction of their
   block. The entry block has no φ.
5. **Incoming-edge completeness.** A φ's `Edges` are exactly the edges into
   its block from reachable blocks, each listed once. They are in canonical
   order: by source block ID, then by target index. An edge from a block
   that is not a predecessor, an index whose target is a different block, a
   repeated edge, and a missing edge are all errors. Matching only the set
   of predecessor blocks would not be enough when edges are parallel.
6. **Edge-wise availability.** The value for edge `bP.I` must be defined in
   a block that dominates `bP`, so it is available at the end of `bP` on
   every path. It may be a φ of the same block (for a loop), and it may be
   the φ itself.
7. **Type consistency.** A φ's type is `bool` or an integer type, and its
   number of values equals its number of edges. Every value has the φ's
   type.
8. **Entry rules.** No edge enters the entry block, so the entry has no
   predecessors, and `param` stays in the entry block.
9. Only `phi` has `Edges`, and a `phi` appears only in an SSA function.

An SSA function needs no φ. Values used across blocks by dominance alone
are valid. The interpreter and the backend execute them, because each keeps
one value per value number, or one cell per value, for the whole call
(`TestSSACrossBlockValues`).

If the CFG cannot be analyzed (a target that is not a block of the
function, or targets on a terminator other than `jump` or `branch`), those
errors are reported and the dominance checks (3, 5, 6, 8) are skipped.

**Execution (D-006 parts 3 and 4).** The interpreter executes φ as specified
above. The amd64 backend gives each φ a frame cell and makes the copies
for each edge as one parallel copy on that edge's path, with no change to
the CFG (D-006 part 4). Neither needed a contract change. Lowering produces
only ordinary functions, so SSA IR reaches either one only from tests.

**Alternatives considered.**
1. **φ operands matched to predecessor order.** Rejected by the owner: the
   meaning would depend on an order derived from the CFG, which a CFG edit
   silently changes.
2. **One operand per predecessor block, forbidding parallel edges in SSA.**
   It is sound, but it would make promotion rewrite the CFG. Explicit edges
   cost one index per operand.
3. **A second IR package for SSA.** Rejected by the owner: it would mean a
   second printer, verifier, and interpreter for a shared instruction set.
4. **Minimal SSA with `undef`.** Rejected by the owner: a new value with no
   defined meaning, which pruning makes unnecessary.

**Consequences.**
- Part 3 must produce φs in canonical edge order, and pruned.
- The rule that values are local to their block (D-023) now holds only in
  ordinary functions.
- `ARCHITECTURE.md` §4 invariant 8 states one operand per incoming edge.

**Evidence and tests.** `internal/ir/ssa_test.go`:
- valid fixtures: a diamond, a critical edge, a loop, nested loops with
  `continue`, a three-predecessor join with a `bool` φ, and parallel edges
- the exact printed form
- a negative test per invariant
- a check that a malformed CFG is reported without a crash
- a mutation sweep: every operand is replaced with every value of its type,
  and every φ edge is replaced, removed, or swapped. The verdicts are
  checked against dominance computed naively from its definition: 309
  mutants valid and 546 rejected, all as predicted.

`internal/amd64/ssa_test.go` (`TestSSACrossBlockValues`): hand-built SSA
functions with no φ, whose values (a parameter, a computed value, and call
results) are used in blocks their definitions dominate. Both arms of a
branch are taken. The interpreter and the native executable print the same
expected output.

Ordinary IR goldens and tests are unchanged.

**Revisit when.** Part 3 or part 4 shows a rule is missing or too strict,
or a later IR extension (memory, address-of) leaves some slots unpromotable.

---

## D-026: Register-allocation experiment RA-0

**Status:** Accepted (2026-11-06, owner approval of the plan, criteria, and
thresholds below; proposed the same day). The experiment is in progress.
The approval covers RA-0 as a test-only experiment. It does not let any
allocator reach built executables, which needs a new entry after the
results. Nothing in it changes built executables, the IR contract, or
ABI-S0 (D-011).

**Context.** The register-allocation baseline
(`benchmarks/2026-11-05-regalloc/REPORT.md`, measured under WSL2 at
`a3b64c7`) found:
- *Measured:* SSA promotion alone cut dynamic instructions by 12–35% and
  CPU time by 14–48% on nine S2 workloads.
- *Measured:* low register pressure. 98.6% of S2-suite functions have at
  most 12 values live at once (constants excluded), the largest has 16, and
  at most 5 values are live across any call.
- *Measured:* about half of dynamic instructions are compare/branch
  sequences, constants, and ABI-S0 call overhead, which allocation alone
  does not remove.
- *Inferred, not measured:* the gap between instruction and time ratios
  comes from store→load chains through stack cells. No hardware counters
  were available.

**Proposal.** A test-only experiment, like D-006, with no change to built
executables:
- Allocate directly on the SSA IR, with the assignment kept in
  `internal/amd64`. No machine IR.
- Greedy coloring in dominator-tree preorder (SSA-based coloring), with
  spill-everywhere for functions whose pressure exceeds the register count.
- 11 allocatable registers: `%rbx`, `%rsi`, `%rdi`, `%r8`–`%r15`. `%rax`,
  `%rcx`, and `%rdx` stay reserved scratch, so the existing division,
  shift, φ-cycle, and prologue sequences are unchanged.
- Values live across any call, and tuples, stay in cells.
- φs become parallel copies between locations.
- An independent allocation checker over the IR liveness and the assignment.

**Proposed acceptance criteria.** All of these, on the checked-in harness
(`BENCHMARKS.md`):
1. The S2 suite and the nine workloads give identical stderr and exit
   status for slot, SSA, RA-0, and the interpreter or gc oracle.
2. The checker passes on every function, also in `FuzzGenerated`, natively.
3. The assembly is deterministic.
4. Permanent tests detect planted bugs: interfering values sharing a
   register, a register value live across a call, a dropped edge copy, a
   wrong cycle break, and the wrong edge's copies.
5. The result is reported whatever it is.

**Proposed thresholds.** Expectations registered before the experiment:
- dynamic memory operations fall by at least 50% relative to SSA on b02,
  b03, b04, b07, and b09;
- CPU time (median of 15 pinned runs) improves by at least 10% over SSA on
  at least 5 of the 9 workloads, with non-overlapping min–max ranges.

Missing them is a recorded negative result. It would redirect Phase 5 work
to instruction selection and the calling convention, not to a more
sophisticated allocator.

**Alternatives.** Linear scan, Chaitin–Briggs coloring, and a separate
machine IR. The report (§5) compares them. Each is reconsidered with data if
the experiment shows spill cost, constraint handling, or the checker needs
them.

**Missing evidence.** Everything the experiment would produce. The model
estimate in the report (0.49–0.72× SSA's dynamic instructions for a full
allocator) is modeled, not measured, and RA-0 is expected to fall well short
of it, since it keeps the accumulator style.

**Experiment record.**
- Part 1 (2026-11-06): `internal/amd64/regalloc.go`: SSA value liveness,
  the allocation (candidates, spill-everywhere, coloring in dominator-tree
  preorder), and `checkAllocation`. The checker tracks register contents
  forward and shares no code with the allocation's liveness. Tests:
  hand-built functions (straight-line, loop, φ swap, calls, diamond, spill)
  and their expected locations; planted bad assignments; and a sweep that
  moves every allocated value to every other register (378 mutants
  accepted, 262 rejected), where the checker's verdict must match
  interference computed from liveness.
- Part 2 (2026-11-06): `amd64.EmitWith(prog, EmitOptions{Registers: true})`
  uses the allocation; `Emit`, which `aether build` uses, is unchanged.
  Results:
  - all 239 S2-suite programs built with registers give the interpreter's
    stderr and exit status (`TestNativeRASuite`);
  - the assembly is deterministic;
  - `FuzzGenerated` also emits with registers, which runs the checker, and
    runs the result natively; 60 s of fuzzing (17,560 executions) found
    nothing.
  - Static figures against SSA without registers: machine instructions
    176,641 → 173,586 (−1.7%, only coinciding φ copies disappear); frame
    bytes 332,928 → 89,472 (−73.1%).
  - The five planted bugs of criterion 4 were each caught by permanent
    tests: shared registers and register values across calls by the
    checker, and the dropped edge copy and wrong cycle break by the native
    tests in both packages. The wrong edge's copies were caught by the φ
    edge tests of `internal/amd64`, not by the S2 suite. The plants were
    temporary and are not part of the tests.
- Part 3 (2026-11-06): measurement with the harness's new `ra` variant,
  under WSL2 (`benchmarks/2026-11-06-ra0/REPORT.md`). All criteria and
  both thresholds are met:
  - dynamic memory operations against SSA fall by 98.4% (b02), 99.8%
    (b03), 50.2% (b04, narrowly: its hot loop needs 17 registers and
    spills), 88.5% (b07), and 92.1% (b09);
  - CPU time against SSA improves by 18–70% on all 9 workloads, with
    non-overlapping ranges (median ra/ssa 0.299–0.823);
  - dynamic instructions change by only 0–14%, since selection is
    unchanged. *Inferred, not measured:* memory dependency chains through
    cells were the dominant cost, as the baseline inferred.
  - Control: the slot and SSA measurements are byte-identical to the
    baseline's.

**Resolving experiment.** RA-0 itself, approved and completed 2026-11-06.
The owner decided from its results that RA-0 reaches built executables:
D-027.

---

## D-027: `aether build` promotes to SSA and allocates registers

**Status:** Accepted (2026-11-06, owner direction to ship RA-0 to
`aether build`, after the results of D-026).

**Context.** RA-0 met every criterion and threshold of D-026
(`benchmarks/2026-11-06-ra0/REPORT.md`). It allocates only SSA functions, so
shipping it also ships slot promotion (D-006), which until now ran only in
tests.

**Decision.**
- `aether build` compiles as before, then `emitProgram` (`cmd/aether/build.go`)
  promotes each function with `ir.Promote` and emits with
  `amd64.EmitWith(prog, EmitOptions{Registers: true})`, which checks every
  allocation with `checkAllocation`. A failure of either is an `internal`
  diagnostic, and no executable is produced.
- **Size limits.** A function stays slot-based if it has more than 10,000 IR
  instructions, or if blocks × slots exceeds 1,000,000. A function of more
  than 2,000 values after promotion gets no registers. Such a function is
  slower and otherwise correct. These paths are the ones the earlier suites
  tested.
- `amd64.Emit`, the slot-based and SSA paths, and the interpreter's
  unpromoted IR stay in place as test variants and oracles. The IR contract,
  ABI-S0, and the runtime interface do not change.
- There is no flag. `aether build` has one backend, and no way to ask for
  the slot-based one. Optimization flags remain a separate Phase 5 item.
  (Superseded by D-028, which adds `-O0`.)

**Why the limits exist.** The first attempt had none. Two runs of the test
suite ended with the session shutting down, and after the second the WSL2 VM
had restarted. Rerun under a 6 GB-per-process limit, `TestBuildLargeFrame` ran
out of memory in `EmitWith`: it builds a `println` of 1,100,000 constants, and
the allocator kept a set of live values per instruction, about 10^11 entries
for that function. That this caused the shutdowns is inferred; the kernel log
did not survive the restart. RA-0's own testing did not reach this, because its
largest function had 1,310 values. Promotion was not observed to fail; its limits are set from its
table sizes, not from a measured failure.

**Spilling changed.** Spill-everywhere restarted its scan after each spill,
which took 1 min 49 s on a function at the limit (1,000 parameters live at
once). It now makes one forward pass, 171 ms on the same function. On the
nine workloads, `summary.tsv`, `functions.tsv`, and `ops.tsv` stayed
byte-identical to the RA-0 data, so RA-0's dynamic counts and static sizes
describe what ships.

**Evidence.**
- `TestMilestone1`: `prog.s` is `emitProgram`'s output, and the independently
  rebuilt executable is identical.
- `TestBuildBackend` and `TestBuildBackendLimits`: the build uses
  `emitProgram`; no function of the S2 suite or the workloads reaches a limit
  (the largest has 1,310 values); a function over each limit builds and gives
  the right output.
- `go test ./...`, including the negative controls and the gc differential
  tests, passes through the shipped path, as does 60 s of `FuzzGenerated`
  (15,409 executions).
- Three workloads built by `aether build` are byte-identical to the harness's
  `ra` executables and print gc's output.
- Run times are the RA-0 session's. They were not measured again, since the
  counts and sizes did not change.

**Consequences.**
- Built executables change, and run faster on the workloads measured
  (`benchmarks/2026-11-06-ra0/REPORT.md`). Their output and exit status are
  expected to stay the same; the tests above check that on the programs they
  cover.
- Frames are smaller, so a deep recursion that overflowed the stack may now
  finish. Stack exhaustion stays a documented limit, not a guarantee of depth.
- A bug in promotion or allocation is now a miscompilation in built programs,
  with no flag to work around it. The checker catches allocations it can model.
  It does not read the emitted code, so emitter bugs depend on the native tests.
- The compiler does more work per function. Compile latency has not been
  measured (`BENCHMARKS.md`).
- Phase 5's acceptance criteria that need optimization levels (`-O0`/`-O1`
  cross-checks) are not addressed by this entry.

**Revisit when.** A real program hits a limit and its speed matters; compile
latency is measured and is a problem; or optimization flags arrive, which
should give a way to select the slot-based path.

---

## D-028: `aether build -O0` selects the slot-based backend

**Status:** Accepted (2026-11-06, owner direction). It supersedes D-027's "no
flag" clause and adds to the CLI of D-022. Exit codes do not change. Since
D-031 the default build's calling convention is ABI-R1; `-O0` is unchanged and
stays on ABI-S0.

**Context.** Since D-027, a bug in promotion or allocation is a miscompilation
in built programs, with no way to build around it. ROADMAP Phase 5 also lists
optimization flags and an optimization cross-check.

**Decision.**
- `aether build -O0` emits with `amd64.Emit` on the unpromoted program: every
  value in a stack cell, no SSA promotion, no registers, and no size limits to
  apply. This is the backend `aether build` used before D-027.
- The default stays as D-027 made it. There is **no `-O1` or other level**: a
  flag the compiler cannot honor differently is not added until a second
  optimization level exists. `-O1` is a usage error (exit 2).
- `aether check` has no such flag, since it does not generate code.

**Alternatives.** `-O0` and `-O1` together, which would name the default but
select nothing new. An environment variable, which would hide the choice from
the command line. Both were passed over for the smallest contract that gives
a way out.

**Evidence.**
- `TestBuildO0`: the executable is byte-identical to what `amd64.Emit` gives,
  differs from the default build's, behaves the same, and combines with `-x`.
- `TestO0CrossCheck`: all S2-suite programs, built through the build path with
  and without `-O0`, give the interpreter's stderr and exit status.
- `TestBuildUsage`: `-O1` and a misplaced `-O0` are usage errors.

**Consequences.**
- The slot-based path is now a supported user-visible path, so it must keep
  passing the suites. Removing or changing `-O0` is a CLI contract change.
- The flag does not make a program correct by itself. It gives a second build
  to compare against when a miscompilation is suspected.
- Phase 5's "every optimization level" criteria now cover two backends, the
  default and `-O0`. Later passes must say which of them they apply to.

**Revisit when.** A second optimization level arrives, which is when `-O1` and
the meaning of the default should be decided.

---

## D-029: Instruction selection for comparisons, branches, and constants

**Status:** Accepted (2026-11-06, owner direction to implement instruction
selection; milestone accepted the same day as the default, at `ca5dbe2`, with
one unresolved regression). It applies to the default build only. `-O0`, and
`amd64.Emit`, are unchanged byte for byte and `-O0` stays the unoptimized
fallback. The IR, ABI-S0, the runtime interface, and exit codes do not change.

**Context.** RA-0 left the accumulator sequences in place, and its report
named `cmp; jcc` and immediates as the gap to gc.

**Decision.** `EmitOptions.Select`, which `emitProgram` sets
(`internal/amd64/select.go`):
- A constant that fits a sign-extended 32-bit immediate, or a `conv` of one
  whose result fits, has no location. Each use reads `$c`. Other constants load
  by the shortest form into their own register.
- A comparison or `not` whose only use is its block's `branch`, with only such
  immediates between, produces no value. The branch tests it directly. Nothing
  moves past code, so no call, panic check, or global access is reordered
  (D-024).
- Forms with an immediate operand for arithmetic, bitwise operations, shifts,
  and division, stores of immediates, direct phi copies, and jump threading
  through empty blocks and fall-through layout.
- `checkSelection` verifies each selection independently, like
  `checkAllocation`. A failure is an `internal` diagnostic.

**Alternatives.** A rewrite to a machine IR, which is more general and a far
larger change. Moving comparisons to their branch across code, which needs
liveness changes for little gain on these workloads. Direct register forms for
register-register operations, which were left for a separate change.

Block alignment was tried and left out by owner decision: it is a separate
optimization, and no variant tried improved every workload (the report has the
times and sizes).

**Evidence.** `benchmarks/2026-11-06-isel/REPORT.md`, whose method is that of
`BENCHMARKS.md`; the tests are listed in `TESTING.md`. Measured against the same
build without selection (`ra`), under WSL2 on one CPU, with times repeated at
`ca5dbe2`:
- Dynamic instructions fell 21.0% to 73.3% on all nine workloads, and static
  instructions 20.0% to 55.8%. Across the S2 suite and the workloads, static
  instructions fell 32.0% and frame bytes 30.7%, and no function grew.
- Median CPU time fell 11% to 36% on six workloads (b02, b03, b04, b06, b07, b09).
- b01 and b05 did not change: their ranges overlap.
- b08_ackermann got 20% slower.
- The ratio to gc went from 1.20-3.14 to 1.01-3.14 (1.01-3.16 in the repeat).

**Consequences.**
- A bug in selection is a miscompilation in built programs, and `-O0` avoids it.
- The harness's `ra` variant no longer is what `aether build` produces; `isel`
  is.
- **Unresolved regression.** b08_ackermann runs 20% slower despite 36% fewer
  instructions and the same memory operations. Its time is sensitive to block
  alignment, but `ra` aligned the same way stays about 13% ahead, so alignment
  does not remove the difference. **The cause is not established**: branch density
  is a hypothesis, and no hardware counters are available here.

**Revisit when.** Hardware counters or another CPU can test the b08 hypotheses;
code alignment is taken up; or register-register forms are.

## D-030: Experiment ABI-R1, a register calling convention for internal calls

**Status:** Accepted (2026-11-06, owner approval of the scope and criteria below;
three criteria settled by the owner on 2026-11-07). Implemented in
`internal/amd64/abir1.go`; every criterion met (`benchmarks/2026-11-07-abir1/`),
and shipped as the default by D-031. This approval authorizes the experiment only.
**Shipping ABI-R1 as the default needs a new entry after the results.** D-011 stays
in force: ABI-S0 remains the convention of `aether build`, with and without `-O0`,
throughout the experiment.

**Context.** ABI-S0 passes arguments and results through stack memory. The
investigation (`benchmarks/2026-11-06-abi/REPORT.md`) modeled candidate conventions
by rewriting the shipped assembly (`cmd/aether/bench_abi_test.go`):
- *Measured on the model:* median CPU time across code offsets changes by -30% on
  b08, -20% on b05, -13% on b01, -9% on b06, and -5% on b07; b02, b03, b04, and b09
  do not change. The model matched the interpreter on all 239 S2 suite programs.
- *Measured:* code placement alone moves some workloads by up to 57%, so results at
  a single layout are not sufficient.
- These are results of a model, not of an implementation.

**Decision: the convention.** For calls between Aether-compiled functions, when an
emission option that is off by default is set:
- **Arguments.** Arguments 0-5 are in `%rdi`, `%rsi`, `%r8`, `%r9`, `%r10`, and
  `%r11`, in that order. Each is one canonical word (D-023). Argument 6 onward stays
  stack-based at its ABI-S0 position: `8i(%rsp)` in the caller, `16+8i(%rbp)` in the
  callee.
- **Results.** A function with exactly one result returns it in `%rax`. A function
  with two or more returns **all** of them at their ABI-S0 positions.
- **Registers.** Every register except `%rbp` and `%rsp` stays caller-saved, as in
  ABI-S0. No value lives in a register across a call.
- **Moves.** The moves at a call site and at entry are parallel copies, with `%rax` as
  the temporary. The stack check needs `%rax` free at entry, so `%rax` is never an
  argument register (D-011, "Revisit when"). `%rcx` and `%rdx` stay reserved scratch.
- **Frame.** The stack check's mechanism, the frame chain, and the epilogue do not
  change. Frame sizes may shrink: the outgoing area A = 8·max(P+R) counts only calls
  with more than six arguments or more than one result, because the others use no
  outgoing word. Those calls keep the whole area, unused words included.
- **Entry precondition.** Argument registers hold their values only at entry, so:
  the entry block has no predecessor; before the last `param` runs, only `param`s and
  stores to slots may have run; and such a store touches only `%rax` and memory.
  Lowering produces this shape today, but the IR contract does not require it (it
  requires only that `param` is in the entry block). The IR contract does not change.
  A violation is an `internal` error when the option is set, checked independently of
  emission.

**Unchanged.** The IR, the allocator, instruction selection, the runtime and its
helper ABI (`rt/*.s`), exit codes, the CLI, ABI-S0 itself, `-O0`, and the harness's
`slot`, `ssa`, `ra`, and `isel` variants. A build uses one convention throughout. The
option has no command-line flag.

**Out of scope.** These are excluded even if a criterion would be easier to meet with
them. Each needs its own decision:
- **frameless leaves**, and any other removal of the frame chain or the stack check;
- **callee-saved registers**, and any caller knowledge of what a callee clobbers;
- allocator hints or coalescing, tail calls, code alignment, instruction scheduling,
  and results in more than one register.

**Correctness criteria.** All must hold with the option set. The option does not reach
the build path, so tests set it through `amd64.EmitOptions` as emitted by the default
build's pipeline, not through `aether build`.
1. `gofmt`, `go vet`, and `go test ./...` pass, and 60 s of `FuzzGenerated`, with its
   native check also running the option, exits 0.
2. The S2 suite and the nine workloads match the interpreter and the recorded gc
   output, and `TestSelectDifferential`'s programs agree across gc, the interpreter,
   `-O0`, and the option. A new cross-check compares the option with ABI-S0 on the
   suite, since `TestO0CrossCheck` goes through the build path.
3. New native tests, with values both in registers and in cells: 0 to 8 arguments;
   every permutation of arguments among argument registers that forces a copy cycle;
   arguments as immediates, cells, and constants too large for an immediate; 1 to 3
   results; nested calls; mutual recursion; and D-024's order with panics in arguments.
4. Functions above each size limit (`TestBuildBackendLimits`: over the promotion limit
   and over the allocator's) build and run under the option.
5. The stack boundary tests are updated for ABI-R1's frame sizes and pass: entry at
   E = T, at E = T − 16, overflow with arguments in registers, and the helpers at the
   reserve's edge. The ABI-S0 tests stay as they are. The D-011 bound still holds as
   stated. Peak stack is no higher than the `isel` baseline on any workload (the `isel`
   rows of `benchmarks/2026-11-06-abi/data/abi_summary.tsv`).
6. An independent check verifies each entry and call-site copy, and the entry
   precondition, as `checkAllocation` does for allocations. A failure is an `internal`
   error.
7. New negative controls are each detected: swapped argument registers, a dropped
   cycle break, a stale `%rax` result, a seventh argument read from a register, a frame
   missing a needed outgoing area, and a `param` after a clobbering instruction.
8. With the option off, `-O0` output and the `slot`, `ssa`, `ra`, and `isel` assembly
   stay byte-identical. With it on, the assembly is deterministic.
9. With the option on, b03 and b04 stay byte-identical to `isel` if they avoid ABI-R1's
   call paths, meaning that no Aether function in the workload is called with, receives,
   or returns a value. The test establishes this from the emitted assembly instead of
   assuming it. Otherwise, the requirement for that workload is semantic equivalence:
   the same stderr and exit status as `isel` and the recorded gc output. *Verified
   2026-11-07 at 67e19d1:* both avoid these paths. Their only calls are `main.main`'s to
   runtime helpers, whose ABI does not change, and `_start`'s to `main.init` and
   `main.main`, which pass and return nothing. Byte-identity therefore applies today.

**Performance criteria.** Fixed before implementation, against `isel` at the same
commit, by the method of `BENCHMARKS.md`: pinned, round-robin, with a discarded
warm-up, at the 8 code offsets of `TestABITime`, with at least 7 runs per offset.
1. CPU time improves by at least 10% on each of b01, b05, and b08 (ratio at most
   0.900), and by at least 5% on b06 (ratio at most 0.950). The model gave 0.874,
   0.801, 0.696, and 0.913.
2. No workload's aggregate is more than 2% slower (ratio at most 1.020). The limit does
   not apply to individual offsets.
3. On every workload, dynamic instructions and memory operations are no higher than
   the `r1` row of `benchmarks/2026-11-06-abi/data/abi_summary.tsv`.

The ratios in 1 and 2 are of the median of the eight per-offset medians. Only these
aggregates decide: on the model, single offsets reach 1.042 on b05 and 1.064 on b09
while their aggregates are 0.801 and 1.001. Every per-offset measurement is reported,
and significant outliers are investigated. An offset is a significant outlier when its
ratio differs from the workload's aggregate by more than the measured noise band
(`BENCHMARKS.md`, Regressions). The report gives each one's cause, or records it as
unresolved with measurements and hypotheses kept apart. An outlier does not change the
aggregate verdict, but the results are not complete until it has been investigated.

**Outcome rules.**
- Missing any criterion means ABI-R1 does not ship. The results are reported whatever
  they are, including every regression.
- Meeting them all does not ship it either, and the owner decides on a new entry.
- If meeting a criterion would need anything out of scope, the experiment stops and
  returns to the owner.

**Alternatives.** Keeping ABI-S0 without the `%rax` hop gains at most 5.5%. Frameless
leaves and callee-saved registers gain more on some workloads, with the costs in the
report, and stay separate so that each can be judged alone. System V and Go's
ABIInternal were set aside by D-011 and not measured.

**Consequences.**
- While the experiment runs, tests and the harness cover a convention no built
  executable uses.
- The harness gains a variant for the implementation, separate from the model's `r1`,
  and `TestABITime` times it. Existing rows do not change.
- Shipping would change what D-011, D-028's description of the default, and V-2's
  remark on frame sizes say, which the new entry must address.
- Arguments in registers at entry would have to be preserved by a growable stack's
  growth path (Phase 10, undecided). Nothing lives in a register across a call, so
  D-010's stack-map options are not constrained further.

**Revisit when.** The results are in; or the entry precondition stops holding, for
example if lowering or a pass puts other code before a `param`.

---

## D-031: `aether build` uses ABI-R1; `-O0` keeps ABI-S0

**Status:** Accepted (2026-11-07, owner approval).

**Context.** Experiment ABI-R1 (D-030) met every correctness and performance
criterion. Its evidence is in `benchmarks/2026-11-07-abir1/`, which holds the
raw timings, summaries, and environment:
- *Measured:* median CPU time across eight code offsets against `isel`, 11 runs
  per offset: b01 0.881, b05 0.827, b06 0.916, b07 0.954, b08 0.716. The rest are
  0.985 to 1.003, against the 1.020 limit.
- *Measured:* dynamic instructions and memory operations equal the model's `r1`
  row on all nine workloads, and peak stack is no higher than `isel`'s on any.
- *Not established:* the cause of the per-offset outliers. Every one was
  reproduced by an independent rerun, and none moves an aggregate past a limit.
  At b08's offset 24, ABI-R1 is no faster than `isel`.

**Decision.**
- `aether build` emits with ABI-R1: `emitProgram` sets `amd64.EmitOptions.ABIR1`.
  The convention, its entry precondition, and its checker are as in D-030.
- `aether build -O0` is unchanged: `amd64.Emit`, slot-based, on ABI-S0 (D-011,
  D-028). A build uses one convention throughout.
- Nothing else changes: the IR, the allocator, instruction selection, the runtime
  and its helper ABI, exit codes, and the CLI. The stack check, the frame chain,
  and the bound of D-011 still hold. Only the frame sizes may shrink.
- What D-030 excluded stays excluded, each needing its own decision: frameless
  leaves, callee-saved registers, and the rest of D-030's list.

**Alternatives.** Keeping ABI-R1 behind the option, which leaves the measured gain
unused. Shipping it only with `-O1`, which D-028 rules out while no second level
exists.

**Consequences.**
- A bug in ABI-R1 is now a miscompilation in built programs. `-O0` builds around
  it, and `TestO0CrossCheck` compares the two conventions on the S2 suite.
- The harness's `isel` variant stays ABI-S0 with selection, the baseline of D-030.
  `abir1` is what `aether build` produces.
- The register-based successor that D-011's "Revisit when" anticipated exists
  for internal calls. Changes to it, such as callee-saved registers, need new
  entries.

**Revisit when.** A pass or lowering change breaks the entry precondition; a
growable stack (Phase 10) needs the argument registers preserved on its growth
path; or a later convention is proposed.

---

## D-032: Floating point in the IR and the runtime (Phase 6 increment 6.1)

**Status:** Accepted (2026-11-09, owner approval as proposed, with three
constraints: a well-defined `f32` representation, strict separation of float and
integer operations, and gc-compatible amd64 float-to-integer conversion).

**Context.** Phase 6 adds `float64` and `float32` (`ROADMAP.md` Phase 6), and
requires gc's print format. go1.26.1 prints a float with
`strconv.AppendFloat(v, 'g', -1, bitSize)`: the shortest decimal that rounds back,
computed with the Dragonbox algorithm (`internal/strconv/ftoadbox.go`). Measured
with gc-built binaries on 2026-11-09: `println(1e6, 0.1, 123456.0, 1e-5, -0.0)`
writes `1e+06 0.1 123456 1e-05 -0`, `float32(0.1)` writes `0.1`, and infinities and
NaN write `+Inf`, `-Inf`, and `NaN`.

**Decision.**
- **Values.** Types `f64` and `f32`. A float is one canonical word (D-023): an
  `f64` holds its IEEE 754 bits, an `f32` its 32 bits zero-extended. Constants
  hold those bits. ABI-S0, ABI-R1, slots, globals, and the register allocator move
  floats as words; no value lives in a vector register across instructions.
- **Operations** are distinct from the integer ones, so that no pass written for
  integers applies to a float by accident: `fadd`, `fsub`, `fmul`, `fdiv`, `fneg`
  (sign flip) with IEEE 754 round-to-nearest-even at the type's precision and no
  fused operations; `feq`, `fne`, `flt`, `fle`, `fgt`, `fge` (NaN unordered:
  only `fne` is true); `itof` (correctly rounded, from any integer type);
  `ftof` (`f64`↔`f32`); `ftoi`, truncating toward zero. Out-of-range `ftoi` is
  implementation-specific in Go; the IR defines it as gc does on amd64 (measured
  2026-11-09): `int8`, `int16`, `int32`, `uint8`, and `uint16` through a 32-bit
  `cvttsd2si`, `int64` and `uint32` through a 64-bit one, and `uint64` as gc's
  split at 2⁶³, each then reduced to the type.
- **Runtime.** `aether.printfloat64` and `aether.printfloat32` (`rt/float.s`) port
  go1.26.1's Dragonbox and `'g'` formatting to assembly, under the helper interface
  of `aether.printint`, using at most 120 bytes below `%rsp`. Their table of 128-bit
  powers of ten, `rt/pow10.s`, is generated by `TestPow10Table`.

**Alternatives.** Holding floats in vector registers, which needs a second
register class in the allocator and ABI-R1; it can follow as an optimization.
gc's pre-1.26 format (`+1.000000e+000`), which no longer matches gc. Compiling the
formatter from Go source with Aether, which needs arrays and a runtime built by
the compiler.

**Consequences.** Every float operation moves its operands into `%xmm0` and
`%xmm1` and back, costing two or three moves each. The formatter follows a
specific Go release; a later change to gc's format is a new divergence to record.

**Evidence.** `TestPrintFloat` prints 644,612 float64 and float32 values natively
(special values, every binary exponent, powers of two and of ten with their
neighbors, short decimals, and random bit patterns) and requires the exact
`strconv` output for each. Two planted bugs, in the `e == -77` tie rule and in the
parity test, each made it fail.

---

## D-033: String constants in the IR and the runtime (Phase 6 increment 6.2)

**Status:** Accepted (2026-11-10, owner approval).

**Context.** Phase 6 adds string constants: static data, `len`, indexing with
bounds-check panics, and printing (`ROADMAP.md` Phase 6). Concatenation, slicing,
pointers, and conversions are excluded. Measured with gc-built go1.26.1 binaries on
2026-11-09: `print` and `println` write a string's bytes exactly, NUL and invalid
UTF-8 included; an index out of range panics with `index out of range [3] with
length 3`, an unsigned index printed unsigned (`[9223372036854775808] with length
3`), and a negative signed index with no length (`index out of range [-1]`), exit
status 2.

**Decision.**
- **Values.** Lowering represents a Go string as two words: a `ptr`, the address of
  constant bytes, and an `i64` length. Variables, globals, parameters, and results
  of type `string` become two slots, globals, parameters, or results, so slots,
  phis, the allocator, ABI-S0, and ABI-R1 move strings as words and do not change.
  Every string value refers to constant data; nothing creates string bytes at run
  time.
- **Data.** `Program.Strings` holds the distinct, non-empty constants. `str k`
  produces the address of string k; the empty string is the `ptr` constant 0 with
  length 0, which is also the zero value. The backend emits each string's exact
  bytes, with no terminator, under a local `.rodata` label.
- **Operations.** `loadb p, i` reads the byte at offset i, an `i64`, as a `u8`; its
  precondition is 0 ≤ i < the length, which lowering checks first with an unsigned
  comparison, branching to `panic index, i, n`, a new run-time error whose operands
  are the original index, of any integer type, and the length. A `ptr` is used
  only by `loadb`, by `print` and `println` as an operand immediately followed by
  its `i64` length, and as a word that is stored, loaded, passed, and returned.
- **Runtime.** `aether.printstr` (address in `%rdi`, length in `%rsi`) and
  `aether.panicindex`/`aether.panicindexu` (signed or unsigned index in `%rdi`,
  length in `%rsi`), under the helper interface (`ARCHITECTURE.md` §Runtime
  integration boundary).

**Alternatives.** A two-word string type in the IR, which every pass, the allocator,
and both calling conventions would have to learn. A `print` instruction per
string, which splits `println` and changes the IR of every existing program.

**Consequences.** Comparison of strings is not part of this increment; it needs a
runtime comparison of bytes and stays `unsupported`. The interpreter holds a `ptr`
as the string's index plus 1.

**Evidence.** `TestNativeStrings` prints and indexes strings holding all 256 byte
values, a NUL, and multibyte and invalid UTF-8, through slots, globals, a call with
seven string arguments, and a returned string, in the interpreter, the slot-based
backend, and the default backend, with identical output. `TestPanicIndex` checks
the panic message at the signed and unsigned extremes natively and in the
interpreter.

---

## D-034: Arrays and structs in memory objects (Phase 6 increment 6.3)

**Status:** Accepted (2026-11-12, owner approval as proposed).

**Context.** Phase 6 adds arrays and structs with value semantics, copying, and
comparison, and requires layout tests against `types.Sizes` (`ROADMAP.md`
Phase 6). The string representation of D-033, a fixed number of words, cannot
hold an array indexed at run time, and an array of structs needs the structs'
real layout. Pointers, `&`, and slices are Phase 7.

**Decision.**
- **Memory objects.** A function has local memory objects (`Func.Mems`), one
  instance per call, in its frame, and the program global ones
  (`Program.Mems`), zero at startup. Each has a size and an alignment of 1, 2,
  4, or 8, at most 2³⁰ bytes. Lowering gives every array or struct variable,
  global, and temporary one, laid out by `types.SizesFor("gc", "amd64")`.
- **Operations.** `addr m` produces a `Ptr`, the address of m. `ldm.T p, i`
  loads a T at byte offset i, an `i64`, of the object at p, and `stm p, i, v`
  stores v there; a value takes `MemSize` bytes (1, 2, 4, or 8), little-endian,
  and `ldm` puts it in canonical form. Preconditions, which lowering
  guarantees: the access lies in the object, its offset is a multiple of its
  size, and an `ldm` reads only bytes written since the object came into being.
  There is no arithmetic on a `Ptr`, and no block copy: lowering emits copies,
  zeroing, and comparisons as typed `ldm`/`stm` sequences, unrolled for small
  aggregates and as IR loops for large arrays. Padding is never read.
- **Values.** In lowering, an array or struct value is the `Ptr` of a temporary
  object that holds it and that nothing else writes while it is in use. A
  parameter of such a type is a `Ptr` to a copy the caller made for the call;
  a result is written by the callee, before it returns, into an object the
  caller passes the address of as a hidden `Ptr` parameter after the others.
  So ABI-S0 and ABI-R1 still pass only words and do not change.
- **Passes.** `stm` is an effect; `ldm` is not, but no pass moves either
  (D-024). Promotion applies to slots only.
- **Interpreter.** A memory object is a handle above 2³², distinct from a string
  `Ptr`; each records which bytes were written, so a read of an unwritten byte,
  an access outside a live object, or a misaligned one is an error. The local
  objects in existence are bounded by 2³⁰ bytes, beyond which `addr` is a
  stack overflow, as on the native stack.

**Alternatives.** Flattening structs into words, as strings are, with only arrays
in memory: no IR change for small structs, but two representations once a
struct holds an array or an array holds structs. A block-copy operation or
runtime `memmove`: fewer instructions for large copies, but a new clobbering
instruction for the allocator and a precondition on overlap.

**Consequences.** Aggregates live in memory and are not promoted to registers, so
a field in a loop is loaded and stored each time; scalar replacement can follow
as an optimization. Passing an aggregate copies it once, at the call. String
comparison stays excluded (D-033), so comparing an aggregate that holds a
string is `unsupported`.

---

## D-035: Pointers and heap memory in the IR (Phase 7 increment 7.1)

**Status:** Accepted (2026-11-14, owner approval of its outline: an `alloc`
runtime helper, `padd` for interior pointers, `==` on pointers, explicit nil
checks).

**Context.** Phase 7 adds `&`, pointers, `new`, and heap allocation of
address-taken variables (`ROADMAP.md`), split by the owner into 7.1 (pointers
and the heap), 7.2 (slices), and 7.3 (string concatenation and conversions). A
pointer may address the inside of an object (`&a[i]`, `&s.f`), which D-034's
memory operations cannot express, and it may outlive the frame that created it.
Measured with gc-built go1.26.1 binaries on 2026-11-14: a nil dereference writes
`panic: runtime error: invalid memory address or nil pointer dereference`, then
a `[signal SIGSEGV …]` line with an address that varies, and exits 2.

**Decision.**
- **Values.** A Go pointer is one `Ptr` word: 0 for nil, or the address of a
  byte of a heap object (D-010), a global memory object, or a global variable
  made into one. `Ptr` gains `eq` and `ne`, true exactly when the addresses are
  equal.
- **Operations.** `alloc n` produces the `Ptr` of a new heap object of n bytes,
  an `i64`, all zero; it is an effect (a runtime call, never removed or moved).
  `padd p, i` produces p plus i bytes, an `i64`; precondition: the result lies
  in p's object or just past its end. `ldm` and `stm` accept any such pointer,
  with D-034's preconditions relative to the object it lies in.
- **Address-taken variables.** Lowering puts every local variable or parameter
  whose address is taken in a heap object allocated where it is declared (a
  parameter at entry), so no pointer ever addresses a frame; a global becomes a
  global memory object. Taking the address of a variable declared in a `for`
  statement's init, whose per-iteration copies Go 1.22 defines, is
  `unsupported` in 7.1.
- **Nil checks.** Lowering tests a pointer for nil before every access through
  it, branching to `panic nil`, a new run-time error that writes gc's message
  without the signal line. In an assignment, the check of a pointer on the left
  comes when it is assigned, as for index checks (D-034).
- **Runtime.** `aether.alloc` (size in `%rdi`, address returned in `%rax`, a new
  return register for helpers) and `aether.panicnil`, under the helper interface.
- **Interpreter.** A `Ptr` into an object is its object number times 2³¹ plus the
  offset, above every string `Ptr`; heap objects live for the whole run.

**Alternatives.** Escape analysis, which would keep non-escaping variables in
the frame; it can follow as an optimization. Fat pointers (object and offset as
two words), which every pass and both conventions would have to carry. Relying
on the hardware fault for nil, which needs a signal handler (D-011).

**Consequences.** Every `&` of a local variable costs a heap allocation that is
never freed. A pointer is never printed: gc prints its address, which varies,
so `print` of a pointer stays `unsupported`.

---

## D-036: Slices (Phase 7 increment 7.2)

**Status:** Accepted (2026-11-15, owner decision on the three open questions
of the proposal: Aether's own growth rule with divergence V-6, a `move`
operation through `aether.memmove`, and the scope below).

**Context.** Increment 7.2 adds slices, `make`, `append`, and `copy`
(`ROADMAP.md` Phase 7). Measured with gc-built go1.26.1 binaries
(`GOAMD64=v1`) on 2026-11-15:
- Bounds panics use the formats of `runtime/error.go`: `index out of range
  [x] with length y`; `slice bounds out of range` followed by `[:x] with
  length y`, `[:x] with capacity y`, `[x:y]`, `[::x] with length y`, `[::x]
  with capacity y`, `[:x:y]`, or `[x:y:]`; with a negative x, the same
  without y (`[-1::]`). For `s := make([]int, 3, 5)`: `s[4:]` gives `[4:3]`,
  `s[:6]` `[:6] with capacity 5`, `s[:6:7]` `[::7] with capacity 5`; for an
  array of length 4, `a[:6]` gives `[:6] with length 4`. All exit 2.
- `make([]int, -1)` and `make([]int, 1<<60)` panic with `makeslice: len out of
  range`, and `make([]int, 5, 3)` with `makeslice: cap out of range`.
- Capacities after `append` grows a slice, one element at a time from nil:
  for `[]int`, 4 8 16 32 64 128 256 512 848 1280 1792 2560 3408; for `[]byte`,
  32 64 128 256 512 896 1408 2048 3072; for a 24-byte struct, 1 2 4 8 … 512.
  `nextslicecap` in `runtime/slice.go` doubles below 256 and then adds
  (cap + 768)/4, but the results are then rounded to allocation size classes,
  and the first capacity of a small slice also depends on where gc allocates
  its backing store.
- `append` within the capacity reuses the array and beyond it copies (the spec
  defines both); `copy` between overlapping slices behaves as if through a
  temporary; `println` of a slice prints `[len/cap]` and an address that
  varies.

**Decision.**
- **Values.** A slice is three words: a `Ptr` to its first element, an `i64`
  length, and an `i64` capacity, as a string is two (D-033); nil is (0, 0, 0).
  In memory it is 24 bytes in that order, as `types.Sizes` lays it out.
  Slots, globals, parameters, results, and both calling conventions move it
  as words and do not change.
- **Backing arrays** are heap objects (`make`, slice literals, a growing
  `append`), or the memory of an array variable whose slicing counts as taking
  its address (D-035), so no slice addresses a frame. Slicing an array declared
  in a `for` statement's init is `unsupported`, as `&` of it is. A slice
  expression whose low bound is 0 keeps the `Ptr`; any other low bound is at
  most the capacity, so the slice's array exists and `padd` applies.
- **Operations.** `make([]T, n[, c])`, slice literals, `s[i]`, `s[i:j]` and
  `s[i:j:k]` of slices, addressable arrays, and pointers to arrays, `len` and
  `cap` (also of arrays and pointers to arrays), `append(s, x…)` and
  `append(s, t...)`, `copy(dst, src)` of slices, and `==`/`!=` with `nil`.
- **Moving bytes.** `move dst, src, n` copies n bytes, an `i64`, from the
  `Ptr` src to the `Ptr` dst as if through a temporary, so the ranges may
  overlap. It is an effect, a call of the runtime helper `aether.memmove`
  (dst in `%rdi`, src in `%rsi`, n in `%rdx`). Precondition: n is 0, or each
  range lies in one object and every byte of src's has been written. Every byte
  of a heap or global object is, so the interpreter's rule against reading
  unwritten bytes (D-034) holds for slices.
- **Growth.** When `append` needs a length beyond the capacity, the new
  capacity is the largest of the needed length, twice the old capacity, and 4,
  computed in the IR, which then allocates (`alloc`), moves the old elements,
  and stores the new ones. For an element type of size 0 it is the needed
  length. Capacities after growth therefore differ from gc's: divergence V-6.
  Differential tests never observe them, by `cap` or by aliasing after a
  growing `append`.
- **Checks.** Indices are checked as for arrays (`panic index`). A slice
  expression's bounds are checked in gc's order, the last against the
  capacity (an array's length for an array) first, each as an unsigned
  comparison, branching to `panic` of one of seven new run-time errors, one per
  gc format above, with operands x, of any integer type, and y, an `i64`.
  `make` checks, in gc's order, the length and then the capacity: each must be
  0 ≤ … and fit the heap (`HeapLimit`, D-010) at the element's size, and the
  length at most the capacity; failures are the run-time errors
  `makeslice: len out of range` and `makeslice: cap out of range`. A needed
  length that overflows `int` is `growslice: len out of range`, as for gc. A
  size gc would try to allocate but Aether's heap cannot hold is part of V-5.
- **Out of scope** (owner decision): slicing strings and `copy` from a string
  (`slice-expression`, `builtin`), `for range` (`for-range`), and conversions
  from slices to arrays or pointers to arrays (`conversion`). They stay
  `unsupported`. Printing a slice stays `unsupported` (`println-argument-type`).
- **Runtime.** `aether.memmove`, and `aether.panicbounds` (x in `%rdi`, y in
  `%rsi`, the format and x's signedness in `%rdx`), under the helper interface;
  the `makeslice` and `growslice` errors are fixed messages.

**Alternatives.** gc's `nextslicecap` and size classes, which would still not
match its first capacities, so V-6 would remain. Typed `ldm`/`stm` loops for
moves, which need an ordering of `Ptr`s for overlap. A slice as a pointer to a
heap header of three words, which makes every slice operation load through
memory and every slice value an allocation.

**Consequences.** Every `make`, literal, and growing `append` allocates and
nothing is freed (V-5). Programs that print a capacity after growth, or rely
on whether a growing `append` shares an array, behave differently from gc
(V-6).

---

## D-037: Strings made at run time (Phase 7 increment 7.3)

**Status:** Accepted (2026-11-16, owner decision on the scope and mechanism:
increment 7.3 also covers string comparison and the rune conversions, and
operations that loop are IR functions that lowering generates, not new
operations or runtime helpers).

**Context.** Increment 7.3 adds string concatenation and conversions
(`ROADMAP.md` Phase 7), and the string slicing and `append`/`copy` of a
string's bytes that D-036 left to it. Until now every string's bytes were a
program constant's (D-033), and the interpreter held a string's `Ptr` apart
from memory objects, as its string's index plus 1, so a `padd` or `move`
could not reach a string's bytes there, though natively both are plain
addresses. Measured with gc-built go1.26.1 binaries on 2026-11-16: `s[:5]`
of a 3-byte string panics with `slice bounds out of range [:5] with length
3`, and `s[4:2]` and `s[-1:]` with `[4:2]` and `[-1:]`; `cap([]byte("abc"))`
is 3, 8, or 32 depending on where gc puts the array, and 48 for 33 bytes;
in `println(string(b), copy(b, t))` gc converts `b` after the call.

**Decision.**
- **Values.** A string stays a `Ptr` and an `I64` length (D-033). Its bytes
  are a program string's or a heap object's, and are never written once the
  string exists. `loadb`, `ldm`, `padd`, `print`, and `move`'s source accept
  either; a program string is never a `stm` or `move` destination.
- **Interpreter.** Each program string is a read-only memory object, with
  every byte written, so a string `Ptr` is an object's `Ptr` (D-035) and the
  index-plus-1 form is gone; a store or move into one is an error.
- **Operations**, lowered with existing instructions and no branch:
  concatenation (`+`, `+=`, a chain flattened in lexical order) allocates
  the total length and moves each operand's bytes; `string(b)` of a `[]byte`
  and `[]byte(s)` allocate and move, the latter with a capacity equal to the
  length; `s[i:j]` checks its bounds as a slice expression of an array of
  the string's length, with gc's messages, and shares the bytes; `append(b,
  s...)` and `copy(b, s)` take a string where D-036 takes a slice.
- **Comparison and runes** (later in 7.3): operations that loop, such as
  comparing bytes or encoding and decoding UTF-8, are ordinary IR functions
  that lowering adds to the program when it uses them, so the interpreter,
  both backends, and both calling conventions run them unchanged.

**Alternatives.** New IR operations backed by runtime helpers in assembly
(`aether.concatstrings`, `aether.cmpstring`), as gc has: faster loops, but a
larger IR contract and runtime interface, and every algorithm written twice,
in assembly and in the interpreter. Keeping string `Ptr`s apart in the
interpreter: every memory operation would need a second case for them.

**Consequences.** Every concatenation and conversion allocates, never freed
(V-5); gc avoids some (a single non-empty operand, small results on the
stack). The capacity of `[]byte(s)` differs from gc's, part of V-6. A
`string(b)` read before a call in the same statement that changes `b`
follows D-024's order, which gc does not (V-4).

---

## D-038: Methods (Phase 8 increment 8.1)

**Status:** Accepted (2026-11-16, owner approval as proposed: Phase 8 begins
with methods as increment 8.1; a method is an ordinary IR function; method
values and method expressions stay unsupported). Amended 2026-11-17 at the
owner's request: lowering's generated functions are named `.streq` and so
on, not `aether.streq`, and methods of a type named `aether` are no longer
rejected.

**Context.** Phase 8 requires a design note for each of its items before
it is implemented (`ROADMAP.md`). Methods are the first: interfaces need
method sets, and method values need closures, so methods without either
come before both. The gate accepts defined types only of arrays and
structs (§Arrays and structs), so those are the receivers there can be.
Measured with gc-built go1.26.1 binaries on 2026-11-16: in `g.Get(f())`,
with a value receiver `g` that `f` assigns, gc copies `g` after calling
`f`, and in `p.Get(f())` with `p` nil, gc calls `f`, then panics.

**Decision.**
- **Scope.** Method declarations on the program's defined array and struct
  types, with value or pointer receivers, named, blank, or unnamed; calls
  `x.M(args)`, including methods promoted through embedded fields and
  embedded pointers, the implicit `&x` when `M` has a pointer receiver and
  `x` is addressable, and the implicit `*p` when `M` has a value receiver
  and `p` is a pointer. Method values
  (`x.M` not called, `method-value`) and method expressions (`T.M`,
  `method-expression`) are rejected: both are function values.
- **Mechanism, with no IR, runtime, or calling-convention change.** Each
  method is an ordinary IR function named `T.M`, whose first parameter is
  the receiver: for a value receiver, the Ptr of the caller's copy of the
  array or struct (D-034), and for a pointer receiver, the pointer. Its
  symbol is `main.T.M`, as gc's is. Go forbids `T` and `*T` from both having
  a method `M`, and a type sharing a name with a function, and no Go
  function name has a dot, so the name is unique. The IR functions that
  lowering generates (D-037) are named with a leading dot, `.streq` and so
  on, with symbols `main..streq`, as gc names its own generated symbols. A
  Go identifier is never empty, so no function `F` or method `T.M` has
  such a name, whatever the program names its types, `aether` included.
- **Calls.** The receiver is evaluated first, then the arguments, left to
  right (D-024). It follows the path of embedded fields to `M` as a
  selector does, with a nil check at each pointer it follows. At its end it
  takes the address of the variable or field reached, if `M` has a pointer
  receiver and that is not a pointer; such a variable is address-taken, so
  on the heap (D-035), and the gate rejects it as `&x` for a variable
  declared in a for statement's init. A pointer passed as a pointer
  receiver is not checked, since a method may be called on nil; one
  reached where `M` has a value receiver is checked, with gc's message,
  and the value it points to copied.

**Alternatives.** Name pointer-receiver methods `(*T).M`, as gc does: `T.M`
is already unique, and keeps every symbol a plain dotted name like those of
the other functions. Pass a value receiver's words rather than a
copy's Ptr: it would differ from how every other array or struct argument
is passed (D-034). Support method values now: they need a function value
with a bound receiver, which is the closure design of a later increment.

**Consequences.** Calls of methods cost what calls of functions do: no
dispatch exists until interfaces. A value receiver copied before a call
among the arguments that changes it, or checked for nil before such a
call, follows D-024's order, which gc does not (V-4,
`TestMethodReceiverOrder`). The implicit `&` puts a variable on the heap
for the rest of its life, as `&x` does (V-5).

## D-039: Func values (Phase 8 increment 8.2)

**Status:** Accepted (2026-11-17). The owner asked to proceed with the next
milestone, following its design-first rule, without an approval cycle;
this note is that design, and the owner's review is pending.

**Context.** Phase 8 lists "methods and method values". Method values and
method expressions are func values, and so are closures, which come next,
and an interface's methods will be called through code addresses too. The
IR had only direct calls of a named function.

**Decision.**
- **Scope.** Func types, not variadic, of supported parameter and result
  types, anywhere a type may appear: variables, parameters, results,
  fields, elements. Functions of the program as values; calls of any
  expression of func type; `nil`, and `==` and `!=` with `nil`; method
  values `x.M` and method expressions `T.M` and `(*T).M` of the program's
  methods. Function literals stay rejected (`function-literal`): closures
  are the next increment. `print` and `println` of a func value stay
  rejected: gc prints an address.
- **Representation.** A func value is one Ptr: 0 for nil, or the address of
  a closure object whose first word is a code address. The code takes the
  closure's Ptr as its first parameter, the context, then the words of the
  Go parameters as a direct call passes them (D-034). This is gc's layout,
  and closures will store their captured variables after the code address.
- **IR.** Two operations. `FuncAddr` produces the code address of a function
  of the program, other than Init, as a Ptr. `CallInd` calls the code at the
  address in its first operand with the rest, typed by a signature it
  carries (`Sig`), and produces its results as `Call` does: one value, or a
  Tuple read with `Extract`. A code address is only stored, loaded, and
  called: `LdM` and `StM` never read through one. The interpreter gives each
  function a read-only object of no bytes as its address and refuses a call
  of anything else, or with another signature.
- **Backend, with no calling-convention change.** `FuncAddr` is a `leaq` of
  the function's symbol. A `CallInd` passes its arguments exactly as `Call`
  does under ABI-S0 and ABI-R1, the context as argument 0, and calls through
  `%rcx`, one of the reserved scratch registers (D-011, D-030). Under ABI-R1
  the code address goes to `%rcx` before the argument moves, which never
  write it, and `checkR1` verifies it is there at the call.
- **Wrappers.** No Go function takes a context, so lowering generates the
  code that a func value calls, named with a leading dot like its other
  generated functions:
  - `.f.F` calls the function `F`. Its closure, holding only the code
    address, is the global memory object `.v.f.F`, which Init writes before
    any initializer runs. Every value of `F` is that one Ptr, so making one
    allocates nothing.
  - `.m.T.M` and `.p.T.M`, for `T.M` and `(*T).M`, take the receiver as
    their first Go parameter and select `M` on it as a call `x.M()` does,
    with the same nil checks. Their closures are static too.
  - `.b.D.M`, for a method value of `M` declared on `D`. Evaluating `x.M`
    selects the receiver as a call does, then allocates a closure holding
    the code address and the receiver: a copy of the value, or the pointer.
    Each call copies a value receiver again before calling `M`, which may
    change its copy.
- **Order.** A call of a func value evaluates the function value, then the
  arguments, left to right (D-024), then panics with gc's nil dereference
  message if the func value is nil, as gc's load of the code address
  faults. A method value with a value receiver, through a nil pointer,
  panics when it is evaluated, as gc's does.

**Alternatives considered.** Represent a func value by its code address
alone: it cannot carry a receiver or captured variables, so closures would
need a second representation. Pass the context in a dedicated register as
gc does (`%rdx`): it changes the convention of every function that can be
called through a func value, where an ordinary first parameter changes
none. Allocate a closure each time a function is used as a value: it would
use heap that is never freed (V-5) in a loop.

**Consequences.** A call through a func value costs a wrapper call more
than a direct call. A method value with a value receiver allocates its
receiver's size plus 8 bytes, never freed (V-5). The method expression
`(*T).M` of a value method, called with nil, panics with the nil
dereference message, where gc's wrapper panics with
`value method main.T.M called using nil *T pointer` (V-7).

## D-040: Closures (Phase 8 increment 8.3)

**Status:** Accepted (2026-11-18). The owner asked to proceed with the next
milestone, following its design-first rule, without an approval cycle;
this note is that design, and the owner's review is pending.

**Context.** D-039 gave func values the representation closures need: a
Ptr to an object whose first word is a code address, called with the
object as its first argument. Function literals were still rejected.

**Decision.**
- **Scope.** Function literals of supported func types, without named
  results, anywhere an expression may be: their bodies follow the rules of
  a function's, and they may use and assign the variables of the functions
  around them, at any depth of nesting. A variable declared in a for
  statement's init cannot be captured (`loop-variable-address`): Go 1.22
  gives each iteration its own copy, as for its address (D-035).
- **Functions.** Each literal is the generated function `.litN`, numbered
  in source order across the file, whose first parameter is its closure;
  its other parameters and results are a function's.
- **Captures by reference.** The variables a literal captures are the
  local variables it, or a literal in it, uses that are declared outside
  it. Each is address-taken, so it lives in a heap object from its
  declaration (D-035), and the closure holds the object's Ptr, one word
  each after the code address, in order of first use. The literal reads
  them from its closure at entry into slots, as a function keeps its own
  variables on the heap, so every closure and the function around them
  share each variable. A literal nested in another captures, through it,
  what it uses from further out.
- **Allocation.** Making a closure allocates `8 + 8n` bytes for `n`
  captured variables; a literal that captures nothing has a static
  closure, as a function does (D-039), and allocates nothing.
- **Order.** Init writes every static closure first, after all functions,
  wrappers, and literals are lowered, since a literal lowered last may need
  one.
- **No IR, runtime, or calling-convention change.**

**Alternatives considered.** Copy a captured variable into the closure
when nothing assigns it after capture, as gc does: it saves a heap object
but needs an assignment analysis, and the observable behavior is the same.
Support capturing a for statement's init variable by giving each
iteration a new heap object before the post statement: it is the right
semantics, but it changes `&x` of such a variable too, and is a separate
increment.

**Consequences.** Every captured variable is on the heap, never freed
(V-5), and each closure made allocates. A literal's body is lowered after
every function, so the IR lists literals after the functions, in the order
they were reached.

## D-041: Interfaces, type assertions, and type switches (Phase 8 increment 8.4)

**Status:** Accepted (2026-11-18). The owner asked to proceed with the next
milestone, following its design-first rule, without an approval cycle;
this note is that design, and the owner's review is pending.

**Context.** Phase 8 lists "interfaces and type assertions/switches".
Func values (D-039) gave the IR calls through code addresses; the methods
of an interface's dynamic type are called that way. The whole program is
one file, so every type converted to an interface, and every interface, is
known when lowering ends.

**Decision.**
- **Scope.** Interface types of methods with supported signatures, declared
  or literal, embedding others, `any`, and `error`; conversions to them;
  method calls, method values, and method expressions; `==` and `!=`; type
  assertions, single and comma-ok; type switches. Rejected: interfaces
  embedded in structs (their methods would be promoted through a field),
  switch statements on interfaces or with interface case values, `print` of
  an interface, and constraint interfaces.
- **Representation.** An interface value is two Ptr words, `tab` and `data`,
  both 0 for nil, as gc's. `data` is a pointer type's value itself, and
  otherwise the Ptr of a heap copy that is never written. `tab` is, for an
  empty interface, the address of the dynamic type's descriptor `.tN` (its
  name as gc writes it, and the code address of its equality function `.eqN`,
  or 0 if not comparable), and for a non-empty interface `I`, of the itab
  `.itN` of the type and `I`: the descriptor's address, then a wrapper's
  code address for each of `I`'s methods in `I`'s order. Init writes all of
  them. Identical interface types share their itabs, so two values of one
  interface type have the same dynamic type exactly when their tabs are
  equal.
- **Method calls** load the code from the itab and call it with `CallInd`
  (D-039), passing the itab as the closure and `data` first. The wrapper
  `.iN.M` selects `M` on the value as a call does, through embedded fields;
  for a value it copies the heap value first, since a method may change its
  receiver.
- **Dynamic itabs.** A conversion between interfaces, and an assertion to an
  interface `J`, call `.findK` (generated after every other function, when
  every descriptor is known), which compares the descriptor with those of
  the types implementing `J` and returns their itab, or 0; `.missK` returns
  the first method by name that a type lacks, for gc's message.
- **Panics.** A new run-time error, `PanicMsg`, carries a message made at
  run time, a string, which the runtime helper `aether.panicmsg` writes
  after `panic: ` with no `runtime error: ` of its own. It extends D-023's
  closed set of panics. Failed assertions and comparisons of uncomparable
  values use it, with gc's text and type names.
- **Order.** As gc: in `i.M(args)`, the interface, then the arguments, then
  the nil check; a method value checks at once. Comparisons evaluate both
  operands left to right (D-024).

**Alternatives considered.** Keep one representation for empty and
non-empty interfaces, a descriptor in both: every call would search for its
method. Build itabs at run time, as gc does: it needs a runtime type
system, where the whole program's types are known when lowering ends. Box
every value, pointers too: a pointer method would need a wrapper, and a
nil pointer in an interface could not be told apart from what it points to.

**Consequences.** Converting a non-pointer value to an interface allocates
its size, never freed (V-5). An assertion to, or conversion between,
non-empty interfaces costs a linear search over the program's types that
implement the target. A panic's message names types as gc's run time does
(`TestGcName` checks against reflect's names).

## D-042: Maps (Phase 8 increment 8.5)

**Status:** Accepted (2026-11-18). The owner asked to proceed with the next
milestone, following its design-first rule, without an approval cycle;
this note is that design, and the owner's review is pending.

**Context.** Phase 8 lists "maps (including the randomized-iteration-order
policy)". The IR has heap objects, moves, indirect calls, and type
descriptors (D-035, D-036, D-039, D-041); D-037 settled that operations
which loop are IR functions that lowering generates, not runtime helpers.
Measured with gc-built go1.26.1 binaries on 2026-11-18:
- Reading or deleting from a nil map is allowed; assigning to an entry of
  one panics with `panic: assignment to entry in nil map`, after the right
  side is evaluated.
- A key of interface type whose dynamic type is not comparable panics when
  the map is hashed: `panic: runtime error: hash of unhashable type []int`
  for an assignment, and for a read or delete on a map with entries; on a
  nil or empty map, a read or delete panics instead with `panic: hash of
  unhashable type: []int` (gc's `mapKeyError`). Blank fields of a key are
  skipped. All exit 2.
- Assigning to an existing key overwrites the stored key: after
  `m[0.0] = 1; m[-0.0] = 2`, the one key is `-0`. A NaN key is never
  found, so every assignment of one adds an entry, which `delete` cannot
  remove and `clear` does.
- `make(map[K]V, n)` with a negative or huge n not constant does not
  panic: the size is only a hint.
- Iteration order differs from run to run.

**Decision.**
- **Scope.** Map types whose key and element types are supported, the key
  comparable; `make`, with an optional size hint, which is evaluated and
  otherwise ignored; map literals, keys and elements in source order;
  `m[k]`, `v, ok := m[k]` (and `=` and `var` forms); `m[k]` as an
  assignment target, with `op=`, `++`, and `--`; `delete`, `len`, `clear`
  of a map; `==` and `!=` with `nil`; maps as values anywhere a type may
  appear, interfaces included. Increment 8.5b adds `for range` over maps,
  in every form of the range clause, with `_` accepted for the key or
  element there (and still rejected elsewhere).
  `print` of a map stays rejected: gc prints an address.
- **Representation.** A map value is one Ptr: 0 for nil, or a 56-byte heap
  header: `count`, the Ptr of the entry array, `used`, `cap`, the Ptr of the
  index, its `mask`, and `clears`, the number of `clear` calls. The entry
  array is a heap object whose first word is written only when it is
  replaced, then 8-byte-aligned entries of `hash`, `live`, the key, and the
  element, appended in order of insertion. The index is a power of two of
  I64 slots, at least twice `cap`, each 0 or an entry's position plus 1,
  probed linearly from the hash. Deleting clears `live` and leaves the slot,
  which probing passes over. When `used` reaches `cap`, the live entries
  move, in order, to new arrays of capacity max(8, 2·count); the old array
  keeps its final `used` in its first word. `make` allocates only the header.
- **Functions.** Lowering generates, for each map type `N`, the IR
  functions `.mapaccessN`, `.mapassignN`, and `.mapdeleteN`, which take the
  map and the key's words (D-034) and return the Ptr of the entry's
  element, inserting a zeroed one for an assignment; a missing key gives
  the Ptr of the global zero object `.mzero`, as large as the largest
  element. Shared ones are `.mapgrow`, `.mapclear`, and `.maplen`. For each
  hashed type, `.hashN(ctx, p, form)` hashes the value at p leaf by leaf,
  as `==` compares it: blank fields skipped, a float's bits with -0 as +0,
  a string's bytes, an interface through its dynamic type. A type
  descriptor (D-041) grows a fourth word, the code address of its type's
  hash function, or 0 if the type is not comparable, written by Init only
  in a program that hashes an interface; 0 there panics with one of gc's
  two messages, chosen by form.
- **Order** (D-024). `m[k]` evaluates m, then k, then reads. An assignment
  evaluates m and k with the other targets' operands, then the right side,
  then calls `.mapassignN` and stores, as one deferred check of the target
  (D-034), so nothing runs between the call and the store and its Ptr is
  never held across user code. `m[k] op= y` evaluates y, then calls
  `.mapassignN`, then reads, computes, and stores. An element of array or
  struct type read in place is copied first.
- **Iteration (8.5b).** Aether does not randomize: a range visits entries
  in the order of the entry array, which is insertion order with deleted
  entries removed, every run the same, as the specification allows. A
  program depending on the order behaves differently from gc's, whose
  order varies (divergence V-8). The iterator keeps the entry array it
  started on, its position, and `clears`. While that array is the map's,
  it yields each live entry it reaches, with its current element; once the
  map has grown, it looks each key up in the map, skipping those deleted
  and yielding the map's current entry, and, while no `clear` has run,
  yields a key not equal to itself (NaN) as it stands, as gc does.
  Entries added during the range may or may not be visited; each entry is
  visited at most once.
- **Panics.** `assignment to entry in nil map` and both unhashable messages
  are `PanicMsg` (D-041), with gc's text: no new run-time error.
- **No IR, runtime, or calling-convention change.**

**Alternatives considered.** Runtime helpers in assembly, as gc's: every
algorithm written twice, in assembly and in the interpreter (rejected by
D-037's reasoning). One set of functions for all map types, driven by a
descriptor of sizes and code addresses: fewer IR functions, but every
key comparison an indirect call and every key copy a `move`. gc's
buckets or Swiss tables, with in-place growth: faster, but iteration
during growth needs gc's bookkeeping, where an append-only entry array
makes a range's order and its rules for deletion simple. Randomized
iteration, as gc does, to keep programs from depending on the order: it
needs a source of randomness in the runtime and makes the interpreter's
and native runs differ.

**Consequences.** Every growth allocates new arrays and leaks the old ones
(V-5), as do the entries of deleted keys until the next growth. Hashing
costs a call per operation and a loop per string key. Every program with
interfaces has 32-byte descriptors. Range order is insertion order (V-8);
differential tests never depend on it.

## D-043: Defer, panic, and recover (Phase 8 increment 8.6)

**Status:** Accepted (2026-11-19). The owner asked to proceed with the next
milestone, following its design-first rule; this note is that design, and
the owner's review is pending.

**Context.** Phase 8 lists "`defer`, `panic(v)`, `recover`", with panic
values printed as gc does or a documented divergence. Today every panic is
the terminator `Panic`, which ends the program in the runtime. Measured
with gc-built go1.26.1 binaries on 2026-11-19:
- Deferred calls run last in, first out, when the function returns and
  when a panic passes through it; the function value and arguments are
  evaluated at the `defer` statement. `defer i.M()` with a nil interface
  panics at the statement; `defer f()` with a nil func value panics when
  the call runs. Run-time errors run deferred calls like `panic`.
- After the deferred calls of every frame have run, gc writes the panics
  oldest first, `panic: ` and the value, later ones after a tab:
  `panic: first\n\tpanic: second`. A value whose type has `Error() string`
  or `String() string` is replaced by the method's result first, before
  anything is written. Unnamed basic types print as `print` does (floats
  short, `1.5`); named ones as `main.E(3)`, strings `main.S("x")`; other
  types `(T) ` and the data word in hex (`(*int) 0x0`). A string's newlines
  are followed by a tab. `panic(nil)` panics with `panic called with nil
  argument`. Exit status 2.
- A recovered panic that is still listed is marked ` [recovered]`; a
  recovered panic raised again with the same value (both words equal) is
  written once, marked ` [recovered, repanicked]`.

**Decision.**
- **Increments.** 8.6a: `defer` and `panic`; `recover` stays rejected.
  8.6b: `recover`, with run-time errors recovered as `error` values of
  gc's dynamic types and messages, and the `[recovered]` marks. Named
  results, which a deferred function may set, are their own increment
  after 8.6b, with a note of their own if they change this design.
- **Scope of 8.6a.** `defer` of a call of a function, method, func value,
  function literal, or interface method, or of `print` or `println`,
  arguments as for the call (including `f(g())`); other builtins (`panic`,
  `recover`, and the rest) stay rejected after `defer`. `panic(v)` with an
  operand of any supported type, converted to `any`.
- **Unwinding without runtime support.** A program *unwinds* if it has a
  `defer` statement. The panic state is two globals: `.panics`, the Ptr of
  the newest panic record (a heap object: the link, `tab` and `data`, a
  kind, and a run-time error's operands), and `.unwinding`, a Bool, true
  while a panic is passing through frames. In an unwinding program a
  panic, and every run-time error, calls `.raise`, which pushes a record
  and sets `.unwinding`, then goes to the function's exit; and after every
  call of a function that may raise (the transitive closure of raising,
  with every indirect call counted), lowering inserts a check of
  `.unwinding` that goes to the exit. These checks are added by a pass over
  the IR once lowering ends, which splits the block after each call and
  carries the values used across the split in slots.
- **Defer.** A `defer` statement evaluates the function value (a method's
  receiver included, as a method value: D-039) and the arguments, copies
  them into a heap record with the code address of a function `.deferN`
  generated for the statement, and pushes it on the function's list, a
  slot that starts at 0. `.deferN` loads them and makes the call (the nil
  check of a func value happens there).
- **Exit.** In a function with a `defer` statement, every return stores
  its results in slots, zeroed at entry, and goes to the exit, which pops
  and calls each record with `.unwinding` cleared during the call; after
  it, `.unwinding` is set if it was set before or the call raised. Then
  the function returns its results, or, if unwinding, zeros, which its
  caller never reads. A function without `defer` statements exits on a
  panic by returning zeros. main's and Init's exit, if unwinding, call
  `.printpanics` and end with a new run-time error, `PanicExit`, which
  writes nothing and exits with status 2. In a program that does not
  unwind, `panic(v)` pushes its record, calls `.printpanics`, and ends with
  `PanicExit` at once; run-time errors stay `Panic` terminators.
- **Printing.** `.printpanics`, generated, follows gc's `printpanics`:
  first each value whose dynamic type has `Error() string` or `String()
  string` (as a method set) is replaced by the method's result, then the
  records are written oldest first as listed above. The value's form is
  chosen by comparing `tab` with each descriptor (D-041) of the program; a
  run-time error writes its message as its `Panic` does.
- **Recover (8.6b, detailed 2026-11-19 before its code).** Measured with
  gc: `recover` returns non-nil only in the function a deferred call
  invokes directly, while a panic runs it, once per panic; a recovered
  run-time error is an `error` with `RuntimeError()`, of dynamic type
  `runtime.boundsError` (index and slice bounds), `runtime.errorString`
  (the other run-time errors, `comparing uncomparable`, and `hash of
  unhashable type T`), `runtime.plainError` (`assignment to entry in nil
  map`), `maps.unhashableTypeError` (`hash of unhashable type: T`),
  `*runtime.TypeAssertionError` (`interface conversion: …`), or
  `*runtime.PanicNilError` (`panic(nil)`), whose `Error()` is the message
  gc writes. Aether declares these six types itself, the four non-pointer
  ones over a string and the two others over a struct of one string, each
  holding the whole message, with methods `Error` and `RuntimeError`
  generated as IR, so D-041's descriptors, itabs, assertions, and
  equality apply to them unchanged. In a program that calls `recover`:
  - A global `.rframe` is set by the exit loop while it runs a deferred
    call for a panic, and every function of the program's source copies it
    at entry and clears it; `recover()` calls `.gorecover` with that copy.
    Generated wrappers do not clear it, so it reaches the deferred function
    through them.
  - `.gorecover` returns nil unless the copy is set and the newest panic is
    not recovered; otherwise it marks the panic recovered, makes its value
    (a run-time error's message, integers formatted by a generated `.itoa`)
    and returns it.
  - A function with a defer statement also keeps, at entry, the newest
    panic then, and zeroes its array and struct results. When a deferred
    call it ran for a panic returns with the newest panic recovered, the
    panics raised since entry are dropped and the function continues as
    if returning normally, with the results its return stored, or zero.
  - The panics are written with gc's ` [recovered]` and ` [recovered,
    repanicked]` marks, a repanicked value (both words equal to the one
    before it) written once.
- **IR change.** The run-time error `PanicExit`, with no args, extends
  D-023's closed set; the runtime helper `aether.panicexit` exits with
  status 2. Nothing else in the IR, runtime, or calling convention changes.

**Alternatives considered.** Unwinding in the runtime (a jump to the
nearest frame with deferred calls, as `setjmp`): no check after calls, but
the runtime and the interpreter would each need it, and under ABI-R1 every
callee-saved register would have to be restored. Checks after calls in
every program: a cost for programs that cannot observe it. Deferred records
in the frame: a `defer` in a loop needs a variable number of them.

**Consequences.** In a program with `defer`, a call of a function that may
raise costs a load and a branch. Records are never freed (V-5). Types
printed as `(T) ` and an address print Aether's address, which differs from
gc's except for nil (V-9). If an `Error` or `String` method panics while
the panics are printed, gc ends with `panic while printing panic value`;
Aether writes the panics with that value empty (V-9). The goroutine
traceback is not written (V-3); the panic comparison rule extends Q over
the lines after the first panic line that begin with a tab.

---

## D-044: Named results (Phase 8 increment 8.7)

**Status:** Accepted (2026-11-20). D-043 made named results their own
increment after 8.6b; the owner asked to proceed with it under the
design-first rule. This note is that design, written before its code, and
the owner's review is pending.

**Context.** A result parameter with a name is a variable of the function,
zero at entry (spec §Function declarations, §Return statements), which a
deferred call may read and set after a `return` stored it and before the
caller sees it; it is the only way a function that recovers can return
something other than zero. Measured with gc-built go1.26.1 binaries on
2026-11-20: `func f() (r int) { defer func() { r *= 2 }(); return 21 }`
returns 42; a deferred call that recovers and sets `err` and `q` makes the
function return them; a struct result's field set by a deferred call is
seen by the caller; a bare `return` returns the variables' values, a blank
result `_` returning zero; `return b, a` with named `a, b` returns them
swapped; and a function that recovers returns the values its named results
held when it panicked.

**Decision.**
- **Scope.** Named results of function declarations, methods, and function
  literals, of every supported type, `_` included; bare `return` in such a
  function. No IR, runtime, or calling-convention change: the IR function
  keeps the signature it would have with unnamed results.
- **Variables.** At entry, after the parameters are read, each named
  result is declared as a local variable is (D-034, D-035, D-040): slots,
  a frame object for an array or struct, or a heap object if its address
  is taken or a function literal captures it; and is set to zero.
- **Return without defer.** `return e1, …` returns its values as it does
  with unnamed results: nothing can observe the variables afterwards. A
  bare `return` returns the variables' values, an array or struct result
  copied into the caller's object (D-034).
- **Return with defer.** In a function with a `defer` statement, `return
  e1, …` evaluates every value, then assigns them to the result
  variables, in order, as an assignment does; then it, and a bare
  `return`, go to the exit (D-043). The exit, after the deferred calls,
  returns the variables' values as a bare return does; D-043's result
  slots are not created, and a function that recovers returns the values
  its variables hold. This replaces D-043's "the results its return
  stored, or zero" for named results only.
- **Gate.** The `function-declaration` rejection of named results is
  removed; their types are checked as unnamed results' are, and an array
  or struct named result counts towards the function's frame bound.

**Alternatives considered.** Storing every `return`'s values in the result
variables also without `defer`: one path, but a copy more for array and
struct results where nothing can observe the difference. Making an array
or struct named result alias the caller's object: no copy at return, but
the caller would see stores made before a panic it recovers from.

**Consequences.** A function with named results and a `defer` statement
returns through memory: each result is loaded from its variable at the
exit. Captured or address-taken results live on the heap and are never
freed (V-5).

---

## D-045: Generics by monomorphization (Phase 8 increment 8.8)

**Status:** Accepted (2026-11-20). Phase 8 listed generics with
"monomorphization vs. dictionaries: undecided"; the owner chose to finish
Phase 8 with them. This note is the design, written before its code, and
the owner's review is pending.

**Context.** Generic functions and types are type-checked once, under
their type parameters, but run as their instances. gc compiles shapes
with dictionaries; nothing gc prints depends on that, except the names of
instantiated types, measured with gc-built go1.26.1 binaries on
2026-11-20: `main.Box[int]`, `main.Pair[string,*main.P]` (no space after
the comma), `main.Box[uint8]` for `Box[byte]`, `main.Box[interface {}]`
for `Box[any]`, and `main.Box[struct { A int; main.b string; main.P }]`:
in type arguments, unexported field and method names are qualified.

**Decision.**
- **Monomorphization at the source level.** A new stage, `internal/mono`,
  runs after type checking and before the gate (D-003 step 5). Starting
  from the program's non-generic declarations, it copies every
  declaration's syntax tree, and for every instance it reaches, a copy of
  the generic declaration with each type parameter replaced by a type
  expression of its argument (a generic type's copy brings a copy of each
  of its methods). References to instances, explicit (`F[int]`,
  `Box[int]`) or inferred (`F(x)`), become identifiers naming the copy:
  `F[int]`, `Box[int]`, with the type arguments written as gc writes them,
  so that a copied type's name is gc's. The copies keep the source
  positions. The result, without generic declarations and without
  interfaces that can only be constraints, is type-checked again and is
  what the gate, lowering, and every later stage see; they are unchanged.
  A program without generic declarations is passed through untouched.
- **Constant conversions.** Under a type parameter, `T(c)` of a constant
  is not a constant, and arithmetic on it rounds or wraps at run time; in
  a copy it would be a constant folded exactly. A copy therefore writes it
  as `[1]X{X(c)}[0]`, which has the same value and is not a constant.
- **Checks.** Each type expression written for an argument must denote
  that type after the second type check (a local declaration could shadow
  its name); the second type check must succeed, but for the errors of
  type tests that the type arguments make redundant or impossible
  (duplicate type switch cases, impossible assertions), which Go does not
  report in generic code and which have a defined meaning (reliability
  R.3); at most 1000 instances.
  Each failure is `unsupported` (`generic-instance`), as are type
  arguments that cannot be written at package level (a type declared in a
  function, a struct with tags, a channel), generic aliases, and a
  generic function or type other than an interface that the program never
  instantiates (`generic-uninstantiated`): its code would be neither
  checked nor compiled.
- **Backend.** Symbols whose names have characters other than letters,
  digits, `_`, and `.` are quoted in the assembly, which GNU `as` accepts
  (checked 2026-11-20 with `as` 2.42).

**Alternatives considered.** Dictionaries, as gc: one body per shape, but
lowering, the gate, and the IR would all have to handle type parameters.
Substituting types inside lowering: no second type check, but about 190
places in lowering ask go/types for a type, and the gate would also need
to understand type parameters.

**Consequences.** Code size grows with the number of instances. The
gate's diagnostics in a generic body come from the copies, at the
generic source's positions, once per position. A generic function's body
is checked against the subset only for the type arguments the program
uses.

---

## D-046: A conservative mark-sweep collector (Phase 9)

**Status:** Accepted (2026-11-20). D-010 left options 2 (conservative
mark-sweep) and 3 (precise) open until Phase 9; the owner asked to proceed
with the phase under its design-first rule. This note is the choice and
design, written before the code; the owner's review is pending.

**Context.** Since D-026 and D-030, no value lives in a register across a
call, `aether.alloc` included (regalloc.go `clobbers`): at every allocation,
each live value of every frame is in its stack cell or in memory. The only
writable section of a program is `.bss` (its globals, global memory
objects, and the runtime's variables). Heap pointers may point inside
objects (fields, elements, slices, strings), and nothing records which
words of a frame or object are pointers.

**Decision.**
- **Option 2.** A conservative, non-moving, stop-the-world mark-sweep
  collector, all in `internal/amd64/rt/heap.s`. Every 8-byte-aligned word
  of the roots and of every marked object is treated as a possible pointer.
  No IR, lowering, backend, or calling-convention change; the interpreter
  is unchanged (it never frees, D-010).
- **Roots.** At a collection, which only `aether.alloc` starts, the stack
  from the collector's `%rsp` to the stack top `_start` saved, with the
  callee-saved registers pushed onto it, and `.bss` from `__bss_start` to
  `_end`.
- **Heap.** The 64 GiB `MAP_NORESERVE` reservation, in 8 KiB pages, with a
  page table (one word per page): free, a page of small objects of one
  size class (32 classes from 16 to 4096 bytes), or a run of pages of one
  large object. Each object starts with an 8-byte header (allocated,
  marked); the pointer returned is just after it. A word points to an
  object if it lies anywhere in the object's bytes, header included. Small
  objects come from per-class free lists and are zeroed when allocated;
  large ones from first-fit runs of free pages, which are always zero
  (never used, or released with `madvise(MADV_DONTNEED)`).
- **Sweep.** Rebuilds the free lists; a small page with no live object and
  every dead large object return their pages, which are released to the
  kernel in runs.
- **Pacing.** A collection starts when the bytes allocated since the last
  one reach the larger of 4 MiB and the live bytes it left (gc's
  `GOGC=100`), and when no run of free pages fits a request. So the heap
  in use stays below about twice the live bytes plus 4 MiB, plus
  fragmentation and what conservative scanning retains.
- **Stress mode.** With the environment variable `AETHER_GCSTRESS=1`, a
  collection starts every 8 KiB plus an eighth of the live bytes, and the
  words of each freed small object are overwritten with
  `0xdeadbeefdeadbeef`, so that a missing root shows as wrong output or a
  crash. Tests run programs in it; nothing else reads the environment.

**Alternatives considered.** Option 3: exact, but it needs pointer maps for
every frame and heap object from lowering through the backend; nothing
here would use them that conservative scanning cannot replace. A copying
collector: needs exact roots.

**Consequences.** A word that happens to look like a pointer keeps an
object alive (never the reverse). Every word of every reachable object is
scanned, pointer-free ones such as byte slices included: a collection
costs time in proportion to the live bytes (a 32 GiB live object takes
seconds), until lowering tells the allocator which objects hold no
pointers (D-047 does). Objects never move, so addresses, and
map hashes of pointers, stay stable. Pointers kept only one byte past an
object's end (a slice or string of length and capacity 0 at its end) do
not keep it alive, which is safe: nothing can be read through them. Any
future change that keeps a heap pointer only in a register across
`aether.alloc`, or writes one into a section other than `.bss`, breaks the
roots; `TestGCRoots` checks the second.

---

## D-047: Allocations that hold no pointer (Phase 9 increment 9.2)

**Status:** Accepted (2026-11-20). A follow-up to D-046, whose collector
scans every word of every reachable object; written before the code, the
owner's review pending.

**Context.** Byte slices, strings, rune arrays, and arrays and structs of
numbers can be large and hold no pointer, yet D-046 scans them at every
collection (a 1 GiB `[]byte` costs a scan of 1 GiB) and lets their bytes
keep other objects alive. Lowering knows each allocation's Go type.

**Decision.**
- **IR.** `Alloc` with `Const` 1 allocates an object that never holds a
  Ptr (*noscan*), printed `alloc noscan, vN`; the verifier accepts 0 and 1.
  The interpreter ignores the flag. A pass that drops it is safe.
- **Lowering.** Noscan where the object is a value of a Go type without
  pointer words (`hasPointers`: not a string, pointer, slice, map, func,
  interface, or array or struct holding one): `new`, composite literals,
  escaping variables, boxed interface values, `make` and `append` of
  slices; and the bytes of strings, rune arrays, `.itoa`'s digits, and a
  map's index array. Every other allocation (closures, defer records, map
  entries, panic records) stays scanned.
- **Runtime.** `aether.allocnoscan`, `aether.alloc`'s interface, sets bit
  2 of the header; the collector marks such an object but does not scan
  its words.

**Consequences.** A wrong noscan flag is a missing root, so `hasPointers`
errs towards scanning, `TestHasPointers` pins it, and `TestGCStress`
catches a wrong one (negative controls: every type, or strings, noscan).

---

## D-048: Goroutines, channels, and the scheduler (Phase 10)

**Status:** Accepted (2026-11-20). The design-first note for Phase 10,
written before any code; the owner's review is pending. It amends D-046's
roots and settles D-011's "Goroutines (Phase 10)" trigger and D-009's
"reusing or adapting gc's runtime" trigger.

**Context.**
- No value lives in a register across a call (D-026, D-030), so at every
  call each live value of every frame is in its stack cell or in memory.
  Compiled code preserves only `%rbp` and `%rsp` across calls; runtime
  helpers also preserve `%rbx` and `%r12`–`%r15` (D-011).
- Every prologue checks its frame against the global `aether.stacklimit`
  (D-011). The collector scans `[%rsp, aether.stacktop)` and `.bss`
  conservatively and never moves objects (D-046).
- The panic state is three IR globals, `.panics`, `.unwinding`, and
  `.rframe` (D-043). Go makes each of them per goroutine.
- No pass keeps a memory value across a call or moves a memory access
  across one. Promoted slots are frame-private.
- The subset has no imports, so `sync`, `sync/atomic`, `runtime.Gosched`,
  and `time` are out of reach. Phase 10's language surface is `go`,
  channels, and `select`.
- Measured with gc-built go1.26.1 binaries on 2026-11-20:
  - **Deadlock.** When every goroutine is blocked, gc writes `fatal error:
    all goroutines are asleep - deadlock!`, an empty line, and a traceback
    of each goroutine (`goroutine 1 [chan receive]:`, `[select (no
    cases)]`), then exits 2.
  - **Goroutine panics.** A panic in a goroutine runs that goroutine's
    deferred calls, writes `panic: boom` and a traceback, and ends the
    whole program with status 2.
  - **Exit.** When `main` returns, the program exits 0, even while other
    goroutines are blocked or spinning.
  - **Channel panics.** `send on closed channel`, `close of nil channel`,
    and `close of closed channel` are recoverable errors without
    `runtime error: `. A receive from a closed, empty channel gives `0
    false`.
  - **Order.** With `GOMAXPROCS=1`, three runs gave the same order. The
    newest goroutine started by `go` runs first, then the others in FIFO
    order, and a goroutine woken by a channel operation runs next. With the
    default `GOMAXPROCS`, one of three runs gave a different order.
  - **Preemption.** A goroutine running `for {}` did not stop the others,
    because gc preempts it.
  - **Many goroutines.** 100,000 goroutines blocked in a send: 0.26 s,
    270 MB peak resident.
- Measured on this host on 2026-11-20 with a hand-written static
  executable: `MAP_NORESERVE` reservations of 8 TiB and 64 TiB succeed, and
  pages anywhere in them can be written. The host reports `vm.max_map_count`
  = 1,048,576; the upstream default is 65,530. Transparent huge pages are
  in `madvise` mode, but hosts set to `always` would back each touched
  2 MiB-aligned range with a huge page.

**Decision.**
- **Execution model.** All goroutines run on one OS thread (M:1) and switch
  cooperatively. A switch happens only inside a channel operation, `select`,
  or the end of a goroutine. There is no preemption. OS threads need a new
  decision.
- **Stacks.** `main` (and `init`) keep D-009's stack.
  - Every other goroutine runs in a 64 MiB *slot* of one 8 TiB region, so
    there are 131,072 slots. The runtime reserves the region on the first
    `go`, with `mmap` flags `0x24022`
    (`MAP_PRIVATE|MAP_ANONYMOUS|MAP_STACK|MAP_NORESERVE`), and calls
    `madvise(MADV_NOHUGEPAGE)` on it.
  - The top 64 bytes of a slot hold the goroutine's runtime record: its
    saved `%rsp`, its state, and a free-list link. The stack top is just
    below the record. The lowest 4096 bytes are the D-011 reserve, so the
    limit is the slot's base + 4096.
  - Slots have no guard pages between them. The prologue check, not a
    guard page, detects overflow (D-009), and one VMA serves every slot.
  - A freed slot releases its pages below the top page with
    `MADV_DONTNEED`. Slots are reused last in, first out.
  - If the reservation fails or no slot is free, the program writes `fatal
    error: runtime: cannot allocate goroutine stack` and exits 2.
  - Overflow in a goroutine is D-011's `fatal error: stack overflow`.
    Prologues do not change.
- **Runtime primitives.** A new runtime file, `rt/goroutine.s`, provides
  three helpers that follow the helper interface. Each is an IR op that the
  register allocator treats as a call.
  - `GoNew f` returns an I64 *handle*. `f` must be an IR function with no
    parameters and no results, so its call is the same under ABI-S0 and
    ABI-R1. The helper takes a slot and builds an initial frame. The first
    switch to the handle calls `f` on the new stack, with `%rsp` aligned
    as `_start` aligns it. `f` never returns; if it does, that is a fatal
    internal error.
  - `GoSwitch h`:
    - pushes `%rbx`, `%rbp`, and `%r12`–`%r15`, then saves `%rsp` in the
      current record;
    - sets `aether.stacklimit`, `aether.stacktop`, and the current handle
      from `h`'s record;
    - loads `h`'s `%rsp`, pops the six registers, and returns into `h`.

    Handle 0 is the main goroutine, whose record is in `.bss`.
  - `GoExit h` is a terminator. It switches to `h` without saving anything,
    then frees the slot it left. A slot is never freed while it is running.
  - **Interpreter.** Each goroutine is its own explicit frame stack (the
    `run` loop's `stack`). The three ops create a stack, change which stack
    runs, and drop a stack. Every goroutine counts against the same step
    budget.
- **Scheduler in generated IR.** Lowering generates the scheduler and
  channels as IR functions, as it does maps (D-042). The interpreter and
  the native code therefore run the same scheduling code.
  - **G objects.** Each goroutine has a heap object holding its handle, its
    `go` record, a run-queue link, its wait fields, and its saved
    `.panics`, `.unwinding`, and `.rframe`. The globals `.curg`,
    `.runnext`, and the run queue complete the scheduler state.
  - **Per-goroutine panic state.** One generated function calls
    `GoSwitch`. It saves the three panic globals into the current G object
    before the switch and restores them after, so D-043's code is
    unchanged and its globals always belong to the running goroutine.
  - **Policy.** This is gc's single-P order. `go`, and the wakeup of a
    blocked goroutine, put that goroutine in `.runnext`, and the previous
    `.runnext` goes to the tail of the queue. A goroutine that blocks or
    ends hands over to `.runnext`, or else to the head of the queue.
  - **Deadlock.** If the current goroutine blocks and nothing can run, a
    new run-time error, `PanicDeadlock`, writes `fatal error: all
    goroutines are asleep - deadlock!` and a newline, then exits 2. It
    runs no deferred calls and writes no traceback.
- **`go` statements.** A `go` statement evaluates its function value and
  arguments as `defer` does (D-043): the same call forms, the same record,
  and the same generated thunk. It then creates a G with `GoNew` of the
  shared entry function. The entry function runs the record. If a panic
  leaves the record, the entry function writes the panics and ends with
  `PanicExit`, as `main`'s exit does. Otherwise it marks the G dead and
  ends with `GoExit` to the next goroutine.
- **Channels.**
  - A channel is a heap header holding the element size, capacity, count,
    buffer, receive and send indices, closed flag, receive queue, and send
    queue. The buffer is noscan when the element type has no pointers
    (D-047).
  - Generated functions make channels, send, receive (also comma-ok and
    `for range`), close, and run `select`. They follow gc's algorithm: a
    value goes straight to a waiting receiver or comes straight from a
    waiting sender, the buffer is a ring, and wait queues are FIFO.
  - A nil channel blocks forever.
  - The three channel panics are plain errors (`runtime.plainError`,
    D-043). They are raised in a program that unwinds; otherwise they are
    `PanicMsg`.
  - `len` and `cap` read the header.
- **`select`.**
  - Its operands are evaluated once, in source order.
  - Among the ready cases, one is chosen uniformly with a xorshift
    generator held in an IR global with a fixed seed. Without a ready case,
    `default` runs; otherwise the goroutine waits on every case.
  - `select {}` blocks forever.
- **GC roots** (amending D-046) are:
  - the running goroutine's `[%rsp, aether.stacktop)`, as today, with the
    switch keeping `aether.stacktop` current;
  - `[saved %rsp, top)` of every other live goroutine, including `main`'s
    when it is not running;
  - `.bss`.

  The collector walks the slots below the region's high-water mark and
  skips free ones.
- **Memory model.** One goroutine runs at a time, and switches happen only
  inside calls. Every execution is therefore sequentially consistent, which
  satisfies *The Go Memory Model* for every program, racy ones included.
  The optimizer invariant is that every call may read and write all memory:
  no pass may keep a memory value across a call or move a memory access
  across one. Each happens-before edge from a channel operation is a call.

**Invariants.**
1. Only `GoSwitch` and `GoExit` change the running goroutine. Only the
   generated scheduler reaches them.
2. `aether.stacklimit` and `aether.stacktop` describe the running
   goroutine's stack from its first instruction on that stack.
3. Each live goroutine that is not running keeps every pointer it holds in
   `[saved %rsp, top)` of its own stack or in heap objects reachable from
   the roots. Its frames, the six pushed registers, and its G object (which
   holds its panic globals and its `go` record) are all covered.
4. Stacks never move. A pointer into a goroutine's stack is stored outside
   it only in a channel wait record, and only while that goroutine is
   parked in the operation that made the record.
5. A slot is freed only after its goroutine has left it for good.
6. The schedule depends only on the program, so the interpreter and native
   code agree on every program, including programs whose output depends on
   the schedule.

**Alternatives considered.**
- **Growable, copying stacks (gc).** Moving a stack needs every pointer to
  it found exactly. A conservative collector and frames without pointer
  maps cannot do that.
- **Segmented stacks.** Prologues would call a split routine instead of
  failing, ABI-S0's arguments in the caller's frame would cross segments,
  and calls at a segment edge thrash (the hot split). That cost buys
  nothing a 64 MiB slot does not.
- **One `mmap` per goroutine with a guard page.** Each goroutine would cost
  two VMAs and two system calls, and the upstream `vm.max_map_count` would
  stop programs at about 32,000 goroutines.
- **Scheduler and channels in assembly.** The interpreter would then need a
  second implementation that agrees with it in every schedule.
- **gc's runtime.** It needs gc's ABI (R14 as `g`), `.gopclntab`, precise
  stack maps, and write barriers. D-009's reasons stand.
- **One OS thread per goroutine, or M:N.** This needs thread-local
  `aether.stacklimit` and scheduler state, locks, atomics, a stop-the-world
  handshake for the collector, and real nondeterminism. It is deferred.
- **Preemption by polls at loop back edges.** A load and a branch in every
  loop of every program with `go`, for programs that spin waiting on a
  data race or never block. It is deferred.
- **A randomized or seeded schedule.** Departing from gc's single-P order
  gains nothing. Programs that depend on the schedule are not compared with
  gc anyway.

**Consequences.**
- A goroutine that loops without a channel operation never yields. If
  another goroutine must run for the program to finish, it hangs, where gc
  preempts. This is a divergence; test programs avoid it.
- At most 131,072 goroutines can be live at once. Each goroutine has at
  most 64 MiB of stack, where gc allows 1e9 bytes (V-2). A blocked
  goroutine costs at least one 4 KiB page.
- An 8 TiB reservation fails under a small `ulimit -v` at the first `go`.
- A defect that writes below a slot's reserve corrupts the record of the
  slot below it instead of faulting.
- A deadlock writes only gc's first line (V-3).
- Generics still reject channel type arguments (D-045).
- `sync` and `sync/atomic` move to Phase 11 with imports.

**Implementation notes (increment 10.2, 2026-11-20).**
- The deadlock is one use of a new run-time error, `PanicFatal`. It writes
  `fatal error: ` and a message, is never raised as a panic, and runs no
  deferred calls. `go` of a nil func value is its other use.
- gc passes the func value of a `go` call with no arguments and no results
  straight to its runtime, which ends with `fatal error: go of nil func
  value` (measured). gc wraps every other `go` call in a closure, so a nil
  func value panics in the new goroutine (gc's
  `typecheck.normalizeGoDeferCall`). Aether does the same.
- `close` readies its waiters in gc's order: receivers, then senders, each
  in queue order, readied from a stack, so the last is readied first.
- A send copies its element from a frame object, which it first fills
  with zero bytes when the element is an array or struct, so that padding
  is written before `Move` reads it.

**Implementation notes (increment 10.3, 2026-11-20).**
- gc polls the cases in a random permutation and takes the first ready
  one. Aether counts the ready cases and takes the j-th, with j uniform
  below their number: the same distribution, with no permutation.
- A blocked select queues a waiter on each channel's queue, in case
  order, all sharing one record. A send, receive, or close takes the
  first waiter whose select has not completed, marks that select
  completed, and records which waiter won. The select, when it resumes,
  removes its other waiters from their queues, scanning each queue.
- `select {}` and a select whose channels are all nil park with nothing
  queued, so only a deadlock ends them.

---

## D-049: Packages, the standard library, and conformance (Phase 11)

**Status:** Accepted (2026-11-20). The design-first note for Phase 11,
written before any code; the owner's review is pending. It settles D-002's
"Phase 11 importer" trigger and amends D-003's gate contract for imported
packages.

**Context.**
- Aether compiles one file of `package main` with no imports. The gate
  rejects every import, every directive, and more than one file (D-003).
- Measured on 2026-11-20 with go1.26.1's `/usr/local/go/test`:
  - 1,010 files have a line that is exactly `// run`. 509 of them have no
    import.
  - Their imports, by number of files: `fmt` 250, `runtime` 116, `os` 79,
    `reflect` 70, `unsafe` 60, `strings` 47, `math` 31, `os/exec` 24,
    `log` 23, `time` 22, `bytes` 22, `strconv` 17, `sync` 14,
    `sync/atomic` 11, `errors` 11.
  - Today's `aether build` on all 1,010, with testdir's rule (below): 207
    pass, 801 are `unsupported`, 2 are `internal` (both bugs), and none
    builds and then fails.
  - Directives: `//go:noinline` stops 156 files and `//go:build` 67. With
    the harmless function directives and `//go:build` blanked out, 55 more
    files pass the gate.
  - Among the files with no import, the features stopping the most files
    are the blank identifier (101), defined types whose underlying type is
    not an array, struct, or interface (73), range over anything but maps
    and channels (34), conversions between defined types (34), labels (11),
    local type declarations (10), `init` functions (8), and `goto` (6). Every
    standard-library package uses these.
- gc's directives (go1.26.1, measured):
  - A known directive that does not precede a declaration it applies to
    is an error, `misplaced compiler directive`. Examples are
    `//go:noinline` before a `var`, inside a function body, or after
    `/* c */` on its line; `//go:registerparams` before a `var`; and
    `//go:nosplit` before a `type`.
  - An unknown `//go:foobar` is ignored anywhere.
  - Blank lines and comments between a directive and its `func` are
    allowed.
  - `go build file.go` ignores `//go:build windows` in a named file.
  - A body-less function is `missing function body` unless the package has
    assembly. `//go:linkname` needs `import "unsafe"`.
- testdir (`cmd/internal/testdir`) runs a `// run` test with `go run`. The
  test passes when the exit status is 0 and stdout and stderr together equal
  the file's `.out` file, or are empty when there is none. A test whose
  `//go:build` line excludes the target is skipped.
- D-002 forbids `go/importer` and `go/build`. `go/build/constraint` only
  parses and evaluates expressions; it starts no process.

**Decision.**
- **Conformance harness.** `TestGorootRun` builds and runs every GOROOT
  test whose directive line is exactly `// run`, with testdir's rule. It
  writes one line per test to a reviewed golden file,
  `cmd/aether/testdata/goroot/run.golden`, and the published pass rate
  comes from it. The classes are:
  - `skip`: the build constraints exclude linux/amd64, as testdir does;
  - `pass`;
  - `unsupported` with the feature name of the first diagnostic;
  - `bug`: `invalid`, `internal`, a wrong output or exit status, or a run
    longer than its time limit.

  Exit status 5, a missing toolchain, fails the test instead of being
  recorded. The GOROOT tree is the one `go env GOROOT` names; the
  toolchain is used here only as a test-time locator (D-014).
- **Directives.**
  - `//go:noinline`, `//go:norace`, `//go:nocheckptr`, and
    `//go:registerparams` are accepted and ignored when they start a line
    between the previous top-level declaration and a top-level function
    declaration with a body. They change no behavior Aether reproduces.
  - `//go:build` and `// +build` lines before the package clause are
    accepted. Files named on the command line ignore them, as `go build
    file.go` does; the loader evaluates them for package directories.
  - Every other directive, and these in any other place, stays
    `unsupported`. gc rejects a misplaced one as invalid, so this keeps the
    classification conservative.
  - `//go:nosplit` stays `unsupported`, because gc's linker rejects
    nosplit frames that are too large.
- **Packages and the loader** (the importer D-002 requires).
  - A new loader in `internal/frontend` type-checks a program as a graph of
    packages. Each package is checked by `go/types` with the loader as its
    `types.Importer`, after all the packages it imports.
  - The command line names the `.go` files of `package main`, in one
    directory.
  - Import paths resolve to directories:
    - a path whose first element has no dot is a standard-library path, in
      `$GOROOT/src` with Aether's overlay (below);
    - a path inside the main module goes to the module's directory. The
      module is the nearest `go.mod` above the files, read for its
      `module` line only.

    Anything else, cgo, and an import of `main` are `unsupported`. An
    import cycle is `invalid`, as gc reports it.
  - Files are selected as the go command selects them:
    - `.go` files, but not `_test.go` files or names beginning with `_` or
      `.`;
    - `_GOOS`, `_GOARCH`, and `_GOOS_GOARCH` suffixes, with go1.26's lists;
    - `//go:build` evaluated by `go/build/constraint`. The tags are
      `linux`, `unix`, `amd64`, `purego`, and `go1.1` to `go1.26`. `gc`,
      `gccgo`, and `cgo` are not set, because Aether is neither compiler.
  - Packages are initialized in the specification's order: repeatedly the
    first package, sorted by import path, whose imports are all
    initialized. `main` comes last.
  - IR symbols of a package other than `main` are qualified by its import
    path, as gc's symbols are. `main`'s keep their names.
  - **Diagnostics** in GOROOT files are printed as `$GOROOT/src/…` and in
    overlay files as `$AETHER/…`, so output does not depend on absolute
    paths. Type errors in a module package are `invalid`. Type errors in a
    standard-library package are `unsupported` (`stdlib-package`): they
    come from files written for gc or gccgo.
- **GOROOT.** The source is `$GOROOT/src`, from the `GOROOT` environment
  variable, or else the GOROOT that built Aether. `$GOROOT/VERSION` must
  start with `go1.26`, the version Aether type-checks against (D-015) and
  its overlays are written for. A missing or mismatched tree is a usage
  error (exit 2), like an unreadable source file. Only programs with
  imports read it.
- **Overlays.** Aether ships Go source, embedded in the binary, for
  standard-library packages that depend on gc's runtime, assembly, or
  `//go:linkname`.
  - A *replaced* package (for example `runtime`, `sync`, `sync/atomic`,
    and `os`) is only Aether's files.
  - A *patched* package keeps GOROOT's files. Overlay files of the same
    name replace them, and a list in the loader excludes others.
  - Overlay files may declare body-less *intrinsic* functions. Lowering
    maps each one, by package path and name, to IR. A body-less function
    anywhere else stays `unsupported`. Overlays are written in the
    supported subset and compiled like any other package.
- **Reachability (amends D-003).** The gate and lowering see all of
  `main`, as today. In an imported package they see only what `main` can
  reach:
  - `init` functions, and package variables whose initializers call a
    function, are roots;
  - a declaration is reachable when reachable code names it;
  - every method of a type is reachable when a reachable conversion puts
    that type, or a pointer to it, into an interface.

  An unsupported construct in unreachable standard-library code is
  therefore not reported. gc compiles it, but no program can observe it.
- **Generics across packages.** An instance is made in the generic
  declaration's package (D-045), which is type-checked again. Until
  increment 11.7 the gate rejects an instance of another package's generic
  code.

**Increments.**
1. **11.1** The conformance harness and its golden baseline; directives;
   the two `internal` bugs it found.
2. **11.2** Defined types of every supported underlying type, with
   conversions and methods, and the blank identifier.
3. **11.3** `for range` over integers, arrays, pointers to arrays, slices,
   and strings; labels, labeled `break` and `continue`, `goto`; `init`
   functions; local type declarations.
4. **11.4** Several files of `package main`; the loader with packages of
   the main module: build constraints, cycles, initialization order,
   qualified symbols, the gate on every package. Differential tests of
   programs made of several packages.
5. **11.5** The standard library from GOROOT source: the GOROOT check,
   overlays, intrinsics, and reachability. First `unicode/utf8`,
   `unicode`, `math/bits`, `math`, and `strconv`.
6. **11.6** Overlays of `runtime` (`GC`, `Gosched`, `NumGoroutine`,
   `GOOS`, `GOARCH`), `os` (`Exit`, `Args`, `Stdout`, `Stderr`), `sync`
   (`Mutex`, `RWMutex`, `WaitGroup`, `Once`), and `sync/atomic`, written
   with channels and plain memory operations, which are atomic under M:1
   (D-048).
7. **11.7** `unsafe`, and generics across packages, for `errors`,
   `strings`, `bytes`, `sort`, `slices`, and `maps`.
8. **11.8** A subset of `reflect` over Aether's type descriptors (D-041),
   enough for `fmt` compiled from GOROOT source.
9. **Phase validation:** the published pass rate, with every failure
   classified.

**Invariants.**
1. No package is ever compiled or type-checked by gc's toolchain. The loader
   runs no process, and imports neither `go/importer` nor `go/build`.
2. The program's output does not depend on GOROOT's absolute path or the
   working directory.
3. An imported package is lowered only after the gate has accepted
   everything reachable in it.
4. Overlays are ordinary Go in the subset. Only intrinsics, by name, reach
   past the language.

**Alternatives considered.**
- **gc's export data** (`go/importer`, or reading `$GOROOT/pkg`). This
  needs the go command or gc-built archives and gives types without bodies,
  and Aether needs bodies to compile them. D-002 rules it out.
- **A copy of the standard library in the repository.** It needs the BSD
  license handled (`TESTING.md`) and goes stale with each Go release.
  Reading GOROOT keeps one source of truth, at the price of the version
  check.
- **Gating whole imported packages.** Nearly every package has one
  construct outside the subset (`unsafe`, assembly, `linkname`), so almost
  nothing would compile.
- **Setting the `gc` build tag.** It selects files that need gc's
  assembly. Overlays name what Aether replaces instead.
- **Aether-written `fmt` without `reflect`.** It would be a second `fmt`
  whose divergences from gc's would be Aether's to find. Compiling gc's
  `fmt` from source puts the work into a smaller, testable `reflect`.

**Consequences.**
- A program's support depends on the GOROOT the compiler reads. The
  version check bounds that to go1.26.x.
- Phase 11's pass rate counts only exact `// run` files. `rundir`,
  `runoutput`, and `// run` with arguments are not counted.
- Libraries outside the main module, vendoring, and `replace` lines stay
  `unsupported`.

**Implementation notes (increments 11.1 and 11.2, 2026-11-20).**
- The harness found two `internal` errors before any Phase 11 code: a
  `switch` on a slice tag (`case nil`) and `&[]int{12}`. Both were
  lowering gaps behind the gate.
- Before 11.2, only arrays and structs had methods, so every receiver was
  one word: the Ptr of an aggregate, or a pointer. Interface method
  wrappers, bound method values, and method expressions assumed that. They
  now take and pass the receiver's words: a `string` receiver is two words
  and a slice three.
- A method expression of an unnamed type (`struct{ T }.m2`,
  `test/method7.go`) became reachable once `type T int` was accepted.
  Lowering names wrappers after the defined type, so the gate rejects it
  (`selector`).

**Implementation notes (increment 11.4, 2026-11-20).**
- `frontend.Load` is the loader. The steps of D-003 it runs on each
  package (pre-check, type check, monomorphization) are passed in, since
  the gate and `internal/mono` import `internal/frontend`. Imports are no
  longer rejected by the pre-check: the loader rejects what it cannot
  resolve, after the pre-check of the importing file.
- After its last type check, each qualified identifier `p.X` of a package
  is replaced in the syntax tree by `X`, with the type and value go/types
  recorded for `p.X`. The gate and lowering then treat names of other
  packages as names of this one; their objects still belong to the other
  package. The gate's tests for "declared in this package" are now "in a
  package of the program".
- Lowering lowers every package as one, over the union of their
  `types.Info` maps. Each IR function holds positions of one file, so
  Init, in main's first file, calls a function `.initN` for each run of
  initializers declared in another file.
- Monomorphization re-type-checks a package other than main with its
  generic declarations kept, unchanged, so that importers see them; the
  gate and lowering skip them, and only their instances are compiled.
  Uninstantiated generic code is not rejected there: an importer could
  instantiate it.

**Implementation notes (increment 11.5, 2026-11-20).**
- Overlays are embedded from `internal/frontend/_overlay/IMPORTPATH/`, a
  directory the go command ignores. A table in `overlay.go` also lists, per
  package, GOROOT files left out and GOROOT files replaced by gc's own
  portable variants (`*_noasm.go`, `*_bootstrap.go`), built whatever their
  build constraints. That keeps Aether's own Go to the intrinsics and a few
  small functions.
- `math.Exp` and `math.Log` keep their body-less `archExp`/`archLog`:
  gc's amd64 assembly computes them with other algorithms (and FMA when
  the CPU has it) than the portable Go, so compiling the portable Go
  would change results. They are rejected when reached.
- The float-bits intrinsics store the operand in a frame object and load
  it as the other type; the IR needs no new operation.
- Reachability marks more than D-049 requires: every method of a reached
  defined type, not only of types converted to an interface. A package
  variable is a root if its initializer may have an effect: anything but
  constants, identifiers, function literals, composite literals and `&`
  of those, and conversions to non-pointer types.
- `go/types` asks the importer for `unsafe`; the loader answers with
  `types.Unsafe`, and the gate rejects what it does not support. The main
  module still may not import `unsafe` (11.7).
- `runtime` is not compiled from GOROOT. Its import is `unsupported`
  until 11.6 replaces it, which keeps the classification of programs
  importing `fmt` or `os` short and stable.
- `types.Initializer.Rhs` holds the initializer expression itself, so the
  rewrite of qualified identifiers updates it too.
- The packages needed `iota`, implicit constants, integer `min`/`max`,
  `fallthrough`, variadic functions, and interface switch tags. A variadic
  call's extra arguments become a slice literal of the parameter's type,
  built after every argument is evaluated; variadic methods, func values,
  and `go`/`defer` of variadic calls stay `unsupported`. (Reliability R.2
  and R.4 lifted these: the variadic parameter is a slice in the
  signature, so the convention is unchanged; each call site makes the
  slice, from arguments or a call's results.)

**Implementation notes (increment 11.6, 2026-11-20).**
- `runtime`, `os`, `sync`, and `sync/atomic` are replaced packages, as
  planned: Aether's overlay files only. They are written in the subset;
  `sync` waits on channels, and `sync/atomic` uses plain loads and stores,
  which are atomic because goroutines switch only when one blocks or
  yields (D-048).
- **The IR gains one operation, `sys`** (an IR contract and runtime
  interface change, recorded here as part of D-049's intrinsics). Its kind
  is one of a closed set of system calls: `exit`, `write`, `argc`,
  `argptr`, `arglen`, and `gc`. They are the runtime helpers
  `aether.exit`, `aether.syswrite`, `aether.argc`, `aether.argptr`,
  `aether.arglen` (`rt/start.s`), and `aether.gc` (`rt/heap.s`), under the
  helper interface. The interpreter implements them on its own stdout,
  stderr, and argument list (`interp.Options`). Alternatives: an operation
  per call (six operations for one kind of effect), or a generic call of a
  named runtime symbol (an open-ended contract the verifier could not
  type).
- The intrinsics are `runtime.GC`, `Gosched`, and `NumGoroutine`; `os.Exit`,
  `os.write`, `os.argc`, and `os.arg`; and `sync.fatal` (gc's fatal error,
  the IR's `PanicFatal`). `Gosched` and the yield after `GC` are generated
  IR over the scheduler of D-048: the running goroutine goes to the run
  queue's tail and parks. `NumGoroutine` reads a count that the scheduler
  keeps only when the program reaches `NumGoroutine`, so other programs'
  IR is unchanged.
- `runtime.GC` yields after collecting. gc's blocks its caller during the
  collection, so other goroutines run; without the yield,
  `test/fixedbugs/issue30977.go`, whose goroutine calls `runtime.GC` in a
  loop, never let main run again.
- `_start` opens `/dev/null` on a closed file descriptor 0, 1, or 2, as
  gc's runtime does (`checkfds`): with `os.Stdout`, a write to a closed
  standard output became observable.
- A name that gc's package declares and the replacement does not (for
  example `runtime.Caller`, `sync.Map`) would make a valid program fail to
  type-check. The loader reports it as `unsupported` (`stdlib-package`),
  not `invalid`. A standard-library package that names one is already
  `stdlib-package`.

**Implementation notes (increment 11.7, first part, 2026-11-20).**
- An instance of another package's generic code is made in that
  package, as decided above. A reference to one becomes a *want*: the
  generic's name and type arguments, which the package declaring it
  makes along with its own instances, under the same name (`Sort[[]int]`),
  and which the referring package names through its import
  (`slices.Sort[[]int]`).
- A type argument must be nameable in the package making the instance:
  predeclared types, its own package-level types, exported types of the
  packages it imports, and types built from those. A type of the package
  that wants it is not, since the declaring package cannot import it
  (that would be a cycle). Such instances stay `unsupported`
  (`generic-instance`); lifting the restriction needs instances made
  outside the declaring package, which could not use its unexported
  names. Alternatives considered: copying the generic code into the
  using package (it cannot name the declaring package's unexported
  helpers); type-checking every package as one (`go/types` checks one
  package at a time).
- Each package is checked twice. Its original check is against the
  original checks of its imports, so that, for example, a literal of
  `a.Pair[string, a.Level]` and the result of `a.Levels()` have the same
  type. Monomorphization reads it. The prepared package is checked
  against the prepared imports, whose instances its copies name.
  Monomorphization runs first from main down only to collect the wants,
  since wants go from a package to those it imports, and then from the
  bottom up to make the instances. A package with nothing to instantiate
  is still checked again against the prepared imports.
- The copies may leave an import unused (a constraint such as
  `cmp.Ordered` was all a file used of it); that error is ignored.
- `clear` of a slice, which `slices` uses, is supported.
- `iter` and `internal/reflectlite` are replaced packages: `iter` has
  `Seq` and `Seq2` (gc's `Pull` uses its runtime's coroutines), and
  `reflectlite` declares without bodies what `sort` uses, so `sort.Slice`
  is `unsupported` until Aether has reflection. (Reliability R.6: Aether's
  `reflectlite` is written in Go over the type descriptors, like its
  `reflect`, and a program with it has full descriptors; `sort.Slice`,
  `SliceStable`, and `SliceIsSorted` are supported.) `maps.go` is Aether's,
  since gc's `Clone` is a `//go:linkname` of its runtime's. In `errors`,
  `Unwrap`, `Is`, and `Join` are compiled; `Is` reads whether the target's
  dynamic type is comparable from its descriptor (the intrinsic
  `errors.isComparable`); `As` needs reflection.
- **Split.** 11.7 is done in two parts, to keep each change near the
  size limit: generics across packages here, then `unsafe` with
  `strings` and `bytes`.

**Implementation notes (increment 11.7, second part, 2026-11-20).**
- `unsafe.Pointer` is a Ptr. A conversion between it and `uintptr`
  stores the word in a frame object and loads it as the other type, as
  the float-bits intrinsics do, so the IR is unchanged; in the
  interpreter a `uintptr` is then its encoding of the address, which
  orders and offsets as addresses do within an object. In an interface
  it is stored directly, as gc stores it, and a panic prints it in hex.
- `unsafe.String` and `unsafe.Slice` make gc's checks: a negative
  length, a nil pointer with a length, and bytes past the end of the
  address space, with gc's messages.
- `internal/bytealg` keeps gc's `*_generic.go` files in place of the
  `*_native.go` ones, and replaces `bytealg.go` and `index_amd64.go`,
  whose `MakeNoZero`, `Index`, and `IndexString` are gc's runtime and
  assembly, with Aether's Go: the Rabin-Karp hashes are the same
  functions, and the searches find the same indexes.
- `internal/abi` is replaced by `NoEscape`, all that `strings` uses;
  increment 11.8 extends it for `reflect`. Aether's
  `internal/stringslite` is removed: gc's compiles now.
- `sync.Pool` keeps every object put. `io` needs it.
- `TestGorootRun` found two differences from gc once `unsafe` and
  `strings` compiled: a slice expression with an empty result advanced
  its address past the end of the array (gc does not advance it, which
  `test/slicecap.go` checks through `unsafe`), and a failed assertion
  between two types of the same name lacked gc's `(types from different
  scopes)` or `(... packages)` (`test/fixedbugs/issue26094.go`). The
  latter is decided by comparing the dynamic type's descriptor with
  those of the program's types of the asserted type's package path, a
  function generated after every descriptor, as the interface find
  functions are.
- The slice fix is gc's own formulation, without a branch: the offset is
  masked by `(x | -x) >> 63`, which is -1 unless x, the new capacity, is
  0. A first version branched, and made a generated test function too
  large to promote (blocks × slots, `TestBuildBackendLimits`). It adds to
  a nil slice's Ptr an offset of 0, so the IR's `padd` now allows an
  offset of 0 on any Ptr, nil included (an IR contract change, recorded
  here; native code always allowed it).

**Implementation notes (increment 11.8, first part, 2026-11-20).**
- gc's `fmt` cannot be compiled without complex numbers: `printArg`'s
  type switch has `complex64` and `complex128` cases, and every print
  reaches it. Complex numbers are therefore values, without arithmetic,
  which `fmt` does not use: lowering treats one as an aggregate of its
  two float parts, so copies, equality, map hashes, and interfaces are
  those of aggregates. Arithmetic stays `unsupported`
  (`complex-arithmetic`, which replaces `imaginary-literal`).
- `reflect` is a replaced package, written in Go with `unsafe` over the
  type descriptors. A program with `reflect` gets descriptors of 96
  bytes instead of 32 (`internal/lower/reflect.go`), made with those of
  their element, key, and field types; others keep the old ones, so their
  IR does not change.
- A `reflect.Value` holds the address of its value: of the variable or
  element, which makes it addressable, or of a copy. `Interface` makes a
  copy in words the collector scans and builds the interface's words.
  `MapRange` walks a map's entry array (D-042).
- The descriptors `reflect` adds include interface types, which are never
  dynamic types: the functions that find itabs, the panic printer, and
  hashing skip them (`dynDescs`).
- Every method of a reached type is reached, so `Value`'s `Set` methods,
  which only `fmt`'s scanning calls, have bodies too.

**Implementation notes (increment 11.8, second part, 2026-11-21).**
- `fmt` is compiled from GOROOT unchanged. It needs `os.Stdin`, and
  `*os.File` must be an `io.Reader` for `Fscan(os.Stdin, ...)`; since every
  method of a reached type is reached, `Read` cannot be left without a
  body. **The IR's `sys` gains the kind `read`** (an IR contract and
  runtime interface change, recorded here as `write` was in 11.6): one
  read system call into an object, whose value is the bytes read, 0 at
  end of file, or the negated errno; the runtime helper
  `aether.sysread`; the intrinsic `os.read`. `File.Read` is gc's
  `internal/poll` behaviour in Go. The interpreter reads `Options.Stdin`
  (nil is empty) for descriptor 0, and fails a read into a read-only
  object. Alternative: an `os.Stdin` of another type than `*File`, which
  would differ from gc's in what a program can do with it.
- `internal/fmtsort` calls `slices.SortStableFunc` with its own type
  `SortedMap`, an instance `slices` cannot make (11.7). Its `sort.go` is
  replaced by gc's file sorting the indices of the pairs instead, an
  instance of `[]int`, then permuting them; the sort is stable, so the
  order is gc's. Lifting 11.7's restriction is not needed for this and
  stays open.
- `reflect.MakeSlice`, which scanning into a `[]byte` reaches, is written
  in Go: an array in words the collector scans, as `Interface`'s copies,
  with gc's panics for its arguments.

**Phase 11 validation fixes (2026-11-21).** `TestGorootRun`, with `fmt`
compiled, reached six programs that had been rejected before; each found a
bug, fixed with a regression test:
- `m[k] /= y` and `%=` inserted the element before a division by zero
  panicked; the element is now read without inserting it and inserted after
  the operation, as gc's order (issue 22881). gc inserts it first for the
  other operations, a shift's panic included, and so does Aether (`s5_k10`).
- A nil `*T` calling `T`'s own value method through an itab or method
  expression wrapper panics with gc's `runtime.panicwrap` message, a
  `runtime.plainError` (issue 19040; `s5_i07`); a promoted method's wrapper
  dereferences, as gc's. gc devirtualizes some interface calls, skipping
  the wrapper and so its message; Aether always uses the wrapper.
- `reflect`'s `PkgPath` of an unexported field is its package's path, kept
  in the field record (issue 10332; `TestStdPrograms` `reflect`).
- An untyped constant shift count (float, complex, or an integer above
  int64's range) is lowered as a `uint` constant; it had its untyped type's
  default (`shift3.go`; `s7_s01`).
- A range's key and value, and a select case's value and ok, assigned with
  `=` to interface variables are converted to the variables' type
  (`typeparam/mdempsky/18.go`; `s5_i08`).
- An instance of a generic type declared in a function, which the gate
  rejects, is `unsupported` (`local-type-declaration`) in monomorphization,
  not `internal` (`typeparam/nested.go`; `TestInstantiate`).

---

## D-050: Interface checks at run time for internal/reflectlite (Batch 1)

**Status:** Accepted (2026-11-24). Part of capability Batch 1, which the
practical evaluation (`eval/practical/REPORT.md`) motivated: `errors.As`
stopped 4 of its 10 programs.

**Context.** gc's `errors.As` (`errors/wrap.go`) is written over
`internal/reflectlite`: `TypeOf`, `Type.Elem`, `Kind`, `Implements`,
`AssignableTo`, and `Value.Elem`, `IsNil`, and `Set`. Aether resolves
interface assertions over the whole program: `.findK` compares a dynamic
type's descriptor with every program type that implements the interface
K, and returns their itab (D-041). A type descriptor does not list an
interface's methods, so nothing at run time could answer whether a type
implements an interface given only their descriptors. `AssignableTo` also
needs whether a type is defined, and its underlying type.

**Decision.**
- **Two descriptor words.** A full descriptor (`internal/lower/reflect.go`)
  grows from 96 to 112 bytes. Word 96 of a non-empty interface's
  descriptor is the code address of its `.findK`. Word 104 of a defined
  type's descriptor (a named or predeclared type) is the descriptor of its
  underlying type; a predeclared type's is its own. Both words are written
  only in a program that reaches the intrinsic
  `internal/reflectlite.implements`, so other programs make no new
  functions or descriptors. A channel's word 64 is its direction.
- **The intrinsic.** `implements(iface, t unsafe.Pointer) unsafe.Pointer`
  loads word 96 of `iface` and calls it with `t`, giving the itab or nil.
  `.findK` already lists every emitted descriptor of a non-interface type,
  not only those converted to interfaces, and full descriptors include
  every pointer's element type, so a target type that never reaches an
  interface (`*T` of `errors.As(err, &t)`) is found.
- **reflectlite in Go.** `Implements` and `AssignableTo` are gc's
  (`directlyAssignable` or `implements`). Two types have identical
  underlying types exactly if their underlying descriptors are the same,
  since Aether makes one descriptor of identical types (tags included).
  The bidirectional-channel rule reads the direction. `Value` holds a
  value's address, as Aether's `reflect`. Whether an interface type
  implements another is not decided: descriptors do not give interface
  methods, and gc's packages that use `reflectlite` never ask it; asking
  panics with a message of Aether's.
- **gc's `errors/wrap.go` is compiled**, `As` and `Is` included, with
  gc's panic messages. Aether's `wrap.go` and its intrinsic
  `errors.isComparable` (D-049, 11.7) are removed; `Is` reads
  `Type.Comparable`.

**Alternatives considered.** A generated dispatcher from an interface's
descriptor to its `.findK`, instead of a descriptor word: the same work,
but one more whole-program function, and the descriptor would still lack
the underlying type. Keeping Aether's `wrap.go` with an intrinsic `As`
lowered at each call site: `As` is called through `errors` from other
packages and through func values, and gc's own code is the reference.

**Consequences.** Every program that imports `errors`, which `strconv`
and `fmt` do, now has `internal/reflectlite` and so full descriptors
(R.6 already gave them to programs with `sort`). Measured once on
2026-11-24 (one build each, this host): `testdata/std/strconv.go` built in
267 ms instead of 252 ms, with a binary of 221,744 bytes instead of
205,032; `fmt.go` in 736 ms instead of 696 ms, 563,368 bytes instead of
513,928. A program reaching `implements` also has a `.findK` for each
non-empty interface type it describes.

## D-051: One system-call primitive and the environment for package os (Batch 2)

**Status:** Accepted (2026-11-24). Capability Batch 2: `os.ReadFile`
stopped `eval/practical`'s 08-interp, and real programs read and write
files and the environment.

**Context.** Aether's `os` (D-049, 11.6) reached the kernel only through
the IR's `Sys` kinds `SysRead` and `SysWrite`, and the interpreter served
only the standard files. gc's own `os` stands on `syscall`,
`internal/poll`, and the runtime's poller; `syscall` needs generic
instances of other packages (Batch 3), so it cannot be compiled yet.

**Decision.**
- **One primitive.** The `Sys` kind `SysCall` makes any Linux x86-64
  system call: its number and six arguments, all `U64` (an address as its
  `uintptr`), and its value, an `I64`, the result or the negated errno.
  `os` declares it as the intrinsic `syscall6` and writes each operation
  in Go over it, as gc's `os` and `syscall` do: the same system calls
  (`openat`, `newfstatat`, `unlinkat`, ... with `AT_FDCWD`), the same
  retries after `EINTR`, and gc's errors and messages. The backend passes
  its seven words through the outgoing area, as a call's (D-011), to the
  runtime helper `aether.syscall6`, which loads the six argument
  registers. An address passed as a `uintptr` keeps its object: the
  collector never moves objects and runs only when the program allocates
  (D-046).
- **The environment.** `SysEnvc`, `SysEnvPtr`, and `SysEnvLen` are
  `SysArgc`'s three for the strings at `envp`, which `_start` now saves.
  `os` keeps them as gc's `syscall` does (`env_unix.go`).
- **The interpreter** makes a program's system calls through the host's,
  which must be Linux x86-64: exactly the ones `os` makes, with the
  program's addresses translated to its objects' bytes. Its descriptors
  are the program's own, numbered as the kernel numbers them, mapped to
  the host's; its working directory is a host descriptor (`O_PATH`), so
  `chdir` never changes the interpreter's. `interp.Options` gains `Env`
  and `Dir`. Any other system call, an `*at` call with a directory
  descriptor other than `AT_FDCWD`, or one on a standard file other than
  `read`, `write`, and `close`, is an error of the interpreter.
- **No process start.** `TestNoProcessStartOutsideToolchain` forbade
  importing `syscall` outside `internal/toolchain`, so that no other
  package can start a process (D-007, D-008). The interpreter's
  emulation, `internal/interp/syscall_linux_amd64.go`, is now the one
  exception, and the test allows it only `syscall` names that cannot
  start one (`Syscall6`, `Open`, `Close`, `Faccessat`, `Errno`, and four
  constants); its `Syscall6` calls make only the system calls listed
  above.

**Alternatives considered.** A `Sys` kind per operation (open, stat,
unlink, ...): each one a verifier rule, a runtime helper, and an
interpreter case, for no gain in checking, since the kernel checks the
arguments. gc's own `os` over a trimmed `syscall`: it needs the runtime's
poller and `time`, so it waits for Batches 3 and 4. Reading
`/proc/self/environ` instead of `envp`: the same strings, but a file the
interpreter would have to fake.

**Consequences.** `os` files and the environment are in Go, gc's code
where gc's is plain Go. `io/fs` imports `time`, so `Stat`, `FileInfo`,
`ReadDir`, and `DirEntry` wait for Batch 4, and `FileMode`, `PathError`,
and the `Err*` values are `os`'s own until then. The interpreter is
less of a sandbox: tests run it in a temporary directory.

---

## D-052: Instances of another package's generic code, hosted (Batch 3)

**Status:** Accepted (2026-11-25). Capability Batch 3. This note was
written with its code, after a design spike; the owner's review is
pending.

**Context.** Since increment 11.7 (D-049) an instance of another package's
generic code is made by that package, which must name every type
argument. Packages are prepared in initialization order, each after
those it imports, so the generic's package is prepared before any
package that imports it: `slices.SortFunc` of main's own type,
`errors.AsType[*main.E]`, `atomic.Pointer[main.T]`, and the standard
library's own `atomic.Pointer[rand.Rand]` (`math/rand`) and
`slices.Sort` of `big.nat` (`math/big`) were all `unsupported`. A type
instance and the package of its argument can depend on each other
(`math/rand` declares `Rand` and a variable of type
`atomic.Pointer[Rand]`), so no order of whole packages can put the
instance in the generic's package. Separately, measured with gc-built
go1.26.1 binaries on 2026-11-25, gc writes the package of a type
argument by its import path, escaped as `objabi.PathToPrefix` does
(`main.Box[sync/atomic.Int32]`, `main.Box[dot.test/lib%2ev2.T]`), and an
unexported field in a type argument by that path too; Aether wrote the
package's name (`main.Box[atomic.Int32]`), as D-045 measured only main's
types.

**Decision.**
- **The host.** An instance of the generic function or type of package P
  with type arguments A is made by its host: of P and the packages that
  declare the defined types, and the unexported fields and methods, in A,
  the last in initialization order. All of them are prepared before it,
  and every package that uses the instance comes after it or is it. A
  type argument must be one the host can name: a type declared in a
  function, or an unexported name of a package other than the host, is
  `unsupported` (`generic-instance`), so unexported types of two
  packages in one instance are rejected. A want (D-049) names its host,
  and the loader gives it to the host's preparation.
- **Hosted copies.** The host copies the generic declaration from P's
  original check, as D-045 copies its own, into a file of its own. Every
  package-level name the copy uses, P's own included, unexported or not,
  and every name in A of another package, is written through a **view**:
  a package the monomorphizer makes of the prepared package, imported
  under a name no source can write (`·view0`), whose declarations stand
  for the prepared declarations (an unexported name is exported as
  `X·name`). The host is type-checked with its copies and the views; then
  every use of a view's declaration is made a use of the declaration it
  stands for, so the gate, pruning, and lowering never see a view. A
  package that uses an instance another package hosts names it through
  that package's view the same way.
- **Homes.** The hosted declarations (the type, its methods, its
  unexported fields, a function) are recorded as having P as their home
  (`frontend.Package.Homes`). Lowering names them by their home: symbols,
  gc's type names (`%T`, `reflect`, panics), and the package path of an
  unexported field, so `atomic.Pointer[main.T]` is named as gc names it
  although main declares it.
- **Hosted identifiers.** A hosted copy's identifier is its instance's
  name followed by `·of·` and the generic's package path, so that it
  cannot collide with the host's own instance of a generic of the same
  name (`shape.Stack[shape.Point]` beside a hosted
  `gen.Stack[shape.Point]`); lowering and diagnostics drop that part.
  Review (2026-11-25), with `TestHostedInvariants` and
  `TestHostedInitOrder`: the host depends only on the generic and its
  arguments, so the order of imports and other importers do not change
  it, and every package that wants an instance uses the host's one copy;
  views exist only in the prepared checks, which nothing orders packages
  by, so initialization order is unchanged; builds are byte-identical
  across directories.
- **Type argument names.** In the name of an instance, a type argument's
  defined types and unexported fields are qualified by their package's
  escaped import path, as gc's are.
- **What stays unsupported.** A hosted copy is type-checked as code of the
  host: one that uses an unexported field or method of one of P's
  non-generic types, or embeds an unexported type of P, does not
  type-check there and is `unsupported` (`generic-instance`), as is any
  other copy that does not type-check. Rejections, never a different
  meaning: `go/types` checks every copy.

**Alternatives considered.** Making every instance in P, with P importing
the packages of its arguments: impossible for a type instance that its
argument's package uses (the cycle above), and P is prepared before
them. Leaving a package's uses of another package's generic code as
`go/types`' own instances and lowering the generic bodies under a
substitution: the alternative D-045 rejected, as about 190 places in
lowering ask `go/types` for a type. Giving the host exported aliases or
wrappers for P's unexported declarations in P's own source: changes P's
code, and a wrapper changes calls into indirect ones.

**Consequences.** A hosted instance's unexported names belong, for
`go/types`, to the host: one that would need them to be P's (an interface
of P with unexported methods) does not type-check and is rejected. Code
size is as D-045's. `math/rand` and `math/big` get past their generic
instances and stop next at `math.Exp` and `math.Log` (Batch 5).
`internal/fmtsort`'s Aether change (its own sort of the map's indices,
D-049), which avoided an instance `slices` could not name, could now be
gc's file, and is left as it is.

---

## D-053: gc's amd64 Exp and Log in Go, the processor's FMA, GODEBUG, and math/rand (Batch 5)

**Status:** Accepted (2026-11-25). Capability Batch 5, written with its
code.

**Context.** gc's `math.Exp` and `math.Log` on amd64 are assembly
(`exp_amd64.s`, `log_amd64.s`), with other algorithms than the portable
Go, so their results differ in the last bits; Aether left them without
bodies, which made `math/rand`, `Pow`, and everything else calling them
`unsupported`. gc's `Exp` has two paths, chosen at startup: with fused
multiply-adds if the processor and kernel provide AVX and FMA
(`useFMA`, from `internal/cpu`, which `GODEBUG`'s `cpu.` options can turn
off), else with separately rounded operations; they give different
results. `math/rand` also needs `internal/godebug` (gc's reaches
`internal/bisect` and `runtime.Callers`) and, for its top-level
functions, `runtime.rand` through `//go:linkname`.

**Decision.**
- **The assembly in Go.** Overlay files replace `exp_asm.go` and
  `log_asm.go` with `archExp` and `archLog` written instruction by
  instruction: the same constants (as the assembler rounds them), the
  same operations on the same values in the same order, each rounded
  alone (an explicit `float64` conversion, which forbids fusing),
  `CVTSD2SL`'s rounding to nearest even and its value for out-of-range
  numbers, `CMPSD`'s "not less than", and every special case's bits. A
  `VFMADD`/`VFNMADD` is `math.FMA`, gc's software fused multiply-add,
  which is exact as the instruction is.
- **The processor.** The `Sys` kind `SysCPUFMA` (helper `aether.cpufma`:
  CPUID leaf 1's FMA, OSXSAVE, and AVX bits and XGETBV's SSE and AVX
  states, as `internal/cpu`) gives `useFMA`, after `GODEBUG`'s `cpu.avx`,
  `cpu.fma`, and `cpu.all` as `processOptions` applies them. The
  interpreter answers from `/proc/cpuinfo`'s `avx` and `fma` flags.
- **`GODEBUG`.** Aether's `internal/godebug`: gc's API over the first
  `GODEBUG` of the environment, its last setting of each name winning, as
  gc's runtime parses it at startup, with the environment through the
  intrinsics `os` uses.
- **`runtime.rand`.** A GOROOT function declared without a body may be an
  intrinsic only if listed in `frontend.GOROOTIntrinsics`: just
  `math/rand.runtime_rand`, which lowers to the `Sys` kind `SysRand`
  (helper `aether.rand`, the wyrand generator seeded by `getrandom`; the
  interpreter uses its host's `math/rand/v2`).

**Alternatives considered.** gc's portable `exp` and `log`: other
results. Always one of the two `Exp` paths: gc's results on only some
machines. A hardware FMA instruction for `math.FMA`: faster, the same
results, and left for later. gc's `internal/godebug`: needs runtime
hooks and `internal/bisect`. An overlay of all of `math/rand`'s
`rand.go` for one linkname: a copy of 500 lines to change one.

**Consequences.** `Exp` takes about 20 times gc's time on the FMA path
(software `FMA`) and about 6 times on the other (measured 2026-11-25 on
the evaluation machine, 1.6 million calls with `Log` and `Pow`).
`GODEBUG` is read once; changing it with `os.Setenv` changes nothing, and
its `#pattern` suffixes are ignored. The top-level `math/rand` functions
give other random numbers than gc's, as two gc runs do.

---

## D-054: gc's time over Aether's syscall, with its timers in the scheduler (Batch 4)

**Status:** Accepted (2026-11-26). Capability Batch 4, written with its
code.

**Context.** gc's `time` is plain Go but for its system and runtime
parts: it reads zone files and `TZ` through `syscall`, whose gc version
needs `internal/race` and its runtime, and it declares without bodies
the clocks and timers its runtime implements (`now`, `runtimeNano`,
`Sleep`, `newTimer`, `stopTimer`, `resetTimer`). Since Go 1.23 gc's
timer channels are synchronous: length and capacity 0, no stale value
after `Stop` or `Reset`, and a channel timer in the runtime's heap only
while a goroutine waits on its channel. Aether's scheduler (D-048) is
lowered IR, single-threaded, and ended in deadlock once no goroutine
could run.

**Decision.**
- **Aether's `syscall`**, a package of overlay files: gc's environment
  (`env_unix.go`), `Errno` and `Signal` with gc's tables, and the system
  calls `time` and `os` make, over D-051's primitive. `os` keeps its
  environment and error numbers there, as gc's does, and its `Err*`
  values are `internal/oserror`'s.
- **gc's `time`**, from GOROOT. A patch gives each of its runtime
  functions a body calling a function of Aether's `time/runtime.go`
  (`frontend` `patch.bodies`: the body is made in the syntax tree after
  parsing, so every later stage sees ordinary Go).
- **Timers in Go.** `runtime.go` is gc's runtime timers: a heap of the
  timers that run; a channel timer joins it while a receive blocks on
  its channel; a receive first runs its channel's due timer; `Stop` and
  `Reset` return gc's "pending" and drain a stale value. Lowering calls
  these functions: `.nextg` runs the due timers at every switch, and when
  no goroutine can run sleeps until the next timer (`clock_nanosleep`)
  before it reports a deadlock; a channel header gets a timer word
  (`setChanTimer`, an intrinsic), which receives, `select`, `len`, and
  `cap` consult. Only in a program that can make a timer
  (`frontend.RuntimeHooks`: pruning keeps the hooks if
  `newRuntimeTimer` is reachable); others are lowered as before.
- **Clocks**: `clock_gettime`; the interpreter makes it and
  `clock_nanosleep` through its host.

**Alternatives considered.** Timers in lowered IR: the heap and gc's
rules in IR builders, hard to read and to check against gc's runtime.
Firing every timer into its channel's buffer when due: simpler, but a
polling `select` would never see it without a switch, and every pending
`time.After` would stay in the heap. An overlay of gc's `time` files:
copies of thousands of lines for a few runtime declarations.

**Consequences.** Programs using `time` for values only (parsing,
formatting) have no timer code. A goroutine that never blocks delays
timers (D-049's switching). `log`, `flag`, and `context` need more than
`time` (`runtime.Caller`, `reflect.New`, an embedded interface).
Exercising `$GOROOT/test/maplinear.go` found two quadratic map cases
(NaN keys, and ranges after deleting the first entries), fixed in
lowering: a NaN key hashes as the next of a sequence, and a map header
records where its first live entry may be.
## D-055: Practical evaluation v2 batch (range over functions, loop variables, embedded interfaces, reflect for the encoders)

**Status:** Accepted (2026-11-26; owner review pending). Written with its
code, after `eval/practical-v2/REPORT.md` found 0 of 10 new programs
compiled.

**Context.** Every v2 program used `flag`; six used `encoding/json`,
`xml`, or `gob`; others used range over functions (directly or through
`maps`/`slices` iterators), closures over 3-clause `for` variables, an
interface embedded in a struct (`context`, `sort.Reverse`, `math/big`),
`net/url`, `crypto/sha256`, `math/big`, `os` directories and temporary
files, and `runtime/debug`.

**Decision.**
- **A desugaring stage** (`frontend.Stages.Desugar`, `internal/rangefunc`),
  after a package's last type check and before the gate: each range over
  a function becomes a call of the iterator with a function literal whose
  body is the loop's, `continue`/`break`/`return`/labeled branches and
  `goto` out of it rewritten through a state variable, and gc's three
  run-time checks of an iterator kept. The synthesized nodes are recorded
  in `types.Info` (the loop's own variables are the literal's
  parameters; new variables are declared just before the loop), so the
  gate and lowering see ordinary code. A `defer` in such a body is
  unsupported. Lowering's capture analysis follows the syntax tree, not
  positions, since the literal's span holds its iterator's.
- **Per-iteration variables of 3-clause `for` statements** (Go 1.22): a
  variable that is captured or address-taken is on the heap; before the
  post statement lowering gives it a new object holding its value
  (`rebox`). The `loop-variable-address` rejections are gone.
- **Interfaces embedded in structs**: a method promoted through one is
  the embedded field's method; `recvOf` selects the field, and calls,
  method values, method expressions, and itab wrappers dispatch through
  its itab after the interface call's nil check.
- **Slice-to-array conversions** (Go 1.20): a length check raising gc's
  message through `PanicMsg`, classified as `runtime.boundsError` when
  recovered (no new IR panic kind), then a copy, or the slice's pointer.
- **Non-generic type aliases** at package level and locally.
- **reflect for the encoders.** Type descriptors in a reflect program
  grow (`lower/reflect.go`): the pointer type's descriptor, the name and
  package path, the `NumMethod` count, an interface's method records, a
  struct field's tag, and for a map type static closures of reflect's
  access, assign, and delete functions over the type's own. The overlay
  adds New, Zero, PointerTo, Name, PkgPath, Implements and AssignableTo
  (also between interfaces, by method records), FieldByIndex/Name,
  struct tags, Addr, Slice, SetLen, Grow (Aether's append growth),
  Append, Copy, IsZero, Equal, Overflow*, maps (MakeMap, MapIndex,
  MapKeys, SetMapIndex), DeepEqual, Convert/ConvertibleTo for
  same-layout, numeric, and interface conversions, TypeFor, and
  TypeAssert. `Value.Call` and `MakeFunc` are declared without bodies:
  unsupported if reached.
- **Pruning (amends D-049)**: a reachable type's method is reachable
  when reachable code names it or a reachable interface type has a
  method of its identity, as gc's linker decides; `Error` and `String`
  always, for the printing of panics. A compile-time assertion such as
  `var _ I = (*T)(nil)` is no longer a root. Without this, `os` on
  `io/fs` doubled every `fmt` program; with it, a hello-world binary is
  smaller than before the batch.
- **Standard-library replacements**, each with gc's results where a
  program can observe them: `flag` and `log` import Aether's
  `internal/callers` (a patch's `imports`) in place of `runtime`, whose
  `Caller` reports no frames, which its contract allows, while a
  program's own `runtime.Caller` stays unsupported; `runtime/debug` records its settings;
  `unique` and `crypto/internal/fips140cache` hold their keys strongly
  (Aether has no weak pointers); `math/big` uses gc's pure-Go arithmetic;
  the FIPS module's runtime links get bodies (`fatal`, the service
  indicator, bypass, `sha3Unwrap`), its self-check fails in FIPS mode as
  gc's does without a checksum, `constanttime`'s intrinsic reads a bool's
  byte without a branch, and `sysrand` calls getrandom(2); `os` uses
  `io/fs`'s types and adds Stat, Lstat, ReadDir, directory reading,
  Readlink, CreateTemp, MkdirTemp, and RemoveAll; a standard-library
  package's `golang.org/x/...` import is GOROOT's vendored package.

**Alternatives considered.** Range over functions in lowering: the body
would need a new kind of closure and its own capture rules; the rewrite
reuses literals. A source rewrite with written types: yield parameters
can name types a file cannot (the problem D-052 solves). A new IR panic
kind for slice conversions: changes to the IR contract, interpreter, and
runtime assembly for one message. Reimplementing Aether's maps in
reflect's Go: a second copy of D-042's probing and growth.

**Consequences.** `flag`, `log`, `context`, `encoding/json`, `xml`,
`gob`, `net/url`, `math/big`, hashing `crypto`, and `path/filepath`
compile. Differences from gc: `log`'s file:line prefixes and `flag`'s
redefinition message lack positions; weakly held values are never
reclaimed; a FileInfo's Sys is nil; reflect's pointer and slice types
made at run time for a type the program never names are not in any
interface's method set. `$GOROOT/test` runs 793 tests to gc's results,
from 754, with no failure; one it now reached showed an older lowering
bug, fixed: a multi-value call's interface results converted as
arguments branch, which `branches` now sees. Still unsupported: `net` and `net/http` (no
network poller in Aether's runtime; `net` since D-056), `crypto/rand` (a 32 MiB array),
`Value.Call`, `MakeFunc`, and a defer in a range-over-function body.

---

## D-056: gc's syscall, and a network poller for package net

**Status:** Accepted (2026-11-26; owner review pending). Written with its
code, the first increment toward `net/http` (`eval/practical-v2`,
`10-httpapi`).

**Context.** `net` stands on `internal/poll`, which declares without
bodies the runtime's network poller (`runtime_pollOpen`, `pollWait`,
`pollSetDeadline`, ...) and semaphores, and on `internal/syscall/unix`
and `syscall`'s sockets, socket addresses, `Stat_t`, and more. Aether's
`syscall` (D-054) had only what `time` and `os` used.

**Decision.**
- **gc's `syscall`** (amends D-054), compiled from GOROOT, but for its
  `env_unix.go` (Aether's `env.go` stays) and `rlimit.go` (Aether's,
  without the startup raise of the open-file limit). Its runtime
  functions get bodies in Aether's `aether.go`; under it, gc's
  `internal/runtime/syscall/linux`, whose assembly `Syscall6` is D-051's
  primitive. `internal/abi.Type` is an opaque type for `internal/race`'s
  signatures; `runtime` adds `KeepAlive`. `net` and `internal/poll`
  import Aether's `internal/cleanups` (removed by D-057) for `runtime` (a patch's
  `imports`), whose `SetFinalizer` and `AddCleanup` never run their
  functions, which gc allows: a program's own stay unsupported, since it
  may depend on them running (GOROOT's `stackobj.go` and others do).
- **Linknames** (`frontend.Linknames`): a function declared without a
  body that gc's linker makes another package's function (such as
  `internal/syscall/unix.RecvfromInet4`, `syscall.recvfromInet4`) is
  that function in lowering, reachable whenever it is; the gate accepts
  the declaration. Patch `bodies` (D-054) stay for targets in the same
  package.
- **The poller**, Go in Aether's `internal/poll/aether.go`: gc's
  edge-triggered epoll design, a goroutine waiting on a channel of its
  descriptor, deadlines as `time` timers, and semaphores over channels.
  `time.runTimers`, the scheduler's hook, calls it through a function
  `internal/poll` registers (`setNetpoll`, a linkname): every 61st
  switch without waiting, and, with every goroutine blocked and one
  waiting on a descriptor, waiting in `epoll_wait` until an event or the
  next timer. A program with the poller has the scheduler hooks even
  without timers (`Hooks.Triggers`).
- `os` adds `Hostname`, `ErrNoDeadline`, and `ErrDeadlineExceeded`
  (`internal/poll`'s, as gc's).

**Alternatives considered.** Extending Aether's `syscall`: hundreds of
lines copied from gc's for `net` alone. A poller in lowered IR, or a
second scheduler hook: the hook would need the next timer, which is
`time`'s. Polling at every switch: a system call per switch while a
goroutine waits on a descriptor.

**Consequences.** `net` compiles and runs TCP and UDP over loopback, with
deadlines, against gc (`TestNetPrograms`, since D-057 `TestNativePrograms`, natively only: the interpreter
makes no socket system calls). `$GOROOT/test` runs 795 tests to gc's
results, from 793, with no failure. A goroutine that never blocks delays the
poller as it delays timers (D-049). `net/http` still stops at
`crypto/tls` (`weak`); since D-057 it compiles.

---

## D-057: net/http: weak pointers and cleanups, large static arrays, hoisted local types

**Status:** Accepted (2026-11-26; owner review pending). Written with its
code, the second increment toward `net/http` after D-056.

**Context.** Past `net`, `net/http` needed: `weak` (in `crypto/tls`'s
certificate cache) and `runtime.AddCleanup`, both of which need the
collector; `crypto/rand`, whose FIPS DRBG has a 32 MiB package-level
entropy buffer, past the gate's 16 MiB aggregate bound; `sync.Cond`;
`runtime.Stack`, `Callers`, `CallersFrames`; `reflect.MakeFunc` and
`Value.Call` declared (`net/http/httptrace`); the bodies of gc's
assembly or runtime functions (`internal/chacha8rand.block`,
`math/rand/v2.runtime_rand`, `crypto/rand.fatal`). Monomorphization
failed on `crypto/internal/fips140/ecdsa` twice, and on the evaluation's
`10-httpapi`, which sorts a slice of a type declared in a function.

**Decision.**
- **Weak pointers and cleanups in the collector.** Package runtime keeps
  a table of records, uintptrs in an object without pointers (D-047),
  which it gives the collector (`ir.SysSpecials`, `aether.setspecials`).
  After marking, the collector clears each weak handle whose object is
  not marked, and queues each cleanup whose object is not marked; an
  address outside the heap is always live. The scheduler calls
  `runtime.specialsPoll` at every switch (`frontend.RuntimeHooks`, if a
  program can add a record): one goroutine runs the queued cleanups in
  turn. Handles are canonical per pointer, as gc's; every other word
  holding an object's address holds it complemented, so the conservative
  collector (D-046) never sees it. `AddCleanup` is generic only in its
  closure: a hosted instance cannot write `Cleanup`'s fields (D-052).
  Not detected, where gc panics: an `arg` or cleanup that keeps `ptr`
  reachable (the cleanup never runs).
- **Finalizers.** A program's own `runtime.SetFinalizer` stays
  unsupported: its function's type is known only at run time, which
  Aether cannot call. D-056's `internal/cleanups` is gone: `net`'s
  `fd_posix.go` is gc's with a cleanup in place of its finalizer (gc's
  TODO), closing a collected connection's descriptor through
  `internal/poll`'s `Leaked`, which holds only the descriptor and its
  poller slot; `Close` stops it.
- **Large arrays and structs.** A type may be up to `ir.MaxMemSize`
  (1 GiB); each array or struct object in a frame stays at most 16 MiB
  (`frameBytes` rejects a larger one, `frame-size`), so a larger one is a
  package-level variable or on the heap, as gc puts it there. A global
  memory object without pointers is `noscan` (`ir.Mem.NoScan`, the
  printer's `noscan`), in section `aether_noscan` inside `.bss`'s range,
  which the collector skips (`__start_`/`__stop_aether_noscan`).
- **Local types as type arguments.** A type declared in a function of
  the package that hosts the instance, not involving a type parameter,
  is moved to the package level by monomorphization, named `T·N` as gc
  names it in an instance (`main.Box[main.tc·1]`), N its number among the
  package's local type declarations in source order; `T` alone in its own
  name (`%T`, `reflect`). Others stay unsupported.
- **Monomorphization fixes.** A type argument of another package is
  written through a view (D-052) even when the package imports it: the
  file the copy is in may not. A generic declaration kept for importers
  is type-checked with the body `panic(nil)`: the original, never
  lowered, could call non-generic code returning instance types.
- **Library.** `sync.Cond` (Aether's, over channels). `net/http` uses
  `internal/callers` for `runtime` (`Caller`, `Callers`, `Stack` report
  nothing: a handler's panic is logged without a stack). `reflect`'s
  `Value.Call` and `MakeFunc` are declared without bodies (unsupported if
  reached, as `httptrace`'s `ClientTrace` composition does). gc's Go
  versions or Aether bodies for `chacha8rand.block`, `runtime_rand`, and
  `crypto/rand.fatal`. `abi.Escape`. Pruning walks each declaration with
  its own package's `types.Info` (a `net/http` build: 26 s to 17 s,
  same output). The ABI-R1 checker parses quoted symbols with ", ".

**Alternatives considered.** Weak pointers as Go maps in the runtime: a
map's entries are scanned, so its keys would keep their objects alive.
Finalizers with resurrection in the collector: only usable with a
function Aether can call, and `net` was the only user. Lifting the
16 MiB bound everywhere: a large local would overflow a stack gc does not
use for it. Keeping `drbg.memory` in `.bss`: every collection would scan
32 MiB of zeros.

**Consequences.** `net/http` (client, server, `ServeMux` patterns,
keep-alive, concurrency, cancellation, timeouts, `httptest`, TLS 1.3,
HTTP/2), `crypto/tls`, `crypto/rand`, and `weak` compile and run against
gc (`TestNativePrograms`, natively only). The evaluation's
`10-httpapi` builds and runs its six cases to gc's results. Weak pointers
and cleanups depend on the conservative collector: a stale word keeps
an object, so a pointer may stay set and a cleanup not run, which gc
allows. A connection a program never closes is now closed after it is
collected. `$GOROOT/test` runs 798 tests to gc's results, from 795, with
no failure. Practical evaluation v2 (2026-11-26): all ten programs
build, `10-httpapi` passes its six cases in both modes; `09-scheme`'s
`deep` (and, with `-O0`, `control`) still end in a stack overflow where
gc reports the program's own depth limit, as before this change.
Evaluation v1 passes every case. The full suite now runs longer than 30
minutes: `AGENTS.md` gives `-timeout 45m`.

---

## D-058: Runtime hardening: shared frame cells, scheduler fairness, descriptors waited on

**Status:** Accepted (2026-11-27; owner review pending). Written with its
code, after D-057.

**Context.** Investigation of the runtime under load found five causes:
- **Stack depth (V-2).** The backend gave every value without a
  register its own 8-byte cell, and every slot its own word, so a frame
  grew with a function's size rather than with what it keeps at once.
  `09-scheme`'s `Interp.Eval` had a 2,944-byte frame (30,368 with
  `-O0`): its recursion overflowed the 256 MiB stack at depth 89,821
  (8,808 with `-O0`), below the program's own limit of 100,000, where
  gc's stack holds it. These were practical evaluation v2's three
  failures.
- **Network latency.** The poller was polled at one switch in 61: a ready
  connection waited 61 switches, about 120 ms when the other goroutines
  run 1 ms between switches (241 ms per echo round trip with workers
  computing 2 ms; gc 23 µs).
- **Run-queue starvation.** `runnext` never yielded to the queue: two
  goroutines passing a value back and forth, each making the other
  `runnext`, kept a queued goroutine from ever running. gc runs it after
  its 10 ms time slice.
- **Blocking reads.** A read of a pipe or terminal (`os.Stdin`) blocked
  every goroutine, timers included.
- **Yields that switch to nothing.** `runtime.Gosched` and `runtime.GC`
  with no other goroutine runnable did not enter the scheduler, so a due
  timer never fired in a `Gosched` loop, and the goroutine running queued
  cleanups never started in a program that does not block: no cleanup
  ran, and their records and closures grew without bound (51 MB after
  200,000 objects, gc 5 MB).

**Decision.**
- **Shared cells and slots** (`internal/amd64/cells.go`). Cells are
  colored as registers are, with as many colors as needed: in a function
  not in SSA form a value lives in its block, so a scan of each block
  frees a cell after its value's last use; in an SSA function within
  `maxAllocValues`, values are colored in dominator-tree preorder from
  their liveness; a larger SSA function keeps a cell per value. A
  value's operands keep their cells until after its definition, those
  of a fused comparison until the block's end, and a block's φs take
  distinct cells. Slots of a function not in SSA form (at most 4,096)
  are colored by interference from their liveness: lowering stores every
  slot before loading it (D-023 invariant 4). Under ABI-R1, in a function not in SSA
  form, params with uses keep cells of their own: the entry copies the
  register ones at once. `checkCells` verifies each function independently (a forward
  dataflow of which value last wrote each cell and which slot each
  word); a failure is an internal error. `EmitOptions.UniqueCells`
  keeps the old layout, for tests that compare other options.
  The stack sizes stay as they were (D-009, D-048).
- **`ir.SysTicks`**: the time-stamp counter (`aether.cputicks`,
  `rdtsc`), gc's `runtime.cputicks`; the interpreter gives monotonic
  nanoseconds.
- **Time slices.** `runnext` inherits the running time slice, as gc's.
  A slice starts when a goroutine is taken from the queue, or the queue
  goes from empty to not empty; once it has run `sliceTicks` (2^24, about
  10 ms at 1.6 GHz), a switch takes the queue's head and puts `runnext`
  after the others. With the queue empty `runnext` always runs, so gc's
  `GOMAXPROCS=1` order (D-049) is kept for programs that switch within a
  slice.
- **Descriptors waited on** (`runtime/iowait.go`). Runtime's `ioPoll`
  is the scheduler's one poll of descriptors: at a switch once 61
  switches (as before) or `pollTicks` (2^17 ticks, about 50 µs) have
  passed since the last poll, whichever is first, and,
  with every goroutine blocked, until one is ready or the next timer is
  due (time's `runTimers` calls it; without timers, the scheduler does).
  The network poller registers with it (`runtime.setNetpoll`, moved from
  `time`) and no longer counts switches. Aether's `os`: a `File.Read` of
  a pipe, character device, or socket (`fstat`, once per `File`) first
  asks `poll(2)`; if nothing is ready, the goroutine waits in `ioWait`,
  and one `poll(2)` covers those descriptors and the poller's epoll
  descriptor. `Close` wakes the goroutines waiting on the file, whose
  read returns `ErrClosed`. Writes, and regular files, still block.
  `frontend.RuntimeHooks` holds several hooks per package: runtime's
  `ioPoll` when `ioWait` or `setNetpoll` is reachable.
- **Yields.** `Gosched` and `GC` with nothing else runnable first run
  what a switch runs before it chooses: the due timers, the poll, and
  `specialsPoll`; if that made a goroutine runnable, they switch.
- The interpreter emulates `poll(2)` (every descriptor ready) and
  `fstat` of a standard file (a pipe).

**Alternatives considered.** A larger main stack: it hides the frame
sizes, multiplies the memory a deep recursion uses, and does nothing for
goroutines' 64 MiB slots. Stack-slot coloring only with `-O0`, or only
for SSA functions: both modes overflowed. The vDSO's `clock_gettime`
(42 ns on this host, against 233 ns for the system call) for slices and
polls: it needs the auxiliary vector and ELF parsing in the runtime;
`rdtsc` costs a few nanoseconds. Polling by time alone (first tried at
2^20 ticks, about 0.5 ms): a regression where goroutines switch every
100 ns or so, which 61 switches had polled within microseconds;
`10-httpapi`'s `selftest-big` then failed in 4 of 24 runs under load
(its client kept a connection it dialed but never used, which
`Shutdown` waits 5 s for), 0 of 40 with both bounds. Preemption at loop back edges (D-049's
deferred alternative): still deferred; time slices take effect only at
switches. Registering `os.Stdin` with the epoll poller: every program
reading a file would carry `internal/poll`, and gc itself does not poll
a standard file it did not open non-blocking. Setting `O_NONBLOCK` on
standard files: it changes them for the processes sharing them.

**Consequences.** Measured on the D-057 host (2026-11-27):
- `Interp.Eval`'s frame is 224 bytes (336 with `-O0`). Summed over the S2
  suite and the workloads, frames shrink 37.5% (90.7% with `-O0`); no
  function's frame or code grows (`TestSharedCellsNoLarger`). The Scheme
  recursion runs to depth 1,117,907 before the stack overflows.
  `TestDeepRecursion` recurses 1,000,000 levels on the main stack and
  200,000 on a goroutine, with and without `-O0`, as gc does; before,
  both modes overflowed. V-2 remains: Aether's limits are 256 MiB and
  64 MiB, gc's 1e9 bytes, and the message differs.
- An echo round trip with three goroutines computing 1 ms between
  `Gosched` calls: a median of about 2 ms (before: about 120 ms);
  bounded by how long others run between switches, since there is no
  preemption. A queued goroutine runs within about 10 ms of a back-and-
  forth (before: never). A switch costs about 10 ns more under load.
- A goroutine waiting for a pipe or terminal lets the others run, timers
  included (`TestStdinWaits`). A read of such a file makes one more
  system call, `poll(2)`.
- Cleanups run after `runtime.GC` in a program that never blocks, and
  memory stays bounded (`testdata/native/cleanups.go`); a `Gosched`
  loop sees a due timer fire.
- `net/http` under a sustained load of 2,400 keep-alive requests, with
  cancellation, timeouts, graceful shutdown, and descriptors and
  goroutines released, matches gc (`testdata/net/httplife.go`); no bug
  was found there.

---

## D-059: Cooperative preemption at loop back edges

**Status:** Accepted (2026-11-27; owner review pending). Written with its
code, after D-058; D-048's "there is no preemption" is superseded for
loops.

**Context.** Goroutines switched only in channel operations, `select`,
`Gosched`, and at their end (D-048), so a goroutine computing in a loop
kept every other goroutine, the timers, the poller, and the cleanups
from running for as long as it looped, forever for `for {}`; a program
relying on gc's preemption hung (V-10). gc preempts asynchronously, with
a signal (`SIGURG`) and the stack maps of every instruction; Aether's
conservative collector (D-046) has no maps, but needs none to scan
registers saved on a stack.

**Decision.**
- **IR.** `Preempt` (no args, no value) is a preemption point: an
  effect, but not a call, so every value keeps its location across it.
  `SysPreempt` registers the function a requested `Preempt` calls (the
  `FuncAddr` of one with no parameters and no results) and starts the
  requests.
- **Where.** Lowering puts a `Preempt` at the head of every `for` and
  range loop (slices, strings, arrays, integers, maps, channels), so that
  every iteration, `continue` included, passes one, and before every
  backward `goto`, in the functions of the program and of GOROOT's
  packages. Aether's overlay files, whose runtime code relies on running
  without a switch between its statements (D-049), get none, nor do the
  functions lowering generates (scheduler, channels, maps). Recursion
  without a loop is not a preemption point.
- **When.** A program without a scheduler has nothing to switch to: its
  `Preempt`s are removed. Otherwise `Init`, or `main` without it, first
  registers the scheduler's `.preempt`, which returns at once while
  `.inhooks` is set (the switch hooks are running, so the scheduler is
  never re-entered), and otherwise yields as `Gosched` does once the
  running slice (D-058's `sliceTicks`, from `.slicestart`) is over.
  A yield now starts a fresh slice, so that a goroutine the hooks made
  runnable runs first, as gc's does after `Gosched` or a preemption.
- **Native.** `Preempt` is `cmpb $0, aether.preemptreq(%rip)` and a `jne`
  to a call of `aether.preempt` after the function's blocks.
  `aether.preempt` (`rt/preempt.s`) clears the request, saves every
  general register on the goroutine's stack, where the collector scans
  them, and calls the registered function. No XMM register holds a value
  across instructions. `aether.preemptstart` installs a `SIGURG` handler
  (`SA_ONSTACK|SA_RESTART`, on a 64 KiB alternate stack it maps) that
  only sets the request, and a POSIX timer on the process's CPU-time
  clock that sends `SIGURG` every 10 ms. A process waiting in a system
  call uses no CPU time, so the timer does not interrupt it; `SIGURG` is
  ignored by default, and POSIX timers end at `execve`. If any of it
  fails, the program runs without preemption (since D-060 it ends with a
  fatal error).
- **Interpreter.** Every 1024th `Preempt` after `SysPreempt` calls the
  registered function: a deterministic stand-in for the timer. The
  function decides by the time slice, as natively.

**Alternatives considered.** A counter decremented at every back edge,
with no signal: a load, a store, and a branch per iteration, whose
store-to-load dependency slows a tight loop more than a flag that never
changes. Asynchronous preemption at any instruction, as gc's: it needs
the frame's state at every instruction, or a way to resume code that
holds untracked derived pointers, and the scheduler's overlay code
would have to mask signals. The check on the latch (`cmpb` and a
conditional jump back in place of the jump): 4% faster than at the head
in a two-instruction loop (0.48 against 0.50 ns per iteration), not
worth a block per loop for `continue`. A wall-clock timer: it would
wake a program blocked in `poll(2)` every 10 ms. Exempting loops of
constant trip count: the gain is in loops that already run briefly, and
the guarantee would need an analysis of the loop's variable.

**Consequences.** Measured on the D-057 host (AMD Ryzen 7 7435HS, WSL2,
2026-11-27):
- `testdata/native/preempt.go` (goroutines spinning in `for {}`, `for`,
  `goto`, range-over-map, and range-over-int loops; nested computations
  preempted with integer and floating-point values in registers; a list
  held only in registers while the collector runs) matches gc in both
  modes and under the collector's stress mode; `TestPreemption` runs it
  in the interpreter, both modes, and ABI-R1. Before D-059 it never
  ended.
- With three goroutines spinning, a 1 ms `time.Sleep` wakes about 10.6 ms
  late, and a TCP echo round trip takes about 20 ms (gc with
  `GOMAXPROCS=1`: 19 ms and 121 ms; before D-059: never).
- A loop's iteration costs one more load, compare, and branch: about one
  cycle in a one-cycle loop (summing a slice: 0.23 to 0.46 ns per
  element; an empty counting loop: 0.53 to 0.69 ns), nothing measurable
  in a loop of a few cycles. The benchmark workloads, with a goroutine
  added so that they have a scheduler, change by -16% to +12%, most
  within 1%, which code layout dominates. Programs without a scheduler
  are unchanged.
- A goroutine computing in a function that recurses without a loop is
  still not preempted (since D-060 it is).

---

## D-060: Preemption at function entries

**Status:** Accepted (2026-11-28; owner review pending). Written with its
code, after D-059, which it extends.

**Context.** D-059 preempts at loop iterations and backward `goto`s, so a
goroutine computing in a recursion without a loop (a naive Fibonacci)
still kept every other goroutine, the timers, and the poller from
running until it returned. Every function already checks its frame
against the stack limit in its prologue (D-011), as gc's did when it
preempted by poisoning that check (`stackguard0 = stackPreempt`).

**Decision.**
- **Where.** Lowering puts a `Preempt` first in every function whose
  loops get them (D-059): the program's and GOROOT's functions and
  closures, not those of the overlay files or those lowering generates.
  Every call of such a function passes one; with D-059's, every path that
  runs long does.
- **Native.** A function whose entry block begins with a `Preempt` and has
  no edge into it compares its frame in the prologue against
  `aether.stackguard` instead of `aether.stacklimit`; the `Preempt` emits
  nothing more. The guard is the limit, but `SIGURG`'s handler, as it
  sets the request, sets the guard to bit 63 alone (the poison), above
  every stack, so the check fails. Its `jb` goes to a stub after the
  function's blocks, `call aether.preemptentry` and a jump back to the
  function's entry. `aether.preemptentry` reads bit 63 of the prologue's
  sum, the guard it read plus the frame's bytes: if set and the frame
  fits the real limit, it calls `aether.preempt`, which now sets the guard
  to the limit before it clears the request; otherwise it continues at
  `aether.stackoverflow`, as before. Every switch (`.Ltarget`) sets the
  guard from the resumed goroutine's limit, then poisons it if a request
  is pending, so a request is never lost. A function whose entry block
  has a predecessor keeps D-059's test of the request.
- **Interpreter.** An entry `Preempt` is a `Preempt`: D-059's count.
- **Recover.** An entry `Preempt` runs before the function copies
  `.rframe` (D-043), which the exit loop sets for the deferred call it
  makes, and which the switch hooks clear as their functions enter, on
  the preempted goroutine, before `park` saves it. `.preempt` therefore
  saves `.rframe` and restores it after the yield. Without that, a
  deferred call preempted at its entry did not recover
  (`testdata/native/preempt_recover.go`: wrong in 10 of 10 runs;
  practical evaluation v1 `08-interp`: 12 of 40).
- **Setup is never silently off.** `aether.preemptstart` also unblocks
  `SIGURG` (`rt_sigprocmask`): the signal mask survives `execve`, and
  under a parent that had it blocked the timer's signals stayed pending,
  so nothing was preempted, with no error. If any of its system calls
  fails (`mmap`, `sigaltstack`, `rt_sigaction`, `rt_sigprocmask`,
  `timer_create`, `timer_settime`), the program writes `fatal error:
  runtime: cannot start preemption: CALL failed, errno N` and exits with
  status 2, as gc's runtime throws when it cannot install its signal
  handlers. `SysPreempt` runs first in `Init`, so no code of the program
  has run. D-059 instead ran on without preemption.

**Alternatives considered.** D-059's flag test at each entry: a load,
compare, and branch per call, where the poisoned guard costs nothing,
since the prologue loads a word in any case. A `Preempt` only in functions
on a cycle of the call graph: bounded recursion needs none, but calls
through func values, interfaces, and methods need a whole-program
analysis to bound, for a stub of 10 bytes a function. Poisoning
`aether.stacklimit` itself: switches save it in the goroutine's record,
so a signal at a switch would leave a poisoned limit to be taken for an
overflow later.

**Consequences.** Measured on the D-057 host (AMD Ryzen 7 7435HS, WSL2,
2026-11-28):
- `testdata/native/preempt.go` now also has a goroutine recursing without
  a loop until main stops it, and recursive computations preempted with
  their arguments in registers under ABI-R1; it matches gc in both modes
  and `TestPreemption` runs it in the interpreter, both modes, and ABI-R1.
  With D-059 alone it never ended.
- With two goroutines in `fib(60)`, a 1 ms `time.Sleep` wakes about
  10-12 ms late (D-059 alone: never).
- A call costs nothing measurable: `b01_fib` (`fib(37)`, with a goroutine
  added so that it has a scheduler) takes 0.161 s before and after,
  median of 11. The other workloads change by -20% to +6%, most within
  2%, which code layout dominates (`b08_ackermann` -20%, `a02_nested_copy`
  -17%, `b09_crc` +6%, each with run-to-run ranges under 3%). Each
  function's text grows by its 10-byte stub. Programs without a
  scheduler are unchanged.
- `TestPreemptStart` runs a program that ends only if preempted with
  `SIGURG` blocked at `execve` (before the unblock: killed after 20 s)
  and under `RLIMIT_SIGPENDING` 0, where `timer_create` fails with
  `EAGAIN` and the program ends with the fatal error, in both modes.
  Where gc runs under that limit, Aether does not (divergence V-10).
- Code of the overlay files is still never preempted; gc preempts at any
  instruction.

---

## D-061: A terminal UI over the driver, with the standard library alone

**Status:** Accepted (2026-11-28; owner review pending). Written with its
code.

**Context.** Phase 12 adds an interactive front end: choosing a program in
a workspace, reading its source, setting the build flags, following a
build, and moving from a diagnostic to its line. D-013 allows no module
dependency without a decision, and `TestNoProcessStartOutsideToolchain`
allowed `syscall` in one file only, while raw terminal mode needs the
`TCGETS`, `TCSETS`, and `TIOCGWINSZ` ioctls.

**Decision.**
- **Command.** `aether tui [DIR]`, `DIR` defaulting to `.`. Exit status 0
  when the user quits, 2 for a usage error or when standard input or
  output is not a terminal, or `TERM` is unset or `dumb`. The exit codes
  of `check` and `build` are unchanged.
- **Separation.** `internal/tui` imports `internal/diag` and no other
  Aether package (`TestTUIIsSeparate`). It compiles through a
  `tui.Runner` that `cmd/aether/tui.go` supplies: `runRequest` calls
  `readSources`, `checkProgram` (shared with `runCheck`), `checkOutput`,
  and `build`, in this process, so a run reports the same sorted
  diagnostics and exit status as the command line that the TUI shows for
  it (`TestTUICheckMatchesCLI`; `TestTUIBuild` compares the executables).
  `buildOptions.progress`, nil for the command line, reports each step of
  `build` (check, emit, each file assembled, link, publish); what `build`
  writes to stderr, such as `-x`'s log, goes to the TUI line by line.
- **Terminal.** Standard library only. `internal/tui/term_linux.go` is the
  second file allowed `syscall`, limited to the ioctls, the termios flags,
  and the signals it names (`syscallAllowed`); elsewhere the TUI reports
  that there is no terminal. It uses the alternate screen, hides the
  cursor, turns off wrapping, and restores all of it and the saved termios
  on every exit, including a panic and `SIGTERM`/`SIGHUP`/`SIGINT`.
  `SIGWINCH` redraws at the new size; under 60x16 it shows only that the
  terminal is too small.
- **Mouse.** Reports of presses and the wheel (modes 1000 and 1006, SGR;
  X10's encoding is decoded too), on unless `AETHER_TUI_MOUSE` is `0` or
  `off` or `TERM` is `linux`, and turned off by `m`, so that the terminal
  can select text, and on every exit. A terminal without reports ignores
  the request. The view records, as it draws, the zones a click or the
  wheel acts on, and a modal's backdrop covers the panes below, so the
  mouse hits what is on the screen; each action is a key's: a click on a
  row does what ⏎ does there, a right click in the explorer what `t` does.
  Each frame rewrites only the rows that changed,
  in a synchronized update. Colors are 24-bit with `COLORTERM=truecolor`,
  else the 256-color palette; `NO_COLOR` and `TERM=linux` use attributes
  only.
- **Runs.** One at a time, on a goroutine; it cannot be cancelled, since
  `check` and `build` have no cancellation, so quitting during a run waits
  for it unless `q` is pressed again, which may leave `build`'s temporary
  work directory behind.

**Alternatives considered.** A TUI library (`bubbletea`, `tcell`) or
`golang.org/x/term`: module dependencies, against D-013, for what about
200 lines of the standard library do. Running the `aether` binary as a
child process and parsing its stderr: it would need `os/exec` outside
`internal/toolchain`, and parse text that `diag.Diagnostic` already
gives as a structure. Running the built program from the TUI: it would
start a process outside `internal/toolchain`, so it is left out.

**Consequences.** The TUI needs no maintenance when a compiler stage
changes, only when `build`'s steps or the CLI flags do. Its rendering is
tested on a cell grid without a terminal; the terminal layer itself (raw
mode, signals) has no automated test.

---

## Phase 0 research notes

Experiments E1–E12 ran in a scratch directory outside the repository on
2026-10-24, on Ubuntu 24.04 (WSL2, kernel 6.6.87), go1.26.1 linux/amd64,
GNU as/ld 2.42. Later experiments ran on the same host with the same tools,
on the dates given in their own notes (E13: 2026-10-25 and 2026-10-26;
E14: 2026-10-27).

- **E1: gc observable behavior.** Program `x := 6; y := 7; println(x*y - 1 + 1)`
  built with gc printed `42` to **stderr**; stdout was empty; exit 0.
  `int64` wraparound: `MinInt64 - 1` printed `9223372036854775807`, and
  `-MinInt64` printed `-9223372036854775808`. Runtime integer division by zero
  printed `panic: runtime error: integer divide by zero` plus a goroutine
  traceback; the built binary exited with **2**, but `go run` reported exit
  **1**. gc binaries contain `.go.buildinfo`, `.note.go.buildid`, and
  `.gopclntab` sections. The gc binary for the `println` program was 1,821,436
  bytes. `go version <file>` printed "not a Go executable" for a non-gc binary
  but **still exited 0**, so its exit status cannot be used as a provenance check.
  `print(1, 2); print(3)` wrote `123` with no separators and no newline, so its
  format differs from `println`'s. The S1 milestone program in
  `docs/ROADMAP.md` was built and run with gc, and its expected output there is
  the observed output.
- **E2: binutils path.** Hand-written assembly using `_start` and the raw
  `exit`/`exit_group` syscalls, with no libc, assembled with `as --64` and
  linked with `ld -static -nostdlib`. The result was a static ELF64 executable
  (4,624 bytes, entry `0x401000`) with no Go sections. Both Intel-syntax and
  AT&T-syntax inputs worked. Dotted symbol names such as `main.main` are accepted.
  Two rebuilds from identical inputs were byte-identical (one trial only, not a
  reproducibility guarantee).
- **E3: `go/types` diagnostics.** With `GoVersion "go1.26"` and gc/amd64 sizes:
  - `x := 1` → `declared and not used: x`
  - `var x int8 = 200` → `... (overflows)`
  - `x / 0` → `invalid operation: division by zero`
  - `x := }` → a parser error with position
  - a valid program → no error.

Experiments E4–E6 ran on 2026-10-24 during the owner review, in the same
environment.

- **E4: S1 case catalog against gc.** Each S1 program listed in
  `docs/SEMANTICS.md` §Subset S1, verified cases, was built with
  `go build` (go1.26.1) and executed. Results:
  - every program exited 0
  - every program wrote nothing to stdout
  - all output went to stderr
  - the expected outputs recorded in `SEMANTICS.md` are the observed bytes
- **E5: constant expressions versus run-time arithmetic.** `go build` rejected
  each of the following, while the equivalent run-time arithmetic on variables
  wrapped in E4:
  - `x := 9223372036854775807 + 1` → "(untyped int constant
    9223372036854775808) … (overflows)"
  - `const c int = 9223372036854775807; x := c + 1` → "c + 1 (constant
    9223372036854775808 of type int) overflows int"
  - `const c = -9223372036854775807 - 2; x := c` → "(untyped int constant
    -9223372036854775809) … (overflows)"

  An untyped constant whose *intermediate* value exceeds `int64`
  (`9223372036854775807*4 - 3*9223372036854775807`) was accepted, and its
  exact value was printed (E4 case S1-05).
- **E6: binutils reproducibility and identity.** The same `.s` input was
  assembled and linked:
  - in two directories with different absolute paths
  - under two different input file names

  Both pairs of executables were byte-identical. There was no `FILE` symbol
  (the input had no `.file` directive), no `.note`/build-id section, and no
  `.comment` section, so `ld` adds no build-id by default here.
  `as --version` printed `GNU assembler (GNU Binutils for Ubuntu) 2.42`, and
  `ld -v` printed `GNU ld (GNU Binutils for Ubuntu) 2.42`.

Experiments E7–E11 ran on 2026-10-24 during the pre-Phase 1 audit, in the same
environment.

- **E7: gc run-time division and `println` behavior.** gc-built binaries,
  run directly:
  - **Division.** With `lo := MinInt64; m1 := -1`, `println(lo/m1, lo%m1)`
    printed `-9223372036854775808 0` and exited 0, so there was no panic.
    `7/2, -7/2, 7/-2, -7/-2` printed `3 -3 -3 3`, and
    `7%2, -7%2, 7%-2, -7%-2` printed `1 -1 1 -1`.
  - **Division by zero.** `z := 0; println(1, 1/z)` printed only the panic
    message (`panic: runtime error: integer divide by zero`) and exited 2.
    Nothing from `println` appeared, so all arguments are evaluated before any
    output. `5 % z` gave the same panic message and exit 2.
  - **Write errors.** The S1-03 program run with stderr closed (`2>&-`) or
    redirected to `/dev/full` exited 0.
- **E8: `go/types` probes** (`GoVersion "go1.26"`, gc/amd64 sizes, no
  importer):
  - **Program-level rules.**
    - `package main` with no declarations: no error.
    - `package foo` with `func main`: no error.
    - `var main = 1`: "cannot declare main - must be func".
    - `func main() int`: "func main must have no arguments and no return
      values".
    - `func init() {}`: no error.
  - **Imports.** `import "fmt"` without an importer: "could not import fmt
    (Config.Importer not installed)".
  - **`println` argument types.** `println(0, -0, x, 1+2, 'a', 1.0)` recorded
    argument types `int int int int rune float64`.
    `println(9223372036854775808)`: "… (overflows)".
  - **Float literals as `int`.**
    - `var x int = 1.0`: the literal is recorded as type `int`, kind `Int`,
      value 1.
    - `const c = 2.5 * 2` used as `int`: type `int`, kind `Int`, value 5.
  - **Redeclaration.** In `a, b := 1, 2; a, c := 3, 4`, the second `a` appears
    in `Info.Uses` and not in `Info.Defs`; `c` appears in `Defs`. gc prints
    `3 2 4` (case S1-10).
- **E9: gc program rules, process dependencies, tool environment, runtime
  file layout.**
  - **Missing `main`.** `go build` of `package main` with no `main` failed
    (exit 1): "function main is undeclared in the main package".
  - **`os/exec` dependencies.** `go list -deps` showed that `os/exec` is a
    transitive dependency of `go/importer` and `go/build`. It is not a
    dependency of `go/parser`, `go/ast`, `go/token`, `go/types`,
    `go/constant`, `go/format`, `embed`, `os`, or `path/filepath`.
  - **Tool environment and output names.** `as` and `ld` ran correctly under
    `env -i LC_ALL=C` (an otherwise empty environment). Linking the same
    object to two different output file names gave byte-identical
    executables. `/usr/bin/as` and `/usr/bin/ld` are symlinks to real ELF
    binaries (`x86_64-linux-gnu-as`, `x86_64-linux-gnu-ld.bfd`).
  - **Runtime file layout.** In a scratch module, a GAS-syntax file
    `internal/amd64/rt/start.s` (a subdirectory with no Go files), embedded
    from package `internal/amd64` with `//go:embed rt/*.s`, worked with
    `go build ./...`, `go vet ./...`, and `go test ./...`. The same file placed
    directly in the Go package directory made `go build` fail, because Go's own
    assembler rejected it.
- **E10: x86-64 behavior the backend must work around.** Static programs
  assembled and linked with GNU `as`/`ld`:
  - `idivq` with `rax = MinInt64` (sign-extended by `cqto`) and divisor `-1`
    killed the process with SIGFPE ("Floating point exception", shell exit
    status 136 = 128 + 8).
  - `shlq %cl, %rdi` with `rdi = 5` and `cl = 64` left `rdi` unchanged (exit
    status 5). The shift count is masked, so the hardware does not produce
    Go's result for a count of 64, which is 0.
  - These all produced exactly the results gc produced for the same Go
    expressions (exit status 0 from a self-checking program):
    - `negq` of `MinInt64` gives `MinInt64`
    - `imulq` of 3037000500 by itself gives `-9223372036709301616` (the low
      64 bits; case S1-04)
    - `addq $1` to `MaxInt64` gives `MinInt64`
- **E11: `go/parser` comment retention.** For a file containing
  `//go:build linux` and `//go:noinline`:
  - mode `SkipObjectResolution` alone retained 0 comments
  - mode `ParseComments | SkipObjectResolution` retained both

E12 was gathered during Phase 1 implementation on 2026-10-24, in the same
environment. Unlike E1–E11, its findings came from the repository's own tests.

- **E12: classification edge cases found by Phase 1 testing.**
  - **`func main() ()`.** gc accepts an empty result list on `main` (exit 0),
    as the spec does, but `go/types` reports "func main must have no arguments
    and no return values". `go/types` (`resolver.go`) tests the result list
    for nil, while gc's `types2` tests its length. The gate's pre-check
    therefore rejects an empty result list on `main` or `init` as
    `unsupported` (`empty-result-list`), so valid Go is not classified as
    invalid.
  - **`func main()` without a body.** The spec allows a body-less function
    declaration ("provides the signature for a function implemented outside
    Go"), and `go/types` accepts it. gc reports "missing function body"
    because no assembly is supplied. Aether classifies it as `unsupported`
    (`function-without-body`). This was found by fuzzing: the gate had treated
    it as impossible and reported an `internal` error.
  - **Uses of package-level declarations.** Package-level `var` and `const`
    declarations are rejected, but they still type-check, so `main` can refer
    to them. The GOROOT sweep found three programs (`func5.go`, `method7.go`,
    `simassign.go`) where the gate reported such references as `internal`.
    They are now `unsupported` (`package-level-declaration`).
  - **`var main = 1`.** `go/types` reports "cannot declare main - must be func"
    and leaves `main` out of the package scope. The program-level "main is
    undeclared" check therefore runs only when type checking succeeded.
  - **Valid Go confirmed with gc.** Every corpus case expected to be accepted
    or `unsupported` was built with gc (go1.26.1) and is valid Go, except
    where its `// aether:gc` header records otherwise. These forms are valid
    Go that S1 rejects:
    - `var x int = 0i`, `var x int = 'a'`
    - `const ( a = 1; b )`
    - `(x) = 2`
    - `var _ = 1`
    - `select {}`
    - `for range 3 {}`
    - `package lib` with or without `func main`

    The cgo case is not built.

- **E13: Phase 4 design gate (2026-10-25 and 2026-10-26).** Run outside
  the repository, on the same host (overcommit mode 0, 11.5 GiB RAM, 3 GiB
  swap).
  - **ABI-S0 prototype** (hand-written assembly): the results under D-011.
  - **`mmap` flags.** The committed runtime passes `0x20022`, which `strace`
    decodes as `MAP_PRIVATE|MAP_ANONYMOUS|MAP_STACK`; the prototype passed
    `0x24022`, which adds `MAP_NORESERVE`. Both values match the kernel
    headers and Go's `syscall` constants.
  - **Overcommit mode 0.** An ordinary private anonymous mapping of 14 GiB
    succeeded and 16 GiB failed with `ENOMEM`; with `MAP_NORESERVE`, 1024 GiB
    succeeded. `/proc/<pid>/smaps` showed `VmFlags` `ac` for the first and
    `nr` for the second, and showed that the kernel can merge such a mapping
    with an adjacent one.
  - **gc behavior** (go1.26.1): the results under D-023; unbounded recursion
    prints `runtime: goroutine stack exceeds 1000000000-byte limit`, then
    `fatal error: stack overflow` and a traceback, and exits 2; a recursive
    call of `main()` builds and runs.
  - **`print` format** (gc, 2026-10-26): a program with
    `var u uint8 = 255`, `var i8 int8 = -128`, and
    `print(true, -1, false, u, i8); println(); print(); println(true, u, i8)`
    wrote exactly `true-1false255-128\ntrue 255 -128\n` to stderr, nothing to
    stdout, and exited 0.
- **E14: gc's stack-overflow output (2026-10-27).** Same host and tools. A
  program printing `println(1, 2)` and `println(true)`, then calling
  `println(r(0))` where `r(n)` returns `r(n+1) + 1`, built with gc (go1.26.1):
  stderr began with exactly `1 2\ntrue\n`, followed by
  `runtime: goroutine stack exceeds 1000000000-byte limit`, a `runtime: sp=…`
  line, and `fatal error: stack overflow` (its fifth line), then a
  traceback; stdout was empty; exit status 2. The run took about 4 s with a
  maximum resident set of about 1 GB, so each such gc program is expensive.

**Sources consulted:**
- Local Go 1.26.1: `doc/go_spec.html`, `doc/go_mem.html` ("Version of June 6,
  2022"), `src/cmd/compile/README.md`, `src/cmd/compile/abi-internal.md`,
  `src/runtime/HACKING.md`, `test/README.md`, and `go doc` for `go/types`,
  `go/parser`, `go/ast`, `go/constant`.
- `golang.org/x/tools@v0.49.0/go/ssa/doc.go` (module cache).
- The System V AMD64 psABI LaTeX source from
  `gitlab.com/x86-psABIs/x86-64-ABI`, master at commit `e1ce0983`
  (2025-03-12), files `low-level-sys-info.tex` and `kernel.tex`. The rendered
  PDF was not consulted.
- `man 5 elf`, `man 2 syscall`, `/usr/include/x86_64-linux-gnu/asm/unistd_64.h`.

**Not consulted:** the ELF gABI specification text (only `elf(5)` was checked);
the Intel SDM (instruction encoding is delegated to GNU `as` per D-008); gc runtime GC and
stack-growth source in detail (deferred to D-010 and D-011).
