# Decision register

This register records the architectural decisions behind Aether: what was
decided, why, and what it costs. Code and other documents refer to entries by
ID. If another document disagrees with an entry here, this register wins and
the other document is wrong.

An entry is **Accepted** (in force), **Rejected** (kept so it is not
reconsidered without new evidence), or **Superseded** (replaced by a later
entry, which says what it changes). A change to an accepted decision needs a
new entry. Measurements cited here are recorded in full under
[`benchmarks/`](benchmarks/). Experiments `E1`–`E14` are summarized in
[Research notes](#research-notes) at the end.

| ID | Title | Status |
|----|-------|--------|
| D-001 | Reuse `go/parser` for the frontend | Accepted |
| D-002 | Reuse `go/types` and `go/constant` for type checking | Accepted |
| D-003 | Explicit subset gate and diagnostic classes | Accepted |
| D-004 | Aether's own typed CFG IR, load/store form first | Accepted |
| D-005 | Reference interpreter for the IR | Accepted |
| D-006 | SSA by slot promotion after lowering | Accepted |
| D-007 | Executable path: GNU assembly, `as`, `ld` | Accepted |
| D-008 | GNU `as`/`ld` as the long-term encoding and linking path | Accepted |
| D-009 | Aether's own minimal runtime; no gc runtime, no libc | Accepted |
| D-010 | Memory management and garbage collection | Accepted; collector chosen by D-046 |
| D-011 | Stack calling convention ABI-S0 | Accepted; `-O0` only since D-031 |
| D-012 | Initial subset S1 | Accepted |
| D-013 | Dependency policy | Accepted |
| D-014 | gc as the testing oracle | Accepted |
| D-015 | Go version and module | Accepted |
| D-016 | Packages only when code needs them | Accepted |
| D-017 | Reuse `golang.org/x/tools/go/ssa` as the IR | Rejected |
| D-018 | CLI exit codes and diagnostic output | Accepted |
| D-019 | `func main() ()` is `unsupported` | Accepted |
| D-020 | `func main()` without a body is `unsupported` | Accepted |
| D-021 | The S1 IR and its contract | Accepted; extended by D-023 |
| D-022 | The first backend, runtime interface, and `aether build` | Accepted |
| D-023 | The S2 IR extension | Accepted |
| D-024 | Strict left-to-right evaluation order | Accepted |
| D-025 | SSA form: φ and the SSA invariants | Accepted |
| D-026 | Register allocation (experiment RA-0) | Accepted; shipped by D-027 |
| D-027 | `aether build` promotes to SSA and allocates registers | Accepted |
| D-028 | `-O0` selects the slot-based backend | Accepted |
| D-029 | Instruction selection for comparisons, branches, and constants | Accepted |
| D-030 | Register calling convention ABI-R1 | Accepted; shipped by D-031 |
| D-031 | `aether build` uses ABI-R1; `-O0` keeps ABI-S0 | Accepted |
| D-032 | Floating point | Accepted |
| D-033 | String constants | Accepted |
| D-034 | Arrays and structs in memory objects | Accepted |
| D-035 | Pointers and heap memory | Accepted |
| D-036 | Slices | Accepted |
| D-037 | Strings made at run time | Accepted |
| D-038 | Methods | Accepted |
| D-039 | Func values | Accepted |
| D-040 | Closures | Accepted |
| D-041 | Interfaces, type assertions, and type switches | Accepted |
| D-042 | Maps | Accepted |
| D-043 | Defer, panic, and recover | Accepted |
| D-044 | Named results | Accepted |
| D-045 | Generics by monomorphization | Accepted |
| D-046 | A conservative mark-sweep collector | Accepted |
| D-047 | Allocations that hold no pointer | Accepted |
| D-048 | Goroutines, channels, and the scheduler | Accepted; preemption added by D-059, D-060 |
| D-049 | Packages, the standard library, and conformance | Accepted |
| D-050 | Interface checks at run time for `internal/reflectlite` | Accepted |
| D-051 | One system-call primitive and the environment for `os` | Accepted |
| D-052 | Instances of another package's generic code, hosted | Accepted |
| D-053 | gc's amd64 `Exp` and `Log` in Go, FMA, `GODEBUG`, `math/rand` | Accepted |
| D-054 | gc's `time`, with its timers in the scheduler | Accepted |
| D-055 | Range over functions, loop variables, embedded interfaces, reflect for the encoders | Accepted |
| D-056 | gc's `syscall`, and a network poller for `net` | Accepted |
| D-057 | `net/http`: weak pointers, cleanups, large arrays, local type arguments | Accepted |
| D-058 | Shared frame cells, scheduler fairness, waiting on descriptors | Accepted |
| D-059 | Cooperative preemption at loop back edges | Accepted |
| D-060 | Preemption at function entries | Accepted |
| D-061 | A terminal UI over the driver | Accepted |
| D-062 | Goroutine stacks released when idle for a collection cycle | Accepted |
| D-063 | Free heap pages kept up to the next cycle's budget | Accepted |
| D-064 | Live ranges split at calls; the `copy` operation | Accepted |
| D-065 | `float64` values in vector registers | Accepted |
| D-066 | Inlining of direct calls | Accepted |
| D-067 | Scalar replacement of frame memory objects | Accepted |
| D-068 | Removal of redundant nil checks | Accepted |

---

## D-001: Reuse `go/parser` for the frontend

**Status:** Accepted.

**Decision.** Parse with `go/parser` into `go/ast`, mode
`ParseComments | SkipObjectResolution`, with `go/token.FileSet` positions.
`ParseComments` is required because without it `//go:` and `//line`
directives are dropped (E11) and the gate could not reject them.

**Why.** Parsing Go is well understood and is not the part that makes Aether
an independent compiler. `cmd/compile/internal/syntax` is internal and may not
be copied.

**Consequences.** Aether does not own its parser, and documentation says so.
Syntax errors are worded by `go/parser`. `go/ast` must not leak past lowering,
so the frontend stays replaceable.

**Revisit when** parsing dominates compile time, a `go/parser` limit blocks a
feature, or owning the frontend becomes a goal.

---

## D-002: Reuse `go/types` and `go/constant` for type checking

**Status:** Accepted.

**Decision.** Type-check with `go/types.Config.Check`, `GoVersion: "go1.26"`,
`Sizes: types.SizesFor("gc", "amd64")`, and consume `types.Info`. Constant
values come from `go/constant`.
- Lowering takes a constant expression's value from
  `types.Info.Types[e].Value`, already converted to the expression's type
  (E8), extracts it exactly, and never recomputes it with machine arithmetic.
- `go/types` is not all of gc's checking. Aether adds the program-level checks
  gc makes elsewhere: `package main` must declare `func main` (E8, E9). They
  run only if type checking succeeded (E12).
- Where `go/types` wrongly rejects valid Go (`func main() ()`, E12), the gate's
  pre-check intercepts the construct first, so valid Go is never `invalid`.
- Aether never imports `go/importer` or `go/build`: both depend on `os/exec`
  and can run the `go` command (E9). The importer is Aether's own loader
  (D-049).

**Why.** `go/types` implements gc's type rules (`types2` is a port of it).
Reimplementing them would take years.

**Consequences.** Compile-time semantics are not Aether's; run-time semantics,
layouts (with the same `Sizes`), and evaluation order are.

---

## D-003: Explicit subset gate and diagnostic classes

**Status:** Accepted.

**Decision.** A default-deny *subset gate* runs between type checking and
lowering: a pre-check on the raw files for constructs that would make
`go/types` fail for the wrong reason, and a typed walk with `types.Info`.
Every diagnostic has exactly one class:

| Class | Meaning | Source |
|---|---|---|
| `invalid` | not valid Go | `go/parser`, `go/types`, Aether's program-level checks |
| `unsupported` | valid Go outside the subset | the gate |
| `internal` | an Aether bug | any later stage |
| `tool` | an external tool missing, unidentified, or failed | the toolchain driver |

**Precedence:** pre-check `unsupported`, then `invalid`, then typed
`unsupported`. In the driver each step runs only if the earlier ones reported
nothing: syntax errors, pre-check, type errors and program-level checks, typed
walk. Later stages report anything the gate should have rejected as
`internal`, never as a silent fallback.

**Why.** One place implements the support matrix in `SEMANTICS.md`, and the
classes let tests tell limitations from bugs.

**Consequences.** The gate and lowering can drift apart; a mismatch shows as an
`internal` error and is a bug with a regression test.

---

## D-004: Aether's own typed CFG IR, load/store form first

**Status:** Accepted. The concrete instruction set is D-021 and D-023.

**Decision.** Program → functions → basic blocks → instructions, each block
ending in exactly one terminator. Instructions produce typed values in
Aether's own types. Locals start as slots accessed by `load` and `store`.
Positions are Aether's (file, line, column), not `token.Pos`. Lowering
serializes side effects into instruction order, and later stages may not
reorder them. The IR has a deterministic printer and a verifier.

**Why.** A load/store CFG is easy to produce, interpret, and check, and SSA can
be built on top of it without touching the frontend. Generating code directly
from the AST would leave no place for an interpreter or optimization.

---

## D-005: Reference interpreter for the IR

**Status:** Accepted.

**Decision.** `internal/interp` executes IR, covering exactly the supported
subset. It is a test oracle with no command and no performance goals.

**Why.** Comparing gc, the interpreter, and native code puts each failure on
one side of the IR boundary, and the interpreter is an executable definition
of the IR that optimization is checked against.

**Consequences.** It must be maintained with the IR. Runtime features it models
differently (it never frees memory; it emulates system calls through the host)
are documented.

---

## D-006: SSA by slot promotion after lowering

**Status:** Accepted (2026-11-05), after a four-part experiment.

**Decision.**
- SSA arrives after control flow and functions work natively (Phase 5).
- It is built after lowering by promoting slots (`ir.Promote`): dominators
  (Cooper–Harvey–Kennedy), φ placement in the iterated dominance frontiers,
  pruned by slot liveness, renaming over the dominator tree (Cytron et al.).
  Lowering is unchanged.
- Both forms live in `internal/ir`, told apart by `Func.SSA`; D-025 is the SSA
  contract.
- The backend consumes SSA IR directly, with no separate machine IR. A φ has a
  location like any value and emits no code; each incoming edge copies its
  operands as one parallel copy, a cycle broken through `%rcx`. Critical and
  parallel edges are split only in the emitted code.

**Evidence.** On the 239-program S2 suite, the interpreter gives identical
results before and after promotion; static machine instructions fell 24.6% and
frame bytes 40.9%, with no function larger. Permanent tests
(`TestNativePhiCopies`, `TestNativePhiEdges`, `TestNativePhiLoopExit`,
`TestNativeSSASuite`) catch the φ-lowering bugs planted during the experiment.

---

## D-007: Executable path: GNU assembly, `as`, `ld`

**Status:** Accepted; extended by D-008.

**Decision.** The amd64 backend emits GNU assembly in AT&T syntax. The driver
runs `as --64` on it and on the runtime's assembly (D-009), then
`ld -static -nostdlib` with entry `_start`. No libc, C compiler, or Go
toolchain in the build path.

**Why.** It is the smallest route to an executable and keeps the output
readable. Emitting C would hand instruction selection and register allocation
to gcc; Go assembly would bring gc's toolchain into the build. AT&T syntax
avoids GAS's Intel-mode ambiguity between symbols and register names.

---

## D-008: GNU `as`/`ld` as the long-term encoding and linking path

**Status:** Accepted (owner review, 2026-10-24).

**Decision.**
1. GNU `as` and `ld` are the initial and potentially permanent encoding and
   linking tools.
2. Aether owns instruction selection, register allocation, stack layout,
   calling convention, assembly emission, symbol naming, data layout, the
   runtime, and the semantics of the generated program.
3. `as` only turns Aether's assembly into ELF objects; `ld` only links them
   into a static executable.
4. No in-house assembler, ELF writer, or linker without a concrete requirement,
   recorded as a superseding decision.

**Tool requirements** (binding on `internal/toolchain`): identify the tools
before use (GNU, x86-64 ELF), report any failure as a `tool` diagnostic naming
the tool, path, version line, and stderr, record the versions under `-x`, and
build reproducibly: absolute tool paths, fixed arguments, the environment
`LC_ALL=C` only, a fresh work directory with fixed relative names, and no
paths, timestamps, or build-ids in the output.

**Why.** Every decision that determines the generated program stays with
Aether. An encoder and ELF writer would be large and would change no semantic
decision.

**Revisit when** `as`/`ld` dominate compile time, a needed platform lacks
binutils, hermetic builds become a requirement, or something cannot be
expressed through GAS.

---

## D-009: Aether's own minimal runtime; no gc runtime, no libc

**Status:** Accepted. Later runtime features are decided in their own entries.

**Decision.** Aether ships its own runtime in hand-written GNU assembly
(`internal/amd64/rt/*.s`), with raw Linux system calls: start-up, printing,
panics, and later the heap, goroutines, and preemption. gc's runtime is not
used: it assumes gc's ABI (R14 as `g`, X15 zero), its linker metadata
(`.gopclntab`), and its scheduler model.

**Printing.** `println` output goes to fd 2 with `write`, continuing short
writes and retrying `EINTR`; other write errors are ignored, as gc ignores them
(E7).

**Stack** (amended at the Phase 4 design gate, E13). `_start` maps one stack
of S = max(256 MiB, `aether.mainstack`) bytes and the generated code enforces
its bound:
- `total` = 4096 + round_up(S + 4096, 4096); `mmap(NULL, total,
  PROT_READ|PROT_WRITE, 0x20022, -1, 0)` (`MAP_PRIVATE|MAP_ANONYMOUS|MAP_STACK`,
  deliberately without `MAP_NORESERVE`); `mprotect` of the lowest page to
  `PROT_NONE`.
- [base, base+4096) is the guard page; [base+4096, base+8192) a 4096-byte
  reserve; the limit `L` = base + 8192; frames use [L, top).
- `_start` stores `L` in `aether.stacklimit` **before its first call into
  Aether code** (otherwise every check would pass), sets `%rsp` to `top`, calls
  `main.init` and `main.main`, then `exit_group(0)`.
- A failed prologue check jumps to `aether.stackoverflow`: `fatal error: stack
  overflow`, exit 2 (V-2). A failed mapping: `fatal error: cannot allocate the
  main stack`, exit 2 (V-1).

**Why no `MAP_NORESERVE`.** Neither choice guarantees physical memory. Under
the default overcommit mode, a normal mapping larger than RAM plus swap is
refused at start (a clean V-1), while `MAP_NORESERVE` would defer the failure
to a later kill. At 256 MiB the flag changes nothing on a normal host.

**Limits** (documented, not handled): running out of memory while stack pages
are first written can kill the program without a message; a guard-page fault
means a compiler or runtime bug; a small `ulimit -v` makes every program fail
at start.

---

## D-010: Memory management and garbage collection

**Status:** Accepted. Phase 7 used a non-collecting bump allocator; the
collector is D-046.

**Decision (Phase 7).** A 64 GiB `MAP_NORESERVE` heap reserved on the first
allocation, handing out 8-byte-aligned zeroed blocks and never freeing; one
fixed address, `aether.zerobase`, for zero-size allocations; `fatal error:
runtime: out of memory` when the reservation is used up. The interpreter
allocates the same way. The options then left open were a conservative
mark-sweep collector or a precise one, which would need stack maps.

---

## D-011: Stack calling convention ABI-S0

**Status:** Accepted (2026-10-26). Since D-031 it is the convention of
`aether build -O0` only; ABI-R1 keeps its frame chain, stack check, and
caller-saved registers.

**Decision.** Calls between Aether-compiled functions are direct calls to their
symbols. There is no foreign (System V) boundary.
- **Words.** Each argument and result is one 8-byte word in canonical form
  (D-023).
- **Outgoing area.** A caller reserves A = 8·max(P+R) bytes over its call
  sites at the bottom of its frame. Size = round_up(8·(slots + values) + A,
  16) ≤ 2³⁰; a larger frame is an internal error.
- **Offsets.** The caller stores argument i at `8i(%rsp)` and reads result j
  from `8(P+j)(%rsp)`; the callee sees them at `16+8i(%rbp)` and
  `16+8(P+j)(%rbp)`.
- **Caller** never moves `%rsp` after the prologue, copies every result into a
  value cell before its next call, and assumes nothing about argument words
  after the call. **Callee** writes every result word before `ret`.
- **Alignment.** `%rsp` ≡ 0 (mod 16) at every call.
- **Registers.** The callee preserves only `%rbp` and `%rsp`. The direction
  flag is clear at entry and exit. The frame-pointer chain is mandatory.
- **Prologue**, before anything is written below the return address:

  ```
  f:  movq  aether.stacklimit(%rip), %rax
      addq  $Size+8, %rax
      cmpq  %rax, %rsp
      jb    aether.stackoverflow
      pushq %rbp
      movq  %rsp, %rbp
      subq  $Size, %rsp      # omitted when Size is 0
  ```

  `%rax` is free at entry, since nothing is passed in registers. The epilogue
  is `movq %rbp, %rsp; popq %rbp; ret`.
- **Runtime helpers** keep their own, stricter interface (`ARCHITECTURE.md`
  §Runtime integration boundary), and each states its stack use below `%rsp`.

**Why the check is exact.** Invariant I: `%rsp` ≥ L at every call into Aether
code (`_start` calls with `%rsp` = top ≥ L). The call writes the return address
at no less than L − 8, inside the reserve, so the callee's entry `%rsp` is E ≥
L − 8. Its lowest write is E − 8 − Size, so the requirement is E ≥ T = L + Size
+ 8, which is what the check tests (the check itself touches no stack). After
the prologue `%rsp` = E − 8 − Size ≥ L, and the body never moves `%rsp`, so I
holds for every call it makes. There is no wraparound: L < 2⁴⁷ and Size + 8 <
2³¹. Below L only the return address (8 bytes), the helpers (`printint` 56
bytes), and `aether.stackoverflow` (24 bytes) write, all within the 4096-byte
reserve.

**Why.** The smallest convention that supports parameters, any number of
results, and recursion with a backend that keeps no value in a register across
instructions; overflow becomes a clean error for any frame size. System V has
only two return registers; Go's ABIInternal presupposes gc's runtime.

**Evidence.** E13: a hand-written prototype recursed to a depth of one million
correctly, and overflowed cleanly with small and 1 MiB frames, where removing
the check gave SIGSEGV.

---

## D-012: Initial subset S1

**Status:** Accepted (owner review, 2026-10-24, with clarifications).

**Decision.** S1 is defined in `SEMANTICS.md` §Subset S1: one file of
`package main`, no imports, only `func main()`, `int` locals and constants,
assignment, `+ - *`, unary `+ -`, nested blocks, and `println` of `int`.
Binding clarifications:
- `println` is supported as a compiler builtin, writing to stderr as gc does
  (E4), without promising it stays in Go.
- S1 follows the spec for wraparound, constants, evaluation order, and type
  checking. Constant semantics are never inferred from run-time arithmetic: a
  constant that does not fit `int` is `invalid` even where variables would wrap
  (E5).
- Constant expressions are subject to S1's literal and operator rules, so
  `var x int = 1.0` is rejected though `go/types` records it as `int` 1 (E8).
- Short variable redeclaration is an assignment to the existing variable, as
  `types.Info.Uses` records it (E8; case S1-10).
- The blank identifier and package names other than `main` are unsupported.

**Why these limits.** The output is observable without imports. `/` and `%`
were left out because a zero divisor needs the panic path, and
`MinInt / -1` must not fault although x86 `idiv` does (E7, E10). Shifts were
left out because x86 masks the count (E10). Wraparound was included on purpose,
to test that signed overflow is never treated as undefined.

---

## D-013: Dependency policy

**Status:** Accepted.

**Decision.**
- Compiler code uses the Go standard library only. Any module dependency needs
  an entry here with its purpose, alternatives, and consequences.
- The build path runs only GNU `as` and `ld` (D-007). The Go toolchain never
  compiles the input program.
- Tests may use the Go toolchain as an oracle, `readelf`, `nm`, and `objdump`
  for inspection, and GNU `as`/`ld` to rebuild executables independently for
  the provenance checks.
- `go/importer` and `go/build` must not be imported (E9).

**Why.** Reusing standard-library packages is still reuse and is documented
(D-001, D-002); third-party modules would spread that without review.

---

## D-014: gc as the testing oracle

**Status:** Accepted.

**Decision.** gc at a recorded version is the semantic oracle. Reference
programs are built with `go build` and run, never with `go run`, which reports
exit status 1 for a program that exited with 2 (E1). Tests compare stdout,
stderr, and exit status, with normalization only for divergences listed in
`SEMANTICS.md`. Behavior the spec leaves unspecified is not compared without
marking it. Details are in `TESTING.md`.

---

## D-015: Go version and module

**Status:** Accepted.

**Decision.** Aether is written in, and targets the language version of, Go
1.26. `go.mod` has `go 1.26`, module path `github.com/stevenstank/aether`, and
no `require` or `toolchain` lines. It was created with the first code, in
Phase 1.

---

## D-016: Packages only when code needs them

**Status:** Accepted.

**Decision.** A package is created only when it has real code and tests.
Everything except the command is under `internal/`. Architecture-specific code
lives under a per-target directory. Shared abstractions, such as a target
interface, are extracted only when a second user exists.

---

## D-017: Reuse `golang.org/x/tools/go/ssa` as the IR

**Status:** Rejected.

Its own documentation says the form "is not intended for machine code
generation". It is a third-party dependency (D-013), and adopting it would hand
Aether's middle end to another project.

---

## D-018: CLI exit codes and diagnostic output

**Status:** Accepted (Phase 1).

**Decision.**

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | `invalid` |
| 2 | usage error |
| 3 | `unsupported` |
| 4 | `internal` |
| 5 | `tool` |

- With diagnostics of several classes, the code follows the precedence
  `internal`, `tool`, `invalid`, `unsupported`.
- Diagnostics and usage errors go to stderr; only `aether help` writes to
  stdout; a successful `check` prints nothing.
- Each diagnostic is one line, `file:line:col: class: message`, with
  ` [feature]` for `unsupported`, sorted by position, then class, feature, and
  message. Positions ignore `//line` directives: the frontend re-parses with the
  directives blanked out (same length) to get real positions for syntax errors.
- Usage errors: no or unknown command, no input, an unknown flag, a file not
  ending in `.go`, an unreadable input.
- A panic anywhere in the pipeline is recovered and reported as `internal`.
- `aether build` (D-022) adds exit 5 for `as`/`ld` problems and exit 2 for
  failures of its own file operations.

**Consequences.** The codes, streams, and format are a contract; changing them
needs a superseding entry.

---

## D-019: `func main() ()` is `unsupported`

**Status:** Accepted.

An empty result list on `main` or `init` is valid Go and gc builds it, but
`go/types` rejects it because it tests the list for nil rather than empty
(E12). The gate's pre-check rejects it as `unsupported` (`empty-result-list`)
before type checking, so valid Go is never classified `invalid`. Accepting it
would mean suppressing a `go/types` error by matching its message.

---

## D-020: `func main()` without a body is `unsupported`

**Status:** Accepted.

The spec allows a body-less declaration for a function implemented outside Go;
`go/types` accepts it and gc rejects it only because no assembly is supplied.
The gate rejects it as `unsupported` (`function-without-body`), and the corpus
records gc's verdict with `// aether:gc invalid`. Fuzzing found it as an
`internal` error first (E12). A body-less `func init()` is invalid Go and
classified `invalid`.

---

## D-021: The S1 IR and its contract

**Status:** Accepted (Phase 2). Its one type, its "no branches" rule, and its
`println` operand rule were extended by D-023.

**Decision.**
- Program → functions → slots and blocks → instructions; the entry is `main`,
  whose entry block is `Blocks[0]`.
- Slots are declared on the function, not made by an `alloc` instruction. A
  slot has no initial contents: lowering stores the zero value of `var x int`
  explicitly, and the verifier rejects a load not preceded by a store.
- Instructions with results are values `vN`, numbered in creation order.
- Operations: `const`, `load`, `store`, `add`, `sub`, `mul`, `neg`, `println`,
  `ret`. Arithmetic wraps modulo 2⁶⁴ and never traps.
- `println` is one instruction whose operands are already-evaluated values; the
  backend expands it into runtime calls. So the rule that all arguments are
  evaluated before any output (E7) is part of the instruction's meaning, not
  of instruction order.
- Positions are a line and column on every slot and instruction, with the file
  once per function. There are no synthetic positions.
- No `aether run-ir` command: tests run the interpreter in-process.

---

## D-022: The first backend, runtime interface, and `aether build`

**Status:** Accepted (Phase 3).

**Decision.**
- **Backend.** Every slot and value has its own 8-byte `%rbp`-relative cell;
  each instruction loads its operands into `%rax`, computes, and stores the
  result. Frames are rounded to 16 bytes and limited to 1 GiB; a larger frame
  is an internal error, never wrong assembly. This is still the `-O0` backend
  (D-028).
- **Main stack.** The backend emits `aether.mainstack`, the bytes `main.main`
  needs; `_start` maps a stack of that size (later at least 256 MiB, D-009)
  with a guard page. Before this fix (F1), a frame larger than the process
  stack built and then crashed. Deriving a bound from `RLIMIT_STACK` was
  rejected.
- **Runtime helpers** `aether.printint` (argument in `%rdi`), `aether.printsp`,
  and `aether.printnl`: `%rsp` aligned at the call, `%rbx`, `%rbp`,
  `%r12`–`%r15` preserved, everything else clobbered.
- **Tools** are found on `PATH`, which is also the override; `as --version`
  must start with `GNU assembler` and name an `x86_64-` target, `ld -V` must
  start with `GNU ld` and list `elf_x86_64`. A tool that exits 0 without
  writing its output has failed.
- **`aether build [-x] [-work] -o OUT FILE.go`.** `-o` is required. The program
  is checked and emitted before any tool runs or any work directory exists.
  The executable is copied next to `OUT`, made mode 0755, and renamed over it
  only on success. A directory, symbolic link, other non-regular file, or the
  input itself as `OUT` is a usage error.

---

## D-023: The S2 IR extension

**Status:** Accepted (2026-10-26, introduced in stages through Phase 4).

**Decision.**
- **Ordinary functions keep values block-local.** Anything crossing blocks goes
  through a slot. (SSA functions differ, D-025.)
- **Types.** `bool`, `i8`, `i16`, `i32`, `i64`, `u8`, `u16`, `u32`, `u64`, and
  `tuple`, which only a multi-result `call` has. `int` is `i64`, `uint` and
  `uintptr` `u64`, `byte` `u8`, `rune` `i32`. Signedness belongs to the type.
- **Canonical form.** Every value is 64 bits: signed types sign-extended,
  unsigned zero-extended, `bool` 0 or 1. A `const` holds the canonical pattern
  and must be in range for its type. Every operation on a narrow type produces
  the canonical form of its exact result modulo 2^width.
- **Terminators.** `jump`, `branch v` (`bool`), `ret v…`, `panic K` with K from
  a closed set (later entries add kinds).
- **Operations.** Comparisons `eq ne lt le gt ge` and `not`; `add sub mul neg`;
  `and or xor andnot com`; `div rem` (truncating; `Min / -1 = Min`, `Min % -1 =
  0`; precondition: nonzero divisor); `shl shr` (unsigned count; a count at or
  above the width gives 0 or the sign fill); `conv`; `param` (entry block
  only); direct `call`; `extract i` of a tuple; `gload`, `gstore`; `print` and
  `println` of any integer type or `bool`.
- **Explicit checks.** Lowering guards division by zero and negative signed
  shift counts with a compare, a branch, and a block ending in `panic K`, so
  every operation is total on valid IR. The interpreter reports a violated
  precondition as an interpreter error, never as a Go panic.
- **Tuples.** A multi-result call's results go to R value cells right after the
  call; `extract` must be in the call's block.
- **Globals** start at zero. A synthetic `Init`, emitted as `main.init` and
  called by `_start` before `main.main`, runs initializers in
  `types.Info.InitOrder`. It exists only when some package variable has an
  initializer, it may call `main`, and nothing may call it.

**Verifier invariants** added: every block reachable (lowering removes dead
code); targets are blocks of the function; operand types exact; definite
assignment as a forward "must be stored" dataflow (entry in = ∅, other blocks
start with all slots, out = in ∪ stored, in = ∩ of predecessors' out, iterated
to the greatest fixed point); constants in range; `param`, `ret`, `call`,
`extract`, globals, and panic kinds valid.

**Interpreter.** An explicit frame stack, never a Go call per IR call, so its
Go stack does not grow with IR depth. `MaxDepth` = 100,000 frames; a call
beyond it writes `fatal error: stack overflow` and exits 2, as natively.
Overflowing programs are compared by the overflow rule of `SEMANTICS.md` V-2.

**Why.** Block-local values avoid needing dominators before SSA exists.
Signless types were rejected because Go types carry signedness. Trapping
operations were rejected so every check is visible in the CFG.

---

## D-024: Strict left-to-right evaluation order

**Status:** Accepted (2026-11-03).

**Decision.** Lowering evaluates operands strictly left to right, with calls,
panics, and global accesses in that order in the IR. `&&` and `||`
short-circuit. No later pass may reorder a call, a panic check, or a global
access relative to another. Lowering is not changed to match gc, which
evaluates a statement's calls first (V-4).

**Why.** gc's order is an implementation choice that may change; the spec
allows both, and a fixed left-to-right order is easy to state and check.

**Consequences.** Differential tests avoid statements whose result depends on
the difference. `TestGlobalReadOrder` and related tests pin Aether's order.

---

## D-025: SSA form: φ and the SSA invariants

**Status:** Accepted (2026-11-05).

**Decision.**
- SSA and ordinary functions share `internal/ir`; `Func.SSA` marks SSA
  functions, a program may mix them, and the printer writes `ssa` after the
  signature.
- An edge is a block and a target index of its terminator, `ir.Edge{From,
  Index}`, printed `bN.I`. A φ takes one value **per incoming edge**, not per
  predecessor, so parallel edges (a `branch` with the same target twice) work.
- `vN = phi T, bA.I: vX, bB.J: vY` yields the value for the edge control came
  in on. All φs of a block take their values together, reading each operand as
  it was at the end of the edge's source.
- SSA is pruned, with no `undef`: φs are placed only where a slot is live, and
  definite assignment guarantees a value on every edge.

**Invariants of an SSA function** (beyond the ordinary ones):
1. No slots, loads, or stores.
2. Value numbers unique in the function.
3. Each non-φ operand is defined earlier in the same block or in a strictly
   dominating block. A tuple is used only by `extract` in the call's block.
4. φs come first in their block; the entry block has none.
5. A φ's edges are exactly the edges into its block from reachable blocks, each
   once, ordered by source block ID, then target index.
6. The value for edge `bP.I` is defined in a block dominating `bP` (it may be
   a φ of the same block, or the φ itself).
7. A φ has a value type (not `tuple`), and all its values have it.
8. No edge enters the entry block; `param` stays there.

If the CFG itself is malformed, those errors are reported and the dominance
checks are skipped. An SSA function without φ is valid.

**Why.** Matching φ operands to predecessor order would let a CFG edit change
their meaning silently; one operand per predecessor would force promotion to
rewrite the CFG; a second IR package would duplicate the printer, verifier,
and interpreter; `undef` would add a value with no meaning.

---

## D-026: Register allocation (experiment RA-0)

**Status:** Accepted (2026-11-06); shipped by D-027.

**Decision.** Allocate on the SSA IR, with the assignment kept in
`internal/amd64` (`regalloc.go`), no machine IR:
- greedy coloring in dominator-tree preorder over SSA liveness, with
  spill-everywhere when a function's pressure exceeds the registers;
- 11 allocatable registers: `%rbx`, `%rsi`, `%rdi`, `%r8`–`%r15`; `%rax`,
  `%rcx`, `%rdx` stay scratch so the division, shift, φ-cycle, and prologue
  sequences are unchanged;
- values live across a call, and tuples, stay in cells;
- φs become parallel copies between locations;
- `checkAllocation`, an independent checker that tracks register contents
  forward and shares no code with the allocator.

**Evidence** (`benchmarks/2026-11-06-ra0/REPORT.md`). Against SSA without
registers, dynamic memory operations fell 50–99.8% on the workloads and CPU
time 18–70% on all nine. Every criterion set before the experiment was met,
including permanent tests that catch each planted allocation bug.

---

## D-027: `aether build` promotes to SSA and allocates registers

**Status:** Accepted (2026-11-06). Its "no flag" clause is superseded by D-028.

**Decision.** `emitProgram` (`cmd/aether/build.go`) promotes each function with
`ir.Promote` and emits with registers, checking every allocation. A failure is
an `internal` diagnostic.

**Size limits.** A function with more than 10,000 IR instructions, or with
blocks × slots over 1,000,000, stays slot-based; one with more than 2,000 values
after promotion gets no registers. These paths are slower and otherwise
correct. The limits exist because a first version without them ran out of
memory on a generated function of 1.1 million constants and took the test
machine down. Spilling was also changed from a rescanning loop to one forward
pass (1 min 49 s to 171 ms on a function at the limit).

**Consequences.** A bug in promotion or allocation is now a miscompilation in
built programs. Smaller frames let some deep recursions finish that used to
overflow.

---

## D-028: `-O0` selects the slot-based backend

**Status:** Accepted (2026-11-06).

**Decision.** `aether build -O0` emits with `amd64.Emit` on the unpromoted
program: every value in a stack cell, no promotion, no registers, no limits,
and ABI-S0. There is no `-O1` (a usage error) until a second optimization level
exists. `aether check` has no such flag.

**Why.** It gives a second build to compare against when a miscompilation is
suspected. `TestO0CrossCheck` keeps both paths equivalent.

**Consequences.** `-O0` is a supported, user-visible contract.

---

## D-029: Instruction selection for comparisons, branches, and constants

**Status:** Accepted (2026-11-06), with one unresolved regression.

**Decision.** `EmitOptions.Select` (`internal/amd64/select.go`), default build
only:
- a constant that fits a sign-extended 32-bit immediate has no location; each
  use reads `$c`;
- a comparison or `not` used only by its block's `branch` produces no value;
  the branch tests it directly. Nothing moves past code (D-024);
- immediate forms of arithmetic, stores of immediates, direct φ copies, and
  jump threading through empty blocks with fall-through layout;
- `checkSelection` verifies each selection; register forms of arithmetic and
  conversions (`arith.go`) are verified by `checkArith`.

**Evidence** (`benchmarks/2026-11-06-isel/REPORT.md`). Dynamic instructions fell
21–73% on all nine workloads; CPU time fell 11–36% on six and did not change on
two. **`b08_ackermann` got 20% slower** despite 36% fewer instructions. Its time
is sensitive to block alignment, but alignment does not remove the difference,
and the cause is not established (no hardware counters here). Block alignment
was left out.

---

## D-030: Register calling convention ABI-R1

**Status:** Accepted (2026-11-06, criteria settled 2026-11-07); every criterion
met (`benchmarks/2026-11-07-abir1/`) and shipped by D-031.

**Decision.** For calls between Aether-compiled functions
(`internal/amd64/abir1.go`):
- **Arguments** 0–5 in `%rdi`, `%rsi`, `%r8`, `%r9`, `%r10`, `%r11`, one
  canonical word each; argument 6 onward at its ABI-S0 position.
- **Results.** Exactly one result is returned in `%rax`; two or more all at
  their ABI-S0 positions.
- **Registers.** All but `%rbp` and `%rsp` are caller-saved. No value lives in
  a register across a call.
- **Moves** at a call site and at entry are parallel copies through `%rax`.
  `%rax` is never an argument register, because the stack check needs it free
  at entry; `%rcx` and `%rdx` stay scratch.
- **Frame.** The stack check, frame chain, and epilogue are unchanged. The
  outgoing area counts only calls that pass a word in memory.
- **Entry precondition.** Argument registers hold their values only at entry,
  so the entry block has no predecessor, and before the last `param` only
  `param`s and stores to slots (which touch only `%rax` and memory) may run.
  Lowering produces this shape; a violation is an `internal` error, checked
  independently of emission (`checkR1`).

**Out of scope**, each needing its own entry: frameless leaf functions,
callee-saved registers, tail calls, results in several registers.

**Evidence.** A model of candidate conventions (`benchmarks/2026-11-06-abi/`)
set the criteria in advance: correctness on every suite and new tests for
argument permutations, copy cycles, and overflow with register arguments; CPU
time at least 10% better on b01, b05, and b08 and 5% on b06, measured as the
median over eight code offsets; no workload more than 2% slower. Results: b01
0.881, b05 0.827, b06 0.916, b07 0.954, b08 0.716; the rest 0.985–1.003.

---

## D-031: `aether build` uses ABI-R1; `-O0` keeps ABI-S0

**Status:** Accepted (2026-11-07).

**Decision.** `emitProgram` sets `amd64.EmitOptions.ABIR1`. `-O0` stays
slot-based on ABI-S0. A build uses one convention throughout. Nothing else
changes: the IR, the allocator, selection, the runtime helper interface, the
CLI, and D-011's bound.

**Consequences.** A bug in ABI-R1 is a miscompilation in built programs; `-O0`
builds around it, and `TestO0CrossCheck` compares the two conventions.

---

## D-032: Floating point

**Status:** Accepted (2026-11-09).

**Decision.**
- Types `f64` and `f32`, each one canonical word: an `f64`'s IEEE 754 bits, an
  `f32`'s 32 bits zero-extended. Slots, globals, the allocator, and both calling
  conventions move them as words; no value lives in a vector register across
  instructions.
- Float operations are distinct from integer ones, so no integer pass applies
  by accident: `fadd fsub fmul fdiv fneg` (round to nearest even, no fusing),
  `feq fne flt fle fgt fge` (NaN unordered), `itof`, `ftof`, `ftoi`
  (truncating). Out-of-range `ftoi`, which Go leaves implementation-specific,
  is defined as gc does it on amd64: `int8`–`int32`, `uint8`, `uint16` through
  a 32-bit `cvttsd2si`, `int64` and `uint32` through a 64-bit one, `uint64` with
  gc's split at 2⁶³.
- `aether.printfloat64`/`printfloat32` (`rt/float.s`) port go1.26.1's Dragonbox
  shortest formatting to assembly, with the table `rt/pow10.s` generated by
  `TestPow10Table`.

**Consequences.** Each float operation moves operands into `%xmm0`/`%xmm1` and
back. The formatter follows one Go release; a later gc change is a new
divergence. `TestPrintFloat` checks 644,612 values against `strconv`.

---

## D-033: String constants

**Status:** Accepted (2026-11-10).

**Decision.**
- A string is two words, a `ptr` to its bytes and an `i64` length, so slots,
  φs, the allocator, and the conventions move strings as words and do not
  change.
- `Program.Strings` holds the distinct constants; `str k` gives the address of
  string k; the empty string is `ptr` 0 with length 0. Each is emitted as its
  exact bytes under a local `.rodata` label.
- `loadb p, i` reads byte i; lowering checks the index first with an unsigned
  comparison and branches to `panic index, i, n`.
- Runtime: `aether.printstr`, `aether.panicindex`, `aether.panicindexu`.

**Why.** A two-word string type in the IR would have to be taught to every
pass, the allocator, and both conventions.

---

## D-034: Arrays and structs in memory objects

**Status:** Accepted (2026-11-12).

**Decision.**
- Functions have local memory objects (`Func.Mems`, one per call, in the
  frame) and the program global ones (`Program.Mems`, zero at start), each with
  a size and an alignment of 1, 2, 4, or 8, at most 2³⁰ bytes, laid out by
  `types.SizesFor("gc", "amd64")`.
- `addr m` gives a `ptr`; `ldm.T p, i` and `stm p, i, v` load and store 1, 2,
  4, or 8 bytes at a byte offset, little-endian, `ldm` canonicalizing.
  Preconditions (guaranteed by lowering): in bounds, aligned to the access
  size, and never reading bytes not written since the object was created.
  Padding is never read.
- An array or struct value is the `ptr` of a temporary object nothing else
  writes while it is in use. A parameter is a `ptr` to a copy the caller made;
  a result is written into an object whose address the caller passes as a
  hidden last parameter. So both conventions still pass only words.
- Copies, zeroing, and comparisons are typed `ldm`/`stm` sequences, unrolled
  for small aggregates and loops for large arrays.
- Promotion applies only to slots; no pass moves `ldm` or `stm`.

**Consequences.** Aggregates are never in registers, so a field in a loop is
loaded and stored each time; scalar replacement could follow. The interpreter
tracks which bytes of each object were written.

---

## D-035: Pointers and heap memory

**Status:** Accepted (2026-11-14).

**Decision.**
- A pointer is one `ptr` word: 0 for nil, or the address of a byte of a heap
  object, a global memory object, or a global made into one. `ptr` has `eq` and
  `ne`.
- `alloc n` returns a new zeroed heap object (an effect, never removed or
  moved); `padd p, i` gives p + i bytes, within or just past p's object (an
  offset of 0 is allowed on any `ptr`, nil included).
- Every address-taken local or parameter lives in a heap object allocated at
  its declaration (a parameter at entry), so no pointer ever addresses a frame.
- Lowering tests a pointer for nil before every access through it, branching
  to `panic nil` (gc's message, without its signal line).
- Runtime: `aether.alloc` (size in `%rdi`, address in `%rax`) and
  `aether.panicnil`.

**Why.** Escape analysis can come later as an optimization. Fat pointers would
burden every pass; relying on hardware faults would need signal handling.

---

## D-036: Slices

**Status:** Accepted (2026-11-15).

**Decision.**
- A slice is three words, `ptr`, length, capacity; nil is (0, 0, 0); in memory
  24 bytes in that order.
- Backing arrays are heap objects, or an array variable whose slicing counts as
  taking its address.
- `move dst, src, n` copies n bytes as if through a temporary (overlap
  allowed), through the runtime's `aether.memmove`.
- **Growth.** When `append` needs more than the capacity, the new capacity is
  the largest of the needed length, twice the old capacity, and 4 (the needed
  length for zero-size elements). This differs from gc (V-6), whose size
  classes and allocator placement could not be matched anyway.
- **Checks.** Indices as for arrays. Slice bounds are checked in gc's order,
  last bound first, each as an unsigned comparison, branching to one of seven
  bounds panics with gc's formats (`aether.panicbounds`). `make` checks length,
  then capacity, against 0 and the heap limit (`makeslice: len/cap out of
  range`); a length overflow in `append` is `growslice: len out of range`.

---

## D-037: Strings made at run time

**Status:** Accepted (2026-11-16).

**Decision.**
- A string's bytes are a program constant's or a heap object's and are never
  written after the string exists. In the interpreter, each program string is a
  read-only memory object, so a string `ptr` is an object `ptr`.
- Concatenation allocates the total length and moves each operand's bytes;
  `string(b)` and `[]byte(s)` allocate and copy; `s[i:j]` shares bytes with
  gc's bounds checks.
- **Operations that loop** (comparing bytes, encoding and decoding UTF-8) are
  ordinary IR functions that lowering adds to programs that use them
  (`.streq`, `.strcmp`, `.encoderune`, `.decoderune`, `.stringtorunes`,
  `.runestostring`). The interpreter, both backends, and both conventions run
  them unchanged.

**Why.** Assembly runtime helpers, as gc has, would be faster loops but a larger
IR and runtime contract, and every algorithm would be written twice, in
assembly and in the interpreter. This rule is reused for maps, channels, and the
scheduler.

---

## D-038: Methods

**Status:** Accepted (2026-11-16).

**Decision.** Each method is an ordinary IR function `T.M` whose first
parameter is the receiver: for a value receiver, the `ptr` of the caller's copy
(or, since defined non-aggregate types, the receiver's words); for a pointer
receiver, the pointer. Its symbol is `main.T.M`, unique because Go forbids
`T` and `*T` both having `M`. Generated IR functions are named with a leading
dot (`.streq`, symbol `main..streq`), so no Go name can clash with them. Calls
evaluate the receiver first, follow embedded fields with nil checks at each
pointer, and take the address implicitly for pointer methods (making the
variable address-taken). A pointer receiver is not nil-checked.

**Consequences.** A value receiver is copied before a call among the arguments
that may change it, where gc copies after (V-4).

---

## D-039: Func values

**Status:** Accepted (2026-11-17).

**Decision.**
- A func value is one `ptr`: 0 for nil, or a closure object whose first word is
  a code address. The code takes the closure as its first parameter, then the
  Go parameters as a direct call passes them. This is gc's layout.
- IR: `funcaddr f` gives a function's code address; `callind` calls the code
  at an address with arguments typed by the signature it carries. A code
  address is only stored, loaded, and called.
- Backend: `funcaddr` is a `leaq`; `callind` passes arguments as `call` does
  under either convention, the closure as argument 0, and calls through
  `%rcx`.
- Generated wrappers: `.f.F` for a function (with a static closure written by
  `Init`, so making a value of `F` allocates nothing), `.m.T.M` and `.p.T.M` for
  method expressions, and `.b.D.M` for method values, whose closure on the heap
  holds the bound receiver.
- A call evaluates the func value, then the arguments, then panics if nil, as
  gc does.

**Why.** A bare code address could not carry receivers or captures; a dedicated
context register (gc's `%rdx`) would change the convention of every function.

---

## D-040: Closures

**Status:** Accepted (2026-11-18).

**Decision.** Each function literal is the generated function `.litN`, numbered
in source order, whose first parameter is its closure. The variables it
captures are address-taken (heap objects from their declaration), and the
closure holds their `ptr`s after the code address, in order of first use, so
every closure and the enclosing function share each variable. Nested literals
capture through their parents. A literal that captures nothing has a static
closure. `Init` writes static closures before anything else runs.

**Consequences.** Every captured variable is on the heap; making a closure with
captures allocates 8 + 8n bytes. Capturing by value when nothing reassigns the
variable, as gc does, would save allocations without a visible difference.

---

## D-041: Interfaces, type assertions, and type switches

**Status:** Accepted (2026-11-18).

**Decision.**
- An interface value is two words, `tab` and `data`, both 0 for nil. `data` is
  a pointer type's value itself, otherwise the `ptr` of a heap copy that is
  never written.
- `tab` is, for an empty interface, the dynamic type's descriptor `.tN` (its gc
  name, its equality function `.eqN` or 0, and more words added later), and for
  a non-empty interface `I` the itab `.itN`: the descriptor, then a wrapper's
  code address per method of `I` in `I`'s order. `Init` writes them all.
  Identical interface types share itabs, so equal tabs mean identical dynamic
  types.
- Method calls load the code from the itab and `callind` it with the itab as
  closure and `data` first. The wrapper `.iN.M` selects `M` on the value, copying
  a value receiver first.
- Conversions between interfaces and assertions to an interface call `.findK`,
  generated last when every descriptor is known, which searches the types that
  implement the target; `.missK` names the first missing method for gc's
  message.
- A new panic kind, `PanicMsg`, carries a message made at run time
  (`aether.panicmsg`), used for failed assertions and uncomparable comparisons
  with gc's text.

**Why.** The whole program's types are known when lowering ends, so itabs can be
static instead of built at run time.

**Consequences.** Converting a non-pointer value to an interface allocates.
Assertions to non-empty interfaces cost a linear search.

---

## D-042: Maps

**Status:** Accepted (2026-11-18).

**Decision.**
- A map is one `ptr`: 0 for nil, or a 56-byte heap header (`count`, entry
  array, `used`, `cap`, index, `mask`, `clears`). Entries (`hash`, `live`, key,
  element) are appended in insertion order to the entry array; the index is a
  power of two of slots, at least twice `cap`, probed linearly. Deletion clears
  `live`. When `used` reaches `cap`, live entries move in order to new arrays of
  capacity max(8, 2·count).
- Per map type, lowering generates `.mapaccessN`, `.mapassignN`, `.mapdeleteN`
  (returning the element's `ptr`; a missing key gives the global zero object
  `.mzero`), plus shared `.mapgrow`, `.mapclear`, `.maplen`, and per hashed type
  `.hashN`, which hashes leaf by leaf as `==` compares (blank fields skipped,
  `-0` as `+0`, interfaces through their dynamic type's hash word in the
  descriptor).
- Order (D-024): `m[k]` evaluates m, k, then reads. An assignment calls
  `.mapassignN` and stores with nothing in between, so no element pointer is held
  across user code.
- **Iteration** follows the entry array: insertion order, the same every run
  (V-8). An iterator keeps its starting array, position, and `clears`; after the
  map grows it looks each key up again. Each entry is visited at most once.
- Map panics are `PanicMsg` with gc's texts.

**Why.** Assembly helpers were rejected by D-037's reasoning. Buckets or Swiss
tables are faster but make iteration during growth complex. Randomized order
would need runtime randomness and make interpreter and native runs differ.

**Consequences.** Growth leaks old arrays until collected, and deleted entries
take space until the next growth.

---

## D-043: Defer, panic, and recover

**Status:** Accepted (2026-11-19).

**Decision.** Unwinding needs no runtime support.
- A program *unwinds* if it has a `defer`. The panic state is the globals
  `.panics` (newest panic record: link, value words, kind, operands) and
  `.unwinding`. A panic or run-time error calls `.raise` and goes to the
  function's exit. After every call of a function that may raise (transitively,
  counting all indirect calls), a check of `.unwinding` goes to the exit; a pass
  after lowering inserts these checks.
- A `defer` statement evaluates the function value and arguments into a heap
  record with the code address of a generated `.deferN`, and pushes it on the
  function's list.
- The exit pops and calls each record with `.unwinding` cleared during the call,
  then returns the results, or zeros if unwinding. At `main`'s and `Init`'s exit
  an unwinding program calls `.printpanics` and ends with the panic kind
  `PanicExit` (`aether.panicexit`, status 2). A program that does not unwind
  prints and exits at the `panic` itself.
- `.printpanics` follows gc's `printpanics`: `Error`/`String` results replace
  values first, then records are written oldest first.
- **Recover.** `.rframe`, set by the exit loop while it runs a deferred call for
  a panic, is copied and cleared by every source function at entry;
  `recover()` passes that copy to `.gorecover`, which recovers only when it is
  set and the newest panic is not yet recovered. Recovered run-time errors are
  values of six types Aether declares with gc's names (`runtime.boundsError`,
  `runtime.errorString`, `runtime.plainError`, `maps.unhashableTypeError`,
  `*runtime.TypeAssertionError`, `*runtime.PanicNilError`), each holding gc's
  message. A function whose deferred call recovered drops the panics raised
  since its entry and returns normally.

**Why.** Runtime unwinding (a `setjmp`-like jump) would need the same mechanism
in the interpreter and would have to restore registers under ABI-R1. Checks in
every program would cost programs that cannot observe them.

**Consequences.** In a program with `defer`, a call of a function that may raise
costs a load and a branch. No traceback is written (V-3); panic values of other
types print as `(T) 0x…` (V-9).

---

## D-044: Named results

**Status:** Accepted (2026-11-20).

**Decision.** Each named result is declared at entry like a local (slots, a frame
object, or a heap object if captured or address-taken) and zeroed. Without
`defer`, `return e1, …` returns its values directly and a bare `return` returns
the variables. With `defer`, `return e1, …` first assigns the variables, and the
exit returns the variables' values after the deferred calls, so they can change
them, and a function that recovers returns what they hold. No IR, runtime, or
convention change.

---

## D-045: Generics by monomorphization

**Status:** Accepted (2026-11-20).

**Decision.**
- A stage, `internal/mono`, after type checking and before the gate, copies the
  syntax tree of every declaration reached, and for each instance a copy of the
  generic declaration with each type parameter replaced by a type expression of
  its argument. References to instances become identifiers naming the copies,
  written as gc writes the type names (`Pair[string,*main.P]`). Copies keep
  source positions. The result is type-checked again and replaces the program
  for all later stages, which know nothing of generics.
- Under a type parameter, `T(c)` of a constant is not constant; a copy writes it
  as `[1]X{X(c)}[0]` so it stays non-constant.
- Checks: each written type must denote the argument after the second check;
  the second check must succeed, except for errors about redundant or
  impossible type tests that Go does not report in generic code; at most 1000
  instances. Failures are `generic-instance`; a generic that is never
  instantiated is `generic-uninstantiated`, since its body would be neither
  checked nor compiled.
- Symbols with characters other than letters, digits, `_`, and `.` are quoted in
  the assembly, which GNU `as` accepts.

**Why.** Dictionaries would make lowering, the gate, and the IR handle type
parameters. Substituting inside lowering would touch about 190 places that ask
`go/types` for a type.

**Consequences.** Code size grows with instances; a generic body is checked
against the subset only for the type arguments used.

---

## D-046: A conservative mark-sweep collector

**Status:** Accepted (2026-11-20). Resolves D-010.

**Decision.** A conservative, non-moving, stop-the-world mark-sweep collector in
`internal/amd64/rt/heap.s`. No IR, lowering, backend, or convention change; the
interpreter still never frees.
- **Roots**: the stacks (D-048 extends this to every goroutine's) with the
  callee-saved registers pushed, and `.bss` from `__bss_start` to `_end`. Every
  aligned word is a possible pointer, to anywhere in an object, header
  included.
- **Heap**: the 64 GiB reservation in 8 KiB pages with a page table; 32 small
  size classes (16–4096 bytes) from free lists, zeroed on allocation; large
  objects as first-fit runs of free pages, which are always zero (fresh,
  released with `MADV_DONTNEED`, or zeroed by the sweep, D-063). Each object
  has an 8-byte header.
- **Sweep** rebuilds the free lists and frees empty pages; it keeps those up to
  the next cycle's budget and releases the others (D-063).
- **Pacing**: a collection starts when bytes allocated since the last reach the
  larger of 4 MiB and the live bytes left (gc's `GOGC=100`), or when no run of
  pages fits.
- **Stress**: `AETHER_GCSTRESS=1` collects every 8 KiB plus an eighth of the
  live bytes and fills freed objects with `0xdeadbeefdeadbeef`.

**Why it works.** No value lives in a register across a call (D-026, D-030), so
at every allocation each live value is in a stack cell or in memory, and `.bss`
is the only writable section.

**Consequences.** A word that looks like a pointer keeps an object alive. Any
future change that keeps a heap pointer only in a register across
`aether.alloc`, or writes one outside `.bss`, breaks the roots (`TestGCStress`
checks the latter). A precise or copying collector would need stack maps.

---

## D-047: Allocations that hold no pointer

**Status:** Accepted (2026-11-20).

**Decision.** `alloc` with flag 1 (`alloc noscan`) allocates an object that
never holds a `ptr`; `aether.allocnoscan` marks it so the collector marks but
does not scan it. Lowering uses it for values of types without pointers
(`hasPointers`), string bytes, rune arrays, and map index arrays; everything
else stays scanned. Dropping the flag is always safe.

**Consequences.** A wrong flag is a missing root, so `hasPointers` errs toward
scanning, `TestHasPointers` pins it, and `TestGCStress` catches mistakes.

---

## D-048: Goroutines, channels, and the scheduler

**Status:** Accepted (2026-11-20). "No preemption" is superseded by D-059 and
D-060.

**Decision.**
- **Execution model.** All goroutines on one OS thread, switching only inside
  the scheduler. OS threads would need a new decision.
- **Stacks.** `main` keeps D-009's stack. Every other goroutine gets a 64 MiB
  slot in one 8 TiB region reserved on the first `go` (`mmap` flags `0x24022`,
  with `MAP_NORESERVE`, and `MADV_NOHUGEPAGE`), so 131,072 slots. The top 64
  bytes of a slot hold its record (saved `%rsp`, state, free link, limit, top);
  the lowest 4096 bytes are the reserve. No guard pages: the prologue check
  detects overflow, and one mapping serves every slot. Freed slots are reused
  last in, first out, and keep their pages until a collection finds them idle
  (D-062). No free slot is `fatal error:
  runtime: cannot allocate goroutine stack`.
- **Primitives** (`rt/goroutine.s`), IR operations the allocator treats as calls:
  `gonew f` makes a goroutine that will run `f` (no parameters, no results) and
  returns its handle; `goswitch h` pushes `%rbx`, `%rbp`, `%r12`–`%r15`, saves
  `%rsp`, sets `aether.stacklimit` and `aether.stacktop` from `h`'s record, and
  resumes `h` (0 is main); the terminator `goexit h` switches without saving and
  frees the slot it left. The interpreter keeps one frame stack per goroutine.
- **Scheduler and channels in generated IR**, so the interpreter and native code
  run the same scheduling code. Each goroutine has a heap G object holding its
  handle, its `go` record, queue links, wait fields, and its saved panic globals,
  which the one function that calls `goswitch` saves and restores. Policy is
  gc's single-P order: a new or woken goroutine goes to `runnext`, the previous
  one to the queue's tail; a blocking goroutine hands over to `runnext`, else the
  queue's head.
- **Deadlock**: with nothing runnable, the panic kind `PanicFatal` writes `fatal
  error: all goroutines are asleep - deadlock!` and exits 2 without deferred
  calls. `go` of a nil func value with no arguments is the same kind of fatal
  error, as with gc.
- **`go`** builds the same record as `defer` and starts a G on a shared entry
  function; a panic leaving it prints the panics and exits like `main`'s.
- **Channels**: a heap header (element size, capacity, count, ring buffer,
  indices, closed flag, receive and send queues), with gc's algorithm: direct
  handoff to a waiting partner, FIFO queues. Their panics are
  `runtime.plainError`.
- **`select`** evaluates operands once in source order; among ready cases it
  takes the j-th with j uniform from a fixed-seed xorshift generator; a blocked
  select queues a waiter on each channel sharing one record.
- **GC roots** (amending D-046): the running stack, `[saved %rsp, top)` of every
  other live goroutine, and `.bss`.

**Invariants.** Only `goswitch` and `goexit` change the running goroutine, and
only the generated scheduler reaches them. `aether.stacklimit` and
`aether.stacktop` describe the running goroutine. Stacks never move, and a
pointer into one is stored outside it only in a channel wait record while its
goroutine is parked. The schedule depends only on the program, so the
interpreter and native code agree.

**Memory model.** One goroutine runs at a time and switches happen inside calls,
so every execution is sequentially consistent. No pass keeps a memory value
across a call.

**Why.** Growable copying stacks need exact pointer maps; segmented stacks have
the hot-split problem; one mapping per goroutine would hit `vm.max_map_count`
near 32,000 goroutines; gc's runtime needs gc's ABI and metadata.

---

## D-049: Packages, the standard library, and conformance

**Status:** Accepted (2026-11-20). Settles D-002's importer and amends D-003's
gate contract for imported packages.

**Decision.**
- **Conformance harness.** `TestGorootRun` builds and runs every GOROOT test
  whose directive line is exactly `// run`, with testdir's rule (exit 0 and
  stdout plus stderr equal to the `.out` file, or empty), and writes one line per
  test to the reviewed golden `cmd/aether/testdata/goroot/run.golden`: `skip`,
  `pass`, `unsupported FEATURE`, or `bug KIND`. That golden is the published
  pass rate.
- **Directives.** `//go:noinline`, `//go:norace`, `//go:nocheckptr`, and
  `//go:registerparams` are ignored on their own line before a function with a
  body; `//go:build` and `// +build` before the package clause are accepted
  (ignored for command-line files, evaluated for package directories). Every
  other directive is `unsupported`, including `//go:nosplit`.
- **The loader** in `internal/frontend` is the importer: it resolves module and
  standard-library paths to directories, selects files as the go command does
  for linux/amd64 (tags `linux unix amd64 purego go1.1`…`go1.26`; not `gc`,
  `gccgo`, `cgo`), type-checks packages after their imports, initializes them in
  the spec's order, and qualifies symbols by import path (`main`'s keep their
  names). It runs no process. Each package's own steps (pre-check, type check,
  monomorphization) are passed in.
- **GOROOT** is `$GOROOT/src`, from the environment or the GOROOT that built
  Aether; `VERSION` must start with `go1.26`, otherwise a program with imports is
  a usage error. Diagnostics write `$GOROOT/src/...` and `$AETHER/...`.
- **Overlays**, embedded from `internal/frontend/_overlay/`: replaced packages
  (Aether's files only) and patched packages (GOROOT's files with some replaced,
  excluded, or swapped for gc's portable variants). Body-less overlay functions
  in `frontend.Intrinsics` are lowered to IR. Overlays are ordinary Go in the
  subset.
- **Reachability** (amends D-003): outside `main`, the gate and lowering see only
  what `main` reaches (later refined by D-055).
- **`sys`**: one IR operation for a closed set of system calls, each a runtime
  helper (`exit`, `write`, `argc`, `argptr`, `arglen`, `gc`, then `read`;
  later kinds in D-051, D-053, D-057, D-058, D-059). An operation per call, or a
  generic call of a named symbol, were rejected.
- **Replaced packages** `runtime`, `os`, `sync`, `sync/atomic`, written over
  channels and plain memory operations, which are atomic under M:1. A name gc's
  package declares and Aether's lacks is `stdlib-package`, not `invalid`.
  `_start` opens `/dev/null` on closed descriptors 0–2, as gc does.
- **Generics across packages**: an instance is made in the generic's package as a
  *want* collected from main down and made from the bottom up, against a second
  "prepared" check of each package (superseded in part by D-052).
- **`unsafe`**: `unsafe.Pointer` is a `ptr`; conversions to `uintptr` go through
  memory. `unsafe.String` and `unsafe.Slice` make gc's checks.
- **`reflect`** is Aether's, in Go with `unsafe` over full type descriptors that
  lowering emits only for programs with `reflect` (`internal/lower/reflect.go`).
  Complex numbers became values without arithmetic because `fmt` names them.
  `fmt` is compiled from GOROOT unchanged.

**Invariants.** gc never compiles or type-checks any package. Output does not
depend on GOROOT's path or the working directory. Lowering sees a package only
after the gate accepted everything reachable in it. Only intrinsics, by name,
reach past the language.

**Why.** gc's export data needs the go command and has no bodies. A copy of the
standard library would go stale and needs license handling. Gating whole
packages would accept almost nothing. Compiling gc's `fmt` puts the work into a
smaller, testable `reflect`.

**Consequences.** Support depends on the GOROOT read, bounded to go1.26.x.
Libraries outside the main module, vendoring, and `replace` lines stay
unsupported. Validation found and fixed six bugs in reached code (map `/=`
order, nil wrapper panics, `PkgPath`, untyped shift counts, interface
conversions in `range` and `select` assignments, local generic types).

---

## D-050: Interface checks at run time for `internal/reflectlite`

**Status:** Accepted (2026-11-24).

**Decision.** For gc's `errors.As`: full type descriptors grow to 112 bytes. Word
96 of a non-empty interface's descriptor is the code address of its `.findK`;
word 104 of a defined type's descriptor is its underlying type's descriptor. Both
are written only in programs that reach the intrinsic
`internal/reflectlite.implements`, which calls word 96 with a type. Aether's
`reflectlite` implements `Implements` and `AssignableTo` as gc does; identical
underlying types have the same descriptor. Whether an interface type implements
another is not decided. gc's `errors/wrap.go` is compiled.

**Consequences.** Every program importing `errors` (so `strconv` and `fmt`) gets
full descriptors, a few percent larger.

---

## D-051: One system-call primitive and the environment for `os`

**Status:** Accepted (2026-11-24).

**Decision.**
- The `sys` kind `syscall` makes any Linux x86-64 system call: a number and six
  `u64` arguments, returning the result or the negated errno. Its seven words go
  through the outgoing area to `aether.syscall6`. Aether's `os` is written in Go
  over it, with gc's system calls, retries, and errors.
- `envc`, `envptr`, `envlen` read the environment `_start` saved.
- The interpreter makes the same system calls through the host (Linux x86-64),
  with its own descriptor numbering and a working directory held as an `O_PATH`
  descriptor; anything else is an interpreter error.
- `internal/interp/syscall_linux_amd64.go` may import `syscall`, limited by the
  dependency test to names that cannot start a process.

**Why.** A `sys` kind per operation would add a verifier rule, helper, and
interpreter case each, with no gain in checking; the kernel checks arguments.

**Consequences.** The interpreter is less of a sandbox; tests run it in a
temporary directory.

---

## D-052: Instances of another package's generic code, hosted

**Status:** Accepted (2026-11-25). Supersedes D-049's rule that the generic's
package makes every instance.

**Decision.**
- An instance of package P's generic with type arguments A is made by its
  **host**: of P and the packages declaring the defined types and unexported
  names in A, the last in initialization order. A type argument the host cannot
  name (a function-local type, an unexported name of another package) is
  `generic-instance`.
- The host copies the generic declaration from P's original check into a file of
  its own, writing every package-level name through a **view**: a synthetic
  package made from a prepared package, imported under a name no source can
  write (`·view0`), whose declarations stand for the real ones (unexported names
  exported as `X·name`). After type-checking, every use of a view's declaration
  becomes a use of the real one, so later stages never see views.
- The hosted declarations record P as their **home** (`frontend.Package.Homes`),
  and lowering names them by it: symbols, gc type names, and field package paths.
  A hosted identifier carries `·of·` and P's path to avoid clashes; lowering and
  diagnostics drop it.
- In instance names, type arguments' packages are written by escaped import path,
  as gc does (`main.Box[sync/atomic.Int32]`).

**Why.** No order of whole packages can put every instance in P: a type instance
and its argument's package can depend on each other (`math/rand`'s `Rand` and
`atomic.Pointer[Rand]`).

**Consequences.** A hosted copy that needs P's unexported non-generic names does
not type-check and is rejected, never given a different meaning.

---

## D-053: gc's amd64 `Exp` and `Log` in Go, FMA, `GODEBUG`, `math/rand`

**Status:** Accepted (2026-11-25).

**Decision.**
- Overlay files replace gc's `exp_amd64.s` and `log_amd64.s` with Go written
  instruction by instruction: the same constants, operations, order, rounding,
  and special cases, each operation rounded alone. `VFMADD` is `math.FMA`, which
  is exact.
- `sys cpufma` (`aether.cpufma`: CPUID and XGETBV) decides gc's `useFMA`, after
  `GODEBUG`'s `cpu.avx`, `cpu.fma`, `cpu.all`. The interpreter reads
  `/proc/cpuinfo`.
- Aether's `internal/godebug` reads the first `GODEBUG` of the environment once.
- `math/rand.runtime_rand` (listed in `frontend.GOROOTIntrinsics`) is `sys rand`:
  wyrand seeded by `getrandom`.

**Consequences.** Results equal gc's bit for bit on the same machine. `Exp` is
about 20× slower than gc's on the FMA path (software FMA) and 6× on the other.
The global `math/rand` functions give other numbers than gc, as two gc runs do.

---

## D-054: gc's `time`, with its timers in the scheduler

**Status:** Accepted (2026-11-26).

**Decision.**
- Aether's `syscall` package, over D-051's primitive, for what `time` and `os`
  use (replaced by gc's in D-056, except the environment).
- gc's `time` from GOROOT; a patch gives each runtime declaration a body
  calling Aether's `time/runtime.go` (`patch.bodies`, applied to the syntax tree
  after parsing).
- `runtime.go` is gc's timer design in Go: a heap of running timers; a channel
  timer joins it only while a receive blocks on it; a receive runs its channel's
  due timer first; `Stop` and `Reset` follow Go 1.23. The scheduler's `.nextg`
  runs due timers at every switch and, with every goroutine blocked, sleeps until
  the next timer before reporting a deadlock. A channel header gets a timer word.
  These hooks exist only in programs that can make a timer
  (`frontend.RuntimeHooks`).
- Clocks read `clock_gettime`.

**Consequences.** A goroutine that never switches delays timers (until D-059).
Testing `$GOROOT/test/maplinear.go` found two quadratic map cases, now linear.

---

## D-055: Range over functions, loop variables, embedded interfaces, reflect for the encoders

**Status:** Accepted (2026-11-26), after the second practical evaluation found
none of its ten programs compiled.

**Decision.**
- **Desugaring stage** `internal/rangefunc`, after the last type check, before the
  gate: a range over a function becomes a call of the iterator with a literal
  holding the body; branches out of the body go through a state variable; gc's
  three run-time checks are kept; new nodes are recorded in `types.Info`. A
  `defer` in such a body is unsupported.
- **Per-iteration variables** of three-clause loops: a captured or address-taken
  loop variable gets a new heap object holding its value before the post
  statement (`rebox`).
- **Interfaces embedded in structs**: promoted methods dispatch through the
  field's itab.
- **Slice-to-array conversions**: a length check with gc's message through
  `PanicMsg`, recovered as `runtime.boundsError`.
- **Non-generic type aliases.**
- **reflect for the encoders**: descriptors in reflect programs gain the pointer
  type, name, package path, method count and records, field tags, and map access
  closures; the overlay adds what `encoding/json`, `xml`, and `gob` use.
  `Value.Call` and `MakeFunc` are declared without bodies.
- **Pruning** (amends D-049): a reachable type's method is reachable when code
  names it or a reachable interface has a method of the same name and type, as
  gc's linker decides; `Error` and `String` always. `var _ I = (*T)(nil)` is not a
  root.
- **Library**: `flag` and `log` use Aether's `internal/callers` (no frames),
  `runtime/debug` records settings, `unique` and the FIPS cache hold values
  strongly, `math/big` uses gc's pure-Go code, and `os` uses `io/fs` and gains
  `Stat`, `ReadDir`, temporary files, and `RemoveAll`.

**Why.** Desugaring reuses closures instead of adding a new kind to lowering; a
new IR panic kind for slice conversions would change the IR, interpreter, and
runtime for one message.

---

## D-056: gc's `syscall`, and a network poller for `net`

**Status:** Accepted (2026-11-26).

**Decision.**
- gc's `syscall` from GOROOT, except its environment (Aether's) and its
  open-file-limit raise at start (left out). Its runtime functions get bodies in
  Aether's Go; gc's `internal/runtime/syscall/linux` uses D-051's primitive.
- `frontend.Linknames`: a body-less declaration that gc's linker makes another
  package's function is that function in lowering.
- The poller, Go in Aether's `internal/poll/aether.go`: gc's edge-triggered epoll
  design, a goroutine waiting on a channel of its descriptor, deadlines as
  timers, semaphores over channels. The scheduler polls it (D-058 sets when).
- `os` gains `Hostname`, `ErrNoDeadline`, `ErrDeadlineExceeded`.

**Consequences.** `net` runs TCP and UDP against gc, natively only (the
interpreter makes no socket calls). A goroutine that never switches delays the
poller.

---

## D-057: `net/http`: weak pointers, cleanups, large arrays, local type arguments

**Status:** Accepted (2026-11-26).

**Decision.**
- **Weak pointers and cleanups.** Package runtime keeps a table of records in a
  pointer-free object, registered with the collector (`sys specials`,
  `aether.setspecials`). After marking, the collector clears weak handles of
  unmarked objects and queues their cleanups; the scheduler calls
  `runtime.specialsPoll` at switches to run queued cleanups on one goroutine.
  Other words holding an object's address hold it complemented, so the
  conservative collector does not see them. A cleanup that keeps its object
  reachable is not detected. `runtime.SetFinalizer` stays unsupported (its
  function's type is known only at run time). `net` closes a collected
  connection with a cleanup.
- **Large arrays and structs**: types up to 1 GiB (`ir.MaxMemSize`), but at most
  16 MiB per object in a frame (`frame-size`). Pointer-free global objects go in
  section `aether_noscan`, which the collector skips.
- **Local types as type arguments**: a function-local type not involving a type
  parameter is moved to package level and named `T·N` as gc names it in an
  instance.
- **Library**: `sync.Cond`; `net/http` uses `internal/callers` for `runtime`.

**Consequences.** `net/http` (client, server, TLS 1.3, HTTP/2, `httptest`),
`crypto/tls`, `crypto/rand`, and `weak` run against gc, natively. The full test
suite now takes over 30 minutes.

---

## D-058: Shared frame cells, scheduler fairness, waiting on descriptors

**Status:** Accepted (2026-11-27).

**Decision.**
- **Shared cells** (`internal/amd64/cells.go`): values never live at once share a
  cell, and slots a word. A block scan for ordinary functions, a coloring from
  liveness in dominator-tree preorder for SSA functions within
  `maxAllocValues`, and interference coloring of slots (at most 4,096).
  `checkCells` verifies each function; `EmitOptions.UniqueCells` keeps the old
  layout for tests. Stack sizes are unchanged.
- **`sys ticks`**: `rdtsc` (`aether.cputicks`).
- **Time slices**: `runnext` inherits the running slice, as in gc; once a slice
  has run `sliceTicks` (2²⁴, about 10 ms), a switch takes the queue's head.
- **Descriptors waited on**: runtime's `ioPoll` is the scheduler's one poll, at a
  switch once 61 switches or `pollTicks` (2¹⁷, about 50 µs) have passed, and with
  every goroutine blocked until something is ready or a timer is due. Aether's
  `os` reads of pipes, character devices, and sockets wait there (`ioWait`) so
  other goroutines run; `Close` wakes them with `ErrClosed`.
- **Yields**: `Gosched` and `GC` with nothing else runnable first run the
  timers, the poll, and `specialsPoll`.

**Evidence.** The Scheme interpreter's recursive `Eval` frame went from 2,944 to
224 bytes; frames over the suites shrank 37.5% (90.7% with `-O0`), and no frame
grew (`TestSharedCellsNoLarger`). An echo round trip under load went from about
120 ms to 2 ms. A larger main stack, polling by time alone, and non-blocking
standard files were rejected.

---

## D-059: Cooperative preemption at loop back edges

**Status:** Accepted (2026-11-27). Supersedes D-048's "no preemption" for loops.

**Decision.**
- **IR.** `preempt` is a preemption point: an effect but not a call, so values
  keep their locations across it. `sys preempt` registers the function a
  requested `preempt` calls and starts the requests.
- **Where.** At the head of every `for` and range loop and before every backward
  `goto`, in the program's and GOROOT's functions; not in overlay files (whose
  runtime code relies on running without a switch) or generated functions.
  Programs without a scheduler have them removed.
- **When.** `Init` registers the scheduler's `.preempt`, which yields as
  `Gosched` does once the time slice is over, and returns at once while the
  switch hooks run.
- **Native.** `preempt` is `cmpb $0, aether.preemptreq(%rip)` and a `jne` to a call
  of `aether.preempt`, which saves every general register on the stack (where the
  collector scans them) and calls the registered function. `aether.preemptstart`
  installs a `SIGURG` handler (`SA_ONSTACK|SA_RESTART`, 64 KiB alternate stack)
  that only sets the request, and a POSIX timer on the process CPU-time clock
  firing every 10 ms, so a process waiting in a system call is not woken.
- **Interpreter.** Every 1024th `preempt` calls the registered function, a
  deterministic stand-in for the timer.

**Why.** A counter at each back edge adds a store-to-load dependency per
iteration; asynchronous preemption at any instruction needs the frame state at
every instruction, which Aether does not record.

**Consequences.** One load, compare, and branch per iteration: about a cycle in
the tightest loops, unmeasurable otherwise. Programs without goroutines are
unchanged.

---

## D-060: Preemption at function entries

**Status:** Accepted (2026-11-28). Extends D-059.

**Decision.**
- Every function that gets loop preemption points also gets a `preempt` first,
  so recursion without loops is preempted.
- **Native.** A function whose entry block begins with `preempt` and has no
  incoming edge checks its prologue against `aether.stackguard` instead of
  `aether.stacklimit`. The guard equals the limit, except that the `SIGURG`
  handler sets it to bit 63 alone, so the check fails. The `jb` goes to a stub
  that calls `aether.preemptentry` and jumps back to the entry; it preempts if
  bit 63 is set in the prologue's sum and the frame fits the real limit, and
  otherwise continues at `aether.stackoverflow`. Every switch resets the guard
  from the resumed goroutine's limit and re-poisons it if a request is pending.
  Functions whose entry has a predecessor keep D-059's flag test.
- **Recover.** `.preempt` saves and restores `.rframe` around the yield;
  otherwise a deferred call preempted at its entry did not recover.
- **Setup never fails silently.** `aether.preemptstart` also unblocks `SIGURG`
  (the mask survives `execve`). If any of its system calls fails, the program
  writes `fatal error: runtime: cannot start preemption: CALL failed, errno N`
  and exits 2 before any program code runs (V-10).

**Why.** The prologue already loads a word, so poisoning it costs nothing per
call. Poisoning `aether.stacklimit` itself would leave a poisoned limit saved in
a goroutine record if a signal arrived during a switch.

**Consequences.** Each function grows by a 10-byte stub. Overlay code is still
never preempted.

---

## D-061: A terminal UI over the driver

**Status:** Accepted (2026-11-28).

**Decision.**
- **Command** `aether tui [DIR]` (default `.`). Exit 0 when the user quits, 2 for
  a usage error or when standard input or output is not a terminal or `TERM` is
  unset or `dumb`. `check` and `build` are unchanged.
- **Separation.** `internal/tui` imports only `internal/diag`
  (`TestTUIIsSeparate`). It compiles through a `tui.Runner` that
  `cmd/aether/tui.go` supplies, calling the same functions as `check` and `build`
  in-process, so diagnostics and exit codes match the CLI
  (`TestTUICheckMatchesCLI`, `TestTUIBuild`). `buildOptions.progress` reports each
  build step.
- **Terminal.** Standard library only. `internal/tui/term_linux.go` is the second
  file allowed `syscall`, limited to the terminal ioctls, termios flags, and
  signals. Alternate screen, hidden cursor, no wrapping, all restored on every
  exit including a panic and `SIGTERM`/`SIGHUP`/`SIGINT`. `SIGWINCH` redraws;
  below 60×16 it only says the terminal is too small.
- **Mouse**: SGR (and X10) press and wheel reports, on unless
  `AETHER_TUI_MOUSE` is `0` or `off` or `TERM` is `linux`, toggled by `m`. Each
  frame records the zones a click acts on, and each click does what a key does.
  Only changed rows are rewritten, in a synchronized update. 24-bit color with
  `COLORTERM=truecolor`, else 256 colors; `NO_COLOR` and `TERM=linux` use
  attributes only.
- **Runs**: one at a time, on a goroutine, not cancellable; quitting during a run
  waits unless `q` is pressed again.

**Why.** TUI libraries and `golang.org/x/term` are module dependencies (D-013)
for what about 200 lines of the standard library do. Running the `aether` binary
as a child would need `os/exec` outside `internal/toolchain`. Running the built
program is left out for the same reason.

**Consequences.** The TUI changes only when build steps or flags do. Rendering is
tested on a cell grid; the terminal layer (raw mode, signals) has no automated
test.

---

## D-062: Goroutine stacks released when idle for a collection cycle

**Status:** Accepted (2026-12-01), on the owner's instruction to implement
optimization A1 of the runtime optimization plan. Amends D-048's "freed slots
release their pages".

**Decision.**
- `goexit` no longer calls `madvise`: the freed slot keeps its pages, is marked
  (`40(rec)` = 1), and goes on the free list (LIFO, as before).
- Every collection, after the sweep, calls `aether.gorelease`. If the free list
  never fell below m slots since the previous collection, its bottom m slots
  were free for the whole cycle; each of them still marked is released
  (`MADV_DONTNEED` on all but its top page, which holds the record) and
  unmarked. The slots reused in the cycle are kept.
- A live record on the free list is `fatal error: aether: bad goroutine
  switch`.

**Why.** The 2026-12-01 benchmarks: c01_spawn spent 904 ms of 1,222 in the
kernel, one 64 MiB `madvise` per goroutine (0.89 µs each, measured), which
released nothing for goroutines that never left their top page. Nothing reads a
free slot, and no stack cell is read before it is written (D-021), so old
contents only reach the conservative collector through live frames: retention,
never unsafety. A per-exit release of less (64 KiB) still costs 0.57 µs;
releasing every free slot at each collection costs a call per slot per cycle.

**Consequences.** Resident memory of free stacks is bounded by the slots reused
in the last cycle, at the depth they reached; peak RSS is unchanged. A slot that
once went deep and is reused every cycle keeps its deep pages until idle for a
cycle (gc shrinks stacks; Aether's cannot move). A program that stops
allocating stops collecting and keeps its free stacks. Tests:
`TestGoroutineStackReuse` and its control, `TestGoroutineStackRelease` (peak RSS
with and without the release).

---

## D-063: Free heap pages kept up to the next cycle's budget

**Status:** Accepted (2026-12-01), on the owner's instruction to implement
optimization B1 of the runtime optimization plan. Amends D-046's sweep, which
released every free page at every collection.

**Decision.**
- The sweep's first pass is unchanged except that a page it frees is marked
  `.Lfreed` (1, never a valid entry) in the page table instead of 0, and
  nothing is released.
- A second pass, after the new `.Lnextgc` is set, walks the pages from the
  lowest. The first free pages, up to `.Lnextgc` bytes (the most the next cycle
  can allocate before it collects), are kept: those marked `.Lfreed` are zeroed
  in place, the others are zero already (fresh, released, or zeroed by an
  earlier sweep, and not allocated since). Free pages beyond the budget are
  released with `MADV_DONTNEED`. Every free page is 0 again in the page table,
  and `.Lhint` is the first free page.
- Under `AETHER_GCSTRESS=1` the budget is small (8 KiB plus an eighth of the
  live bytes), every page the sweep freed is first filled with
  `0xdeadbeefdeadbeef`, each kept page is checked to be zero, and the page table
  to hold no `.Lfreed`; a failure is `fatal error: aether: bad free page`.
- **Amended (2026-12-02), on the owner's approval of adjustment X:** when the
  heap must grow (`.Lpages` raises `.Lhigh`) and the last collection kept free
  pages, every free page is first released (`.Lshed`), once per cycle: the
  kept pages did not fit the request.

**Why.** The 2026-12-01 benchmarks: Aether's kernel time on allocating
workloads is page faults, about 1.5–1.9 µs each (m01, m02, g12, c02), because
every collection returned the free pages the next cycle immediately faulted in
again. Releasing and refaulting an 8 KiB page costs 4.0 µs; zeroing a resident
one 73 ns (measured). The budget is no new constant: it is pacing's. Pages
already free count against it even when not resident, so the error is always
toward keeping less; the lowest pages are kept because first fit allocates
them first. Alternatives: the previous cycle's budget in one pass (keeps a
dropped heap for a cycle more), releasing only pages idle for a cycle (needs a
per-page bitmap), lazy zeroing at allocation (changes what a free page means),
`MADV_FREE` (contents undefined, RSS reported high).

**Consequences.** Resident free heap pages after a collection are at most the
new `.Lnextgc`, max(live, 4 MiB), and are released when the heap grows past
them. Without that amendment, g13_maps/2,000,000 peaked 12.5% higher than
before: its map index arrays double, each larger than every free run below,
so no kept page was ever reused (traced: `benchmarks/2026-12-02-runtime-b1x`).
A program that grows the heap with large objects while churning small ones
pays, in that cycle, the faults it paid before D-063.
A collection's pause adds the zeroing of up to that many bytes and a second walk
of the page table. As before, a program that stops allocating stops collecting
and keeps what it has. Tests: `TestHeapPageReuse` (every kind of page reused by
every other, checked zero, with and without stress) and its control without the
zeroing, `TestHeapPageSentinelControl`, `TestHeapPageRetention` (minor faults
with the budget and with none), `TestHeapPageRelease` (peak RSS after the live
heap drops, with the release and with every page kept), `TestHeapGrowthRelease`
(peak RSS of a doubling array, with and without `.Lshed`).

---

## D-064: Live ranges split at calls; the `copy` operation

**Status:** Accepted (2026-12-02), on the owner's instruction to implement
step 1 of the register-allocation plan. Amends D-026's "a value live across a
call keeps its cell"; extends the IR (D-025).

**Decision.**
- **IR.** `vN = copy vM` produces its operand unchanged, of any value type but
  `tuple`. Only the backend makes copies; lowering never does. The verifier,
  printer, and interpreter support it.
- **Split** (`internal/amd64/split.go`, `EmitOptions.Split`, which `aether
  build` sets). Before allocation, on a clone of each SSA function within the
  allocator's limit, each value live across an instruction that clobbers
  registers (D-026's `clobbers`), other than constants, gets a cell value
  `s = copy v` right after its definition (after its block's φs, or after the
  entry block's last `param`). Uses that no register version of `v` reaches get
  a reload `copy s` just before them; a φ operand is read at the end of its
  edge's source block, before any comparison that selection may fuse into the
  branch; a block entering a loop `v` is live into reloads at its end, so a loop
  without calls does not reload in every iteration. Operands of `println` and
  `print` read `s`.
- Which version reaches each use is a forward must-analysis per value: on
  entry to a block, the version every incoming edge carries, or none. The
  greatest fixed point is sound because the start is fixed, so every version
  used dominates its uses and no φ is added.
- A split that takes a function past 2,000 values (D-027) is dropped.

**Unchanged.** No value is in a register across a call: only the cells `s`
are live across calls, and the allocator keeps them in cells as before. The
ABIs (D-011, D-030), the runtime, the collector's roots, and
`checkAllocation`, `checkSelection`, `checkArith`, and `checkR1` are
unchanged, and check the split code.

**Why.** Cell traffic was 14–36% of executed instructions on 20 of the 27
workloads of `benchmarks/2026-12-01-gc` (B1 there): a value live across any
call was read from memory at every use, even in loops without calls (qsort's
partition loop in g14_sort: 138 frame operands in the function, 12 with the
split). A copy in the IR keeps one location per value, so the emitter and
every checker apply unchanged and the split IR runs on the interpreter.
Alternatives: callee-saved registers (changes ABI-R1, the collector's roots,
and the goroutine switch); split intervals in the allocator (a location per
point, which every checker would have to learn).

**Consequences.** A value live across a call costs a store at its definition
even on paths without a call, and one reload per call region instead of one
read per use; a single use folded into an instruction becomes a reload and
the instruction. A loop that calls in every iteration still reloads its
values after each call, as gc does. **Step 2** (2026-12-02): operands of
`println` and `print` that have another use are split too, so they are in
registers but where printed (one only printed keeps its cell, which the
print reads anyway); the cell is written on the dominator path from the definition to
every point needing it, at the least loop depth and of those the latest,
moved off the definition's block only where every loop containing the new
block contains the definition, and only in reducible control flow
(`loopNest`); a reload with a single use where it is placed, or used only by
φ copies at its block's end, is dropped and the use reads the cell; and the
allocator spills the values with the least use weight, each use counting 8
to its loop depth (`useWeight`), instead of the fewest uses. Two sources of extra moves that the
split's φs exposed are avoided: a value feeding a join φ also prefers the registers of the loop φs
that join feeds (`preferences`), so reloaded loop values return to their
registers instead of forming a copy cycle on the back edge (b02_primes), and
a φ takes no cell that would make the parallel copy on an edge into its
block a cycle (`cycleCells`, amending D-058), which cost a move through
`%rcx` (gen0141, gen0286). Sharing a cell another φ's operand is read from
without a cycle stays allowed: it costs nothing. Tests: `TestSplitCalls`,
`TestSplitNative`, `TestSplitPartitionLoop`, `TestSplitPlacement`,
`TestShareCellsPhiCycle`,
`TestSplitDropsOverLimit` (`internal/amd64`), `TestSplitSuite`
(`cmd/aether`: every function of the S2 suite and the workloads split,
verified, and run on the interpreter).

---

## D-065: `float64` values in vector registers

**Status:** Accepted (2026-12-03), on the owner's instruction to implement
step 3 of the register-allocation plan. Amends D-026 (one register class) and
D-032 ("values never live in vector registers").

**Decision.**
- **Class.** With `EmitOptions.FloatRegs`, which `aether build` sets, every
  F64 value the allocator keeps in a register gets one of `%xmm2`–`%xmm15`, and
  no other value does. `%xmm0` and `%xmm1` stay scratch. Each class is spilled
  (by its own pressure, with D-064's weights) and colored on its own;
  `checkAllocation` tracks both and rejects a vector register for any value
  but an F64.
- **F32 stays in general registers.** Scalar single-precision instructions
  keep a vector register's bits 32–127, so an F32 there would lose its
  canonical form (the upper 32 bits zero) without a fix-up at each write.
- **Code** (`float.go`). F64 arithmetic computes in its result's register
  from the first operand, or from the second if it commutes, the other read
  from its register or cell; comparisons and conversions read their operands
  where they are. Constants reach a vector register through `%rax`, or as
  `xorpd` for +0.0. Every move between a vector register, a general
  register, and memory is a `movq`, so the parallel copies of φs and of
  ABI-R1, and its checker, are unchanged.
- **Runtime.** `aether.preempt` saves and restores the low 64 bits of
  `%xmm2`–`%xmm15` with the general registers: a `preempt` is not a call, so
  an F64 stays in its register across it, and the scheduler it calls runs
  float code. It now uses 240 bytes below `%rsp`, `aether.preemptentry` 248,
  within the 256 the stack's reserve allows a helper. Nothing else changes:
  calls, `goswitch`, and the helpers clobber every register (D-026), floats
  are passed and returned in general registers and the stack as before
  (D-011, D-030), and the collector scans the saved words as the rest of
  the stack; no pointer is ever in a vector register.

**Why.** Every float operation moved its operands into `%xmm0`/`%xmm1` and
its result back: `fmul` alone was 40% of g02_mandel's executed instructions
(`benchmarks/2026-12-01-gc`, B4). Executed instructions with FloatRegs, against
Phase 14: g02 −41.8%, g15 −21.2%, g03 −15.5%; workloads without floats
unchanged. Alternatives: F32 in vector registers too (a zeroing move after
each operation, for a type Go's numeric code rarely uses); a shared
register file (floats would compete with integers for 11 registers).

**Consequences.** A `float64` is in a vector register between calls and
across preemption points. Without the vector registers in
`aether.preempt`, `testdata/native/preempt_float.go` printed wrong results on
every run; with them it matches gc. Tests: `TestAllocateFloatRegs`,
`TestCheckAllocationClasses`, `TestNativeFloatRegs`, `TestNativeFloat` (every
float operation and gc's edge cases, with FloatRegs), and
`preempt_float.go` in `TestNativePrograms`.

---

## D-066: Inlining of direct calls

**Status:** Accepted (2026-12-02), on the owner's instruction to implement
step 1 of Phase 16. Adds a stage to `aether build`'s optimizer (D-027); no IR,
runtime, or convention change.

**Decision.**
- **Where.** After promotion, folding, and DCE of every function,
  `opt.Inline` visits the functions callees first, by the strongly connected
  components of the direct calls, so a callee is inlined as it will be
  emitted, its own calls inlined. Each function changed is folded and
  DCE'd again. `-O0` does not inline.
- **Mechanics** (`ir.Inline`). The callee's SSA body is cloned: params become
  the call's args, its memory objects new ones of the caller, its positions the
  call's (positions are in the caller's file). Its entry joins the call's block;
  each `ret` jumps to the rest of that block, which with a single `ret` is the
  `ret`'s own block, so a single-block callee adds no block; several `ret`s
  join with a phi per result, which replaces the call's value or its tuple's
  extracts. Every instruction of the callee is kept in order, `preempt`
  included.
- **Policy** (`opt/inline.go`). A `call` is inlined if the callee is in SSA
  form, returns, is not recursive (in no cyclic component), and costs at most
  60 (instructions other than `param`, `const`, `jump`, `ret`) at a call on a
  cycle of the caller's blocks, 20 elsewhere; its memory objects total at
  most 256 bytes; and the caller stays within 1,200 values and, if
  recursive, gains at most 256 bytes of memory objects. Indirect calls are not
  inlined. Unreferenced callees stay in the program.

**Why the semantics hold.** Everything a call does that a program can
observe is in the IR: no traceback is written (D-043), unwinding is explicit
checks after calls, `.rframe` is copied by the callee's own instructions,
and a memory object is only read where written since it came into being, so
one reused per call of the caller is indistinguishable from one per call of
the callee. What changes is the native stack: no frame for the callee, a larger
caller frame. Recursion is never inlined, so every level of a recursion keeps
its prologue's stack check and preemption at entry (D-060); an inlined
callee's entry `preempt` becomes an ordinary one, so an inlined body is
preempted where it was. The 1,200-value bound keeps functions below the
allocator's 2,000 (D-027) with room for the split's copies (D-064).

**Evidence** (`TestBenchCmpProfile`, executed instructions at the smallest
sizes, against D-065): g06 −59%, g03 −37%, g10 −28%, g12 −24%, g07 −14%, the
channel and scheduler workloads c01–c05, c07 −18% to −33%, g13 −12%;
recursive and call-free workloads unchanged. Budgets: above 60 nothing ran
fewer instructions; 60 at every call made the `fmt` program's `.text` 42%
larger, 60 in loops and 20 elsewhere 28%, with the same instructions within
5%.

**Consequences.** Larger code and slower builds of big programs (medians
of 5 pinned builds, WSL2): `.text` and `aether build` time +28% and +15% for
`s02_fmt` (1.08 to 1.25 s), +27% and +24% for `testdata/std/json.go`, +25%
and +23% for `testdata/net/http.go` (22.5 to 27.6 s); a workload without
imports, +7–16% and 3–4 ms. Run time (9 pinned rounds, largest sizes,
against D-065): g03 0.56×, g06 0.61×, g07 0.76×, c04 0.76×, c02 0.81×, c01
0.86×, c05 0.87×, g12 0.86×, g13 0.89×, g10 0.91×; g01 and g08 unchanged. Struct temporaries of inlined calls are still memory objects, which
scalar replacement (Phase 16 step 2) can then remove. Tests: `TestInlineSingleBlock`,
`TestInlineJoin`, `TestInlineLoopCallee`, `TestInlineErrors` (`internal/ir`),
`TestCallSCCs`, `TestInlinePolicy`, `TestInlineHot`, `TestInlineValueLimit`
(`internal/opt`), `TestInlineSuite`, `TestInlinePrograms` (`cmd/aether`).

---

## D-067: Scalar replacement of frame memory objects

**Status:** Accepted (2026-12-03), on the owner's instruction to implement
step 2 of Phase 16. Adds a stage to `aether build`'s optimizer after
inlining (D-066); amends D-034's "promotion applies only to slots". No IR
operation, runtime, or convention change.

**Decision.**
- **What** (`ir.Scalarize`, `scalarCandidates`). A local memory object of an
  SSA function is replaced by one SSA value per field if every use of every
  `addr` of it is the address operand of an `ldm` or `stm` at a `const`
  offset (so the address reaches no call, `move`, `padd`, phi, or store, and
  no other access can reach its bytes); each offset is always accessed with
  one type; no two fields overlap; it has at most 16 fields; and all its
  accesses are in reachable blocks. Heap objects (`alloc`) and global
  objects are never candidates.
- **How.** Each field becomes a slot and its accesses `load`s and `store`s,
  and SSA promotion's renaming (D-025, `promote`) runs again, now also on a
  function already in SSA form: its existing phis keep their place and their
  uses of a load, along a back edge too, take the load's value. Promotion
  fails, changing nothing, when a load or a phi has no store on some path; the
  object it names is then restored with all its accesses and the rest retried,
  so an object whose reaching stores cannot be proved stays in memory. Only
  the `ldm`, `stm`, and `addr` of objects replaced are removed; nothing moves.
  Objects with no access left are dropped. Each function changed is folded
  and DCE'd again. `-O0` does not scalarize.
- An access at a `const` offset outside the object, or not a multiple of its
  size, is valid IR when it never runs (an index folded to a constant behind
  a bounds check), so the verifier accepts it and the object stays in memory.

**Why the semantics hold.** With its address confined to field accesses at
known offsets, an object's bytes are written and read only by those
accesses, which never overlap partially, so each load reads exactly the
bytes of the last store to its field, of the same type, already canonical
(D-023). Calls, `move`, and other objects cannot reach it, so no memory
access is reordered.

**Evidence** (`TestBenchCmpProfile`, smallest sizes, against D-066): g10
−48% instructions (586.5M to 304.9M) and −83% non-cell memory operations,
g05 −14%, g07 −3%, g13 −3%; the others unchanged, frame-cell traffic
unchanged. Over the S2 suite and workloads (`TestScalarizeSuite`) 3,467
objects replaced and 815 kept, mostly passed to calls that are not inlined
(508) or indexed at variable offsets (196); none was kept for want of a
reaching store.

**Consequences** (against D-066, WSL2, CPU 6 pinned). Run time (9 rounds,
medians): g10 0.30× at all three sizes (2,121 to 645 ms at 400,000; 6.8× to
2.1× gc's), g13 0.89× at its smallest size, the rest within ±3% except two.
g07 at 30M 1.06× and at 100M 0.92× is placement: at eight code offsets its
median of medians is 0.997×. g05 is 1.04× at every size and every offset,
unresolved: its six counters move from the frame to registers with no copy
or spill, 14% fewer instructions, the same branches; the loop is denser (about
14 branches in 115 bytes, 200 before), a possible but unverified cause. Code
smaller: `.text` −10% for g10, −0.8% for `s02_fmt`, −1.0% for
`testdata/std/json.go` and `testdata/net/http.go`. Build time (medians of 5)
within ±3%: `s02_fmt` 1.23 to 1.27 s, `net/http` 27.3 to 27.2 s. Tests: `TestScalarizeStraight`, `TestScalarizeJoin`,
`TestScalarizeKept`, `TestScalarizeUnused`, `TestVerifyScalarized`
(`internal/ir`), `TestScalarizeSuite`, `TestScalarizePrograms`
(`cmd/aether`).

---

## D-068: Removal of redundant nil checks

**Status:** Accepted (2026-12-03), on the owner's instruction to implement
step 3 of Phase 16. Adds a stage to `aether build`'s optimizer after
scalarization (D-067); no IR, runtime, or convention change. Lowering still
checks before every access (D-035).

**Decision** (`opt.NilChecks`). An `eq` or `ne` of a `ptr` with `const ptr 0`
becomes its constant result where the pointer is proved not nil; folding then
removes the branch and the panic or unwinding it guards. Proofs:
- **Provenance**, everywhere: `alloc` (a zero-size one is
  `aether.zerobase`), `addr`, `str`, `funcaddr`; `padd` of a pointer not nil
  (its precondition keeps it in the object, or it is its operand); a phi all
  of whose values are not nil (greatest fixed point, so loops qualify).
- **A dominating comparison of the same SSA value**: in the blocks dominated
  by the branch's not-nil successor, if that successor's only predecessor is
  the branch's block.
Nothing is inferred from loads, calls, parameters, globals, earlier
accesses, or a check of another value, even one derived from the pointer.

**Why the semantics hold.** Only comparisons whose result is already
determined are replaced; no check that could fail is removed and nothing
moves, so every nil dereference panics where and when it did.

**Evidence** (`TestBenchCmpProfile`, smallest sizes, against D-067): g10
−11.8% instructions (the 13 checks of its `main`, all removed: the same count
as removing every check, measured unsoundly as an upper bound), g11 −37%, m02
−16%, g06 −9%, g07 −4%, m01 −4%, m03 −4%; the rest unchanged. Over the S2
suite and workloads, nil comparisons 6,910 to 4,706.

**Consequences** (against D-067, WSL2, CPU 6 pinned). Run time (9 rounds,
medians): g10 0.88× at all sizes (646 to 568 ms at 400,000; 2.07× to 1.81×
gc's), m02 0.94–0.97×, the rest within ±3% except g06 (1.04–1.07×) and g07
(1.14–1.22×), both placement: at eight code offsets their medians of medians
are 0.996× and 0.81×. g05 (D-067's unresolved regression) unchanged, 1.00×.
`.text` −12% for `s02_fmt`, −9% for `testdata/std/json.go`, −10% for
`testdata/net/http.go`; build time (medians of 5) down 1–5%. Tests: `TestNilChecks`
(`internal/opt`), `TestNilChecksSuite`, `TestNilCheckPrograms`
(`cmd/aether`).

---

## Research notes

Throwaway experiments run outside the repository on Ubuntu 24.04 under WSL2
(kernel 6.6.87), go1.26.1, GNU as and ld 2.42: E1–E12 on 2026-10-24, E13 on
2026-10-25/26, E14 on 2026-10-27.

- **E1: gc's observable behavior.** `println` writes to stderr; `int64` arithmetic
  wraps; division by zero panics with exit status 2, but `go run` reports 1. gc
  binaries have `.go.buildinfo`, `.note.go.buildid`, `.gopclntab`; `go version`
  exits 0 even for non-Go files. `print(1, 2); print(3)` writes `123`.
- **E2: binutils path.** Hand-written `_start` assembly, `as --64`, and
  `ld -static -nostdlib` give a static libc-free ELF; dotted symbols work;
  rebuilds were identical.
- **E3: `go/types` diagnostics.** It reports unused variables, constant overflow,
  constant division by zero, and positioned syntax errors.
- **E4: S1 cases against gc.** Every case in `SEMANTICS.md` §Subset S1 exits 0,
  writes nothing to stdout, and gives the recorded stderr.
- **E5: constants versus run-time arithmetic.** Overflowing constants are
  rejected where the same variable arithmetic wraps; oversized intermediates in
  an exact constant are accepted.
- **E6: binutils reproducibility.** Identical executables across directories and
  input names; no build-id by default.
- **E7: gc division and `println`.** `MinInt64 / -1` gives `MinInt64` with
  remainder 0 and no panic; truncation toward zero; a panicking `println`
  argument suppresses all its output; write errors (closed stderr, `/dev/full`)
  are ignored with exit 0.
- **E8: `go/types` probes.** No `func main` is accepted; `func main() int` and
  `var main = 1` are rejected; imports fail without an importer; untyped
  constants record as `int`; `var x int = 1.0` records `int` 1; a redeclared
  variable is in `Uses`, not `Defs`.
- **E9: process dependencies and tool environment.** gc rejects a missing `main`
  at link time; `os/exec` is a dependency of `go/importer` and `go/build` but not
  of `go/parser`, `go/types`, or `os`; `as` and `ld` work under `env -i
  LC_ALL=C`; output names do not change the bytes; `.s` files in a subdirectory
  without Go files can be embedded, but break `go build` in a package directory.
- **E10: x86-64 behavior.** `idivq` of `MinInt64` by −1 raises SIGFPE; shift
  counts are masked (a shift by 64 is a no-op); `negq`, `imulq`, and `addq` wrap
  as Go requires.
- **E11: `go/parser` comments.** Without `ParseComments`, directive comments are
  dropped.
- **E12: Phase 1 edge cases.** `func main() ()` is valid Go that `go/types`
  rejects; a body-less `main` is valid per the spec (found by fuzzing as an
  `internal` error); references to rejected package-level declarations must be
  `unsupported`; after `var main = 1` the "main is undeclared" check must not
  run.
- **E13: Phase 4 design gate.** The ABI-S0 prototype (D-011); `mmap` flags
  `0x20022` versus `0x24022`; under overcommit mode 0 a normal 16 GiB mapping
  fails while `MAP_NORESERVE` allows 1024 GiB; gc's `bool` and narrow integer
  printing; `print` writes `true-1false255-128`; a recursive call of `main()`
  builds and runs.
- **E14: gc's stack-overflow output.** Program output, then
  `runtime: goroutine stack exceeds 1000000000-byte limit`, a `runtime: sp=` line,
  `fatal error: stack overflow`, and a traceback; exit 2; about 4 s and 1 GB per
  run.
