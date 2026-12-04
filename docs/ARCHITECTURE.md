# Architecture

This describes how Aether turns Go source into an executable, what each stage
promises the next, and where the boundaries are. Decision IDs (`D-NNN`) refer
to [DECISIONS.md](DECISIONS.md), which wins if the two disagree.

## Pipeline

```
  prog.go ──► go/parser ──► go/types               reused (D-001, D-002)
                                │
  ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─   Aether from here on
                                ▼
              monomorphization (D-045), then go/types again
                                ▼
              range-over-func desugaring (D-055)
                                ▼
              subset gate (D-003) ──► unsupported diagnostics
                                ▼
              lowering ──► IR (D-004) ──► verifier
                                │      └► reference interpreter (test oracle, D-005)
                                ▼
              SSA promotion, constant folding, dead code elimination (D-006, D-027)
                                ▼
              inlining, scalar replacement, nil checks, then folding and DCE (D-066–D-068)
                                ▼
              amd64 backend: register allocation, instruction selection,
              frames, ABI-R1 calls, GNU assembly (D-026, D-029, D-031)
                                ▼
  prog.s + runtime rt/*.s ──► as ──► ld -static ──► ELF executable   (D-007, D-008)
```

`aether build -O0` skips promotion, folding, inlining, and register allocation and
emits every value in a stack cell, with the stack calling convention ABI-S0
(D-028).

The driver is `compile` in `cmd/aether/check.go`, which runs the stages in the
D-003 order. `aether check` stops after the IR verifier; `aether build`
(`cmd/aether/build.go`) continues to the executable. `aether tui` calls the same
functions in-process (D-061).

## Stages

### 1. Frontend (reused)

`internal/frontend` parses with `go/parser` (`ParseComments |
SkipObjectResolution`; comments are needed so the gate sees directives) and
type-checks with `go/types` (`GoVersion: "go1.26"`, `Sizes:
types.SizesFor("gc", "amd64")`). Parser and checker errors become `invalid`
diagnostics. It adds one program-level check `go/types` does not make:
`package main` must declare `func main`.

**The loader** (`frontend.Load`, D-049) is the `types.Importer`. It reads the
command-line files of `package main` from one directory, resolves imports of
the main module (nearest `go.mod`) and of the standard library
(`$GOROOT/src`, which must be go1.26), selects files as the go command does
for linux/amd64 with the tags `linux unix amd64 purego go1.1`…`go1.26`, and
type-checks packages bottom-up. Anything else is `unsupported`; an import cycle
is `invalid`.

**Overlays.** Some standard-library packages depend on gc's runtime, assembly,
or `//go:linkname`. Aether ships Go source for them, embedded from
`internal/frontend/_overlay/`:
- *replaced* packages are Aether's files only: `runtime`, `os`, `sync`,
  `sync/atomic`, `reflect`, `iter`, `internal/reflectlite`, `internal/godebug`,
  `internal/abi`, and a few others;
- *patched* packages keep GOROOT's files with some replaced or excluded
  (`overlay.go` lists them), or with bodies added to body-less runtime
  declarations (`patch.bodies`).

Body-less overlay functions listed in `frontend.Intrinsics` get their bodies
from lowering (`internal/lower/intrinsic.go`). `frontend.Linknames` maps a
body-less declaration that gc's linker would resolve to its target.

**Reachability** (`internal/frontend/reach.go`). After loading, every package
but `main` is pruned to what `main` can reach: `init` functions and
initializers with effects are roots, a reached declaration brings what it
names, and a reached type's method is kept when code names it or a reachable
interface has a method of that name and signature (D-055). The gate and
lowering see only the pruned program, so unsupported code that a program
cannot reach in a standard-library package is not reported.

Aether never imports `go/importer` or `go/build`, which can run the `go`
command (D-002).

### 1b. Monomorphization (D-045, D-052)

`internal/mono` replaces generic code by copies, one per instance, with the
type arguments written in place of the type parameters, and type-checks the
result again. Instances are named as gc names them (`Box[main.P]`). An
instance of another package's generic code is made by its *host*, the last in
initialization order of the generic's package and the packages its type
arguments come from, and is named by its *home*, the generic's package. The
host refers to other packages' declarations through *views*, synthetic
packages that are resolved back to the real declarations after the check.
Failures are `unsupported` (`generic-instance`, `generic-uninstantiated`).

### 1c. Range-over-func desugaring (D-055)

`internal/rangefunc` runs after a package's last type check. It rewrites each
range over a function into a call of the iterator with a function literal,
handles `break`, `continue`, `return`, and `goto` through a state variable, and
records the new nodes in `types.Info`, so later stages see ordinary code.

### 2. Subset gate (D-003)

`internal/gate` decides whether every construct is in the supported subset
(`SEMANTICS.md`). It is default-deny.
- **Pre-check**, before type checking, on the raw files: files in more than
  one directory, a package other than `main` on the command line, cgo,
  directives other than the few accepted ones (D-049), and an empty result list
  on `main` or `init` (`go/types` wrongly rejects that, D-019).
- **Typed walk**, after type checking, over every expression, including those
  inside constant expressions, using `types.Info` rather than syntax.

Precedence: pre-check `unsupported`, then `invalid`, then typed
`unsupported`. A rejection names a feature from the registry `gate.Features()`,
which must match the table in `SEMANTICS.md`.

Contract: if the gate accepts a program, lowering can handle every construct
in it. Anything later stages do not expect is an `internal` error.

### 3. Lowering

`internal/lower` translates the typed syntax tree of all packages into one IR
program. It fixes the evaluation order (strictly left to right, D-024),
materializes constants from `types.Info` values (never by machine arithmetic),
keys variables by `types.Object` identity, and maps source positions.

Representations chosen here:
- strings: a `ptr` and an `i64` length (D-033, D-037); slices: pointer,
  length, capacity (D-036);
- arrays and structs: memory objects in the frame, globally, or on the heap,
  laid out by `types.Sizes` (D-034);
- address-taken and captured variables: heap objects, since there is no escape
  analysis (D-035, D-040);
- methods: ordinary functions `T.M` with the receiver first (D-038);
- func values: the `ptr` of a closure whose first word is a code address
  (D-039);
- interfaces: two words, an itab or type descriptor and the data (D-041);
- maps: a heap header over an insertion-ordered entry array and a probed index
  (D-042);
- defer, panic, recover: heap records and explicit unwinding checks after
  calls, all in generated IR (D-043);
- goroutines and channels: the scheduler and channel operations are generated
  IR over three runtime primitives (D-048).

Operations that loop (string comparison, UTF-8, maps, channels, the
scheduler, panic printing) are IR functions that lowering adds to the program
when it uses them, so the interpreter and both backends run the same code.
Generated names start with `.` (`.streq`, `.mapaccess3`), so they cannot
clash with Go identifiers; symbols are qualified by package (`main.F`,
`main.T.M`, `main..streq`, `strings.Index`).

Lowering also inserts preemption points (`preempt`) at loop heads, backward
`goto`s, and function entries, except in overlay files and generated code
(D-059, D-060).

No `go/ast`, `go/types`, or `go/token` value is reachable from the IR.

### 4. IR (D-004, D-021, D-023, D-025)

`internal/ir` imports no `go/*` package. Each operation's exact meaning is
documented on its constant in `ir.go`; this section is the summary a backend or
interpreter may rely on.

**Structure.** A program is a list of functions, global variables, global
memory objects, and string constants. Its entry is `main`; an optional `Init`
runs package initialization first. A function has parameters, results, slots
(local variables), local memory objects, and blocks; `Blocks[0]` is the entry.
A block is a list of instructions ending in exactly one terminator. An
instruction with a result is a value `vN`; operands refer to earlier values.

**Types.** `bool`, `i8`–`i64`, `u8`–`u64`, `f32`, `f64`, `ptr`, and `tuple`
(only the result of a multi-result call). Every value is one 64-bit word in
canonical form: signed types sign-extended, unsigned zero-extended, `bool` 0
or 1, floats as their IEEE bits (`f32` zero-extended).

**Operations.**

| Group | Operations |
|---|---|
| Constants and variables | `const`, `load`/`store` (slots), `gload`/`gstore` (globals), `param` |
| Integer arithmetic | `add sub mul neg div rem and or xor andnot com shl shr conv`; wrap at the type's width, never trap |
| Comparison and logic | `eq ne lt le gt ge not` |
| Floating point | `fadd fsub fmul fdiv fneg feq fne flt fle fgt fge itof ftof ftoi` (D-032) |
| Memory | `str`, `loadb`, `addr`, `ldm`, `stm`, `alloc` (optionally noscan, D-047), `padd`, `move` |
| Calls | `call`, `funcaddr`, `callind`, `extract` |
| Goroutines | `gonew`, `goswitch`, terminator `goexit` (D-048) |
| System | `sys` with a closed set of kinds: `exit write read argc argptr arglen envc envptr envlen syscall gc cpufma rand specials ticks preempt` |
| Output | `print`, `println` |
| SSA | `phi`; `copy`, made only by the backend (D-064) |
| Control | terminators `jump`, `branch`, `ret`, `panic K`, `goexit`; `preempt` |

`div`, `rem`, and shifts have preconditions (nonzero divisor, unsigned count)
that lowering guarantees with explicit checks branching to `panic K`, so every
operation is total on valid IR. Panic kinds are a closed set: `divide`,
`shift`, `index`, `nil`, the seven slice-bounds kinds, `makelen`, `makecap`,
`growlen`, `msg` (a message made at run time), `exit`, and `fatal`.

**Two forms.** Lowering produces *ordinary* functions: values are local to
their block and anything crossing blocks goes through a slot. `ir.Promote`
turns a function into pruned *SSA* form (`Func.SSA`), with no slots and with
φs whose operands name explicit incoming edges `ir.Edge{From, Index}`, so
parallel edges are representable (D-025).

**Invariants** (`ir.Verify` reports every violation, naming the function,
block, and instruction):
1. Names are unique; `main` exists and has no parameters or results.
2. Every block is reachable and ends in exactly one terminator; branch targets
   are blocks of the function; a `branch` condition is `bool`.
3. Operand counts and types match each operation; constants are in range for
   their type.
4. *Ordinary functions:* operands are defined earlier in the same block, and
   every `load` is preceded by a `store` on every path (a "must be stored"
   dataflow: the entry starts empty, other blocks start full, iterated to the
   greatest fixed point).
5. *SSA functions:* no slots, loads, or stores; one definition per value;
   every use dominated by its definition; φs first in their block, not in the
   entry, one operand per incoming edge in canonical order, each operand
   available at the end of its edge's source.
6. `param` only in the entry block; `ret` matches the results; calls match the
   callee's parameters; `extract` only of a tuple call in the same block; no
   call of `Init`.
7. Globals, memory objects, string constants, and `sys` and panic kinds are
   valid.

A verifier failure on lowered IR is an `internal` error. The verifier checks
form, not meaning. Lowering additionally guarantees exact constants, one slot
per variable, Go's evaluation order, and real source positions; the IR goldens
and differential tests check those.

**Text format.** `Program.String` prints deterministically for golden tests.
There is no parser. For example:

```
func main @prog.go:3:6
  slot s0 x i64 @4:2
b0:
  v0 = const 6 @4:7
  store s0, v0 @4:2
  v1 = load s0 @5:10
  v2 = neg v1 @5:13
  println v1, v2 @5:2
  ret @6:1
```

### 5. Reference interpreter (D-005)

`internal/interp` executes IR directly. It imports only `ir` and verifies the
program before running anything. It is a test oracle with no command and no
performance goals. It runs goroutines as separate explicit frame stacks, makes
a program's file system calls through the host (Linux x86-64), and treats a
violated operation precondition as an interpreter error, never as a Go panic.

### 6. Optimizer

`internal/opt`, run by `aether build` after promotion (not with `-O0`):
- **Constant folding** (`opt.Fold`): pure instructions with constant operands,
  branches on constants, phis with one value; removes unreachable blocks.
- **Dead code elimination** (`opt.DCE`): keeps instructions with effects and
  their operands, transitively.
- **Inlining** (`opt.Inline`, mechanics in `ir.Inline`, D-066): after the two
  above on every function, direct calls of small non-recursive callees,
  callees first, then both again in each function changed.
- **Scalar replacement** (`ir.Scalarize`, D-067): after inlining, each frame
  memory object whose address only reaches field loads and stores at constant
  offsets becomes SSA values, one per field, unless a field's reaching store
  cannot be proved; then folding and DCE again.
- **Redundant nil checks** (`opt.NilChecks`, D-068): comparisons with nil of
  pointers proved not nil, by provenance or a dominating check of the same
  value, become constants; folding removes the branch.

Copy propagation has nothing to do after promotion. The remaining register
moves are reduced by coalescing in register allocation
(`EmitOptions.Coalesce`).

No pass may change output, exit status, or the order of panics; none may
reorder side effects or assume that signed overflow cannot happen. Every call
is assumed to read and write all memory, so no memory access moves across a
call (D-024, D-048). Passes are checked by the tests in `TESTING.md`
§Optimization cross-checks.

### 7. Backend (`internal/amd64`)

The backend reads only IR (a dependency test enforces that it imports no
`go/*` package) and emits GNU assembly in AT&T syntax.

**Default build.**
- **Register allocation** (`regalloc.go`, D-026): greedy coloring in
  dominator-tree preorder over SSA liveness, with spill-everywhere when
  pressure exceeds the 11 allocatable registers (`%rbx`, `%rsi`, `%rdi`,
  `%r8`–`%r15`), or for `float64` values, a class of their own, the 14
  vector registers `%xmm2`–`%xmm15` (D-065). No value lives in a register
  across a call: such values stay in frame cells, which the collector
  scans. Before allocation, each value
  live across a call is split (`split.go`, D-064): a `copy` to its cell after
  its definition and reloads after calls, so it is in a register between
  calls. `checkAllocation` verifies every allocation independently.
- **Instruction selection** (`select.go`, `arith.go`, D-029): immediates as
  operands, compare-and-branch fusion, register forms of arithmetic, jump
  threading. `checkSelection` and `checkArith` verify them.
- **Calling convention ABI-R1** (`abir1.go`, D-030, D-031): arguments 0–5 in
  `%rdi %rsi %r8 %r9 %r10 %r11`, a single result in `%rax`; further arguments
  and multiple results stay at their ABI-S0 stack positions. All registers but
  `%rbp` and `%rsp` are caller-saved. `checkR1` verifies entry and call-site
  copies.
- **Size limits** (D-027): a function over 10,000 IR instructions or
  blocks × slots over 1,000,000 stays slot-based; over 2,000 values after
  promotion it gets no registers. Both paths are correct, only slower.

**`-O0`.** `amd64.Emit` on the unpromoted program: every value in a cell,
fixed instruction sequences through `%rax`, ABI-S0 calls (D-011): arguments and
results in the caller's outgoing area at the bottom of its frame, read by the
callee at `16+8i(%rbp)`.

**Frames.**

```
 8(%rbp)                  return address
 0(%rbp)                  saved %rbp
-8(%rbp) ...              slot words, then value cells, then local memory objects
 ... (%rsp)               outgoing area (calls that pass words in memory)
```

Values never live at the same time share a cell, and slots a word
(`cells.go`, D-058; verified by `checkCells`). The frame size is rounded to 16
and limited to 1 GiB. Every prologue checks the frame against the stack limit
before writing anything:

```
f:  movq  aether.stacklimit(%rip), %rax    # aether.stackguard when the entry is a preemption point
    addq  $Size+8, %rax
    cmpq  %rax, %rsp
    jb    aether.stackoverflow
    pushq %rbp
    movq  %rsp, %rbp
    subq  $Size, %rsp
```

D-011 has the proof that this bound is exact. D-060 explains how the same check
doubles as the preemption check at function entry.

**Scratch registers.** `%rax` (accumulator, free at entry for the check),
`%rcx` (divisor, shift count, φ-cycle breaking, indirect call target), and
`%rdx` (division high half) are never allocated.

**Details.** Narrow integer results are re-canonicalized after each operation.
Signed division by −1 avoids `idivq` (which faults on `MinInt / -1`), and shift
counts at or above the width are handled with `cmov` (x86 masks the count).
Floats are computed with SSE2: a `float64` in its vector register (D-065), a
`float32`, which stays in a general register, in `%xmm0`/`%xmm1`. φs become
parallel copies on each incoming edge, with critical edges split only in the
emitted code. Globals and global memory objects are `.bss`
(pointer-free ones in section `aether_noscan`). Symbols with characters other
than letters, digits, `_`, and `.` are quoted.

The output contains no paths, times, or host data. Each instruction's code is
preceded by a comment with the IR instruction and its position, and the file
ends with an empty `.note.GNU-stack` section.

### 8. Assembly and linking (D-007, D-008)

GNU `as` and `ld` are accepted as long-term dependencies. Aether owns every
decision up to fully specified assembly; `as` only encodes it into ELF objects
and `ld` only links them. `internal/toolchain` is the only package that starts
processes.

**Commands**, in a fresh work directory, with the environment `LC_ALL=C` only:

```
as --64 -o prog.o prog.s
as --64 -o <file>.o <file>.s      # each runtime file, in name order
ld -static -nostdlib -e _start -o a.out prog.o <runtime objects>
```

Only these fixed names are passed to the tools, never user paths.

**Tool identification.** Each tool is found on `PATH` (which is also the way
to override it) and resolved to an absolute path. `as --version` must start
with `GNU assembler` and name an `x86_64-` target; `ld -V` must start with
`GNU ld` and list `elf_x86_64`. Any failure is a `tool` diagnostic naming the
tool, the path, the version line, and the tool's stderr (exit 5).

**Work directory and output.**
- The work directory is created only after the program has been checked and
  emitted, so invalid and unsupported programs never run a tool. It is removed
  afterwards unless `-work` is given (`WORK=DIR` is printed).
- `-x` logs every command as `LC_ALL=C /abs/path args…`, each tool's version
  line, and the work directory.
- The linked executable is copied to a temporary file next to the output,
  made mode 0755, and renamed over it only after every step succeeded. On any
  failure the output path is left as it was.
- An output that is a directory, a symbolic link, another non-regular file, or
  the input itself (also through a hard link) is refused before building
  (exit 2).
- **Limits:** the output check is not atomic with the final rename; cleanup
  does not run if the process is killed by a signal; the output is not
  `fsync`ed.

**Reproducibility.** Fixed argument lists and environment, fixed relative
file names, and no paths, timestamps, or build-ids in the assembly or linker
options. Identical inputs give byte-identical executables, independent of the
work directory and the output name.

### 9. Runtime (D-009)

The runtime is hand-written GNU assembly in `internal/amd64/rt/*.s` (a
directory with no Go files, embedded with `//go:embed`), plus Go code in the
overlay packages and IR that lowering generates. No libc, no gc runtime.

| File | Contents |
|---|---|
| `start.s` | `_start`: maps the main stack, saves `argc`/`argv`/`envp`, opens `/dev/null` on closed fds 0–2, calls `main.init` and `main.main`, exits 0; the `sys` helpers; most panic and fatal-error helpers |
| `print.s`, `float.s`, `pow10.s` | `print`/`println` of integers, floats (gc's shortest format, D-032), strings, `bool` |
| `heap.s` | allocator and the conservative mark-sweep collector (D-046), weak handles and cleanups (D-057) |
| `slice.s` | `memmove` and the index and slice-bounds panics |
| `goroutine.s` | goroutine stacks and the context switch (D-048) |
| `preempt.s` | the `SIGURG` handler, CPU-time timer, and preemption entry (D-059, D-060) |

**Stacks.** The main stack is max(256 MiB, `aether.mainstack`) with a guard
page and a 4 KiB reserve below the limit, mapped without `MAP_NORESERVE` so
that a host without memory fails cleanly at start (V-1). Each other goroutine
gets a 64 MiB slot in one 8 TiB `MAP_NORESERVE` region, at most 131,072 at
once. Overflow is detected by the prologue check, not by guard pages, and
prints `fatal error: stack overflow` (V-2).

**Heap.** A 64 GiB `MAP_NORESERVE` reservation in 8 KiB pages with 32 size
classes and large-object runs. A collection starts after the larger of 4 MiB
and the live bytes have been allocated. The roots are every goroutine's stack
and `.bss`, so no heap pointer may live only in a register across
`aether.alloc`, and no section but `.bss` may be writable. `AETHER_GCSTRESS=1`
collects frequently and poisons freed memory, for tests.

**Scheduling** is gc's single-P order in generated IR (`lower/chan.go`): new
and woken goroutines go to `runnext`, a 10 ms time slice measured with
`rdtsc` lets the run queue in, and with every goroutine blocked the program
sleeps until the next timer or ready descriptor, or reports a deadlock. Timers
are gc's `time` package with a Go runtime part in Aether's `time/runtime.go`
(D-054). The network poller is epoll in `internal/poll/aether.go`, polled by
the scheduler (D-056, D-058).

## Runtime integration boundary

The compiler may call only the runtime symbols in this table, and the runtime
may assume only what it states about compiled code. "The helper interface"
means: `%rsp` 16-byte aligned at the call; arguments in `%rdi`, `%rsi`,
`%rdx`; a result in `%rax`; `%rbx`, `%rbp`, `%r12`–`%r15` preserved; every
other register may be clobbered.

| Symbol | Provided by | Contract |
|---|---|---|
| `_start` | runtime | Process entry. Maps a stack of max(256 MiB, `aether.mainstack`) bytes, stores its limit in `aether.stacklimit`, calls `main.init` and then `main.main` on it, then exits 0. Exits 2 with a fatal error if the stack cannot be mapped. |
| `aether.mainstack` | compiler | Read-only 8-byte datum: the bytes `main.main` or `main.init`, whichever needs more, uses below `_start`'s call, excluding the helpers' own use. |
| `main.init` | compiler | Package initialization (D-023), or only `ret` if there is none. No arguments, no results; called once by `_start`, with `rsp` 16-byte aligned before `call`. No register survives it. |
| `main.main` | compiler | Aether-compiled `main`. No arguments, no results. Called with `rsp` 16-byte aligned before `call`. |
| `main.<name>`, `<pkg>.<name>` | compiler | Every other Aether-compiled function, called only from compiled code: under ABI-R1 (D-030, D-031) in the default build, under ABI-S0 (D-011) with `-O0`. |
| `aether.stacklimit` | runtime | Writable 8-byte word: the stack limit `L` every prologue checks against (D-009, D-011), that of the running goroutine. |
| `aether.stackguard` | runtime | The limit, or bit 63 alone while a preemption is requested; checked instead of `aether.stacklimit` by prologues whose entry is a preemption point (D-060). |
| `aether.stackoverflow` | runtime | Entered by `jb` from a prologue, with `%rsp` at least `L` − 8. Writes `fatal error: stack overflow` to fd 2 and exits 2; uses at most 24 bytes below `L`. |
| `aether.preemptentry` | runtime | Entered from a prologue's failed guard check; calls `aether.preempt` if the frame fits the real limit, otherwise continues at `aether.stackoverflow` (D-060). |
| `aether.preemptreq`, `aether.preempt`, `aether.preemptstart` | runtime | The request flag a `preempt` tests; the call that saves every general register and `%xmm2`–`%xmm15` (D-065) and calls the registered scheduler function; the setup of the `SIGURG` handler and CPU-time timer, which exits with a fatal error if any step fails (D-059, D-060). |
| `aether.printint`, `aether.printsp`, `aether.printnl` | runtime | Print one `int64` (in `%rdi`) in decimal / a space / a newline to fd 2, under the helper interface. Write errors other than `EINTR` are ignored. |
| `aether.printuint`, `aether.printbool` | runtime | Print `%rdi` as an unsigned decimal, or as `true`/`false` for 1/0, as `aether.printint`. |
| `aether.printfloat64`, `aether.printfloat32` | runtime | Print the `float64` whose bits are in `%rdi`, or the `float32` in its low 32 bits, as gc's `print` does (shortest `'g'` form, D-032). Use no vector register and at most 120 bytes below `%rsp`. They read `aether.pow10` (`rt/pow10.s`, generated by `TestPow10Table`). |
| `aether.printstr` | runtime | Prints the `%rsi` bytes at `%rdi` exactly (D-033). |
| `aether.panicdivide`, `aether.panicshift` | runtime | Write `panic: runtime error: integer divide by zero` or `... negative shift amount` and a newline to fd 2 and exit 2; never return. |
| `aether.panicindex`, `aether.panicindexu` | runtime | Write `panic: runtime error: index out of range [i] with length n`, with the index `i` in `%rdi` (signed or unsigned) and the length `n` in `%rsi`, or only `... [i]` for a negative signed index, as gc does, and exit 2. |
| `aether.panicnil` | runtime | Writes `panic: runtime error: invalid memory address or nil pointer dereference`, without gc's signal line, and exits 2 (D-035). |
| `aether.panicbounds` | runtime | Writes `panic: runtime error: slice bounds out of range ` and gc's format for the error numbered `%edx`/2 from `ir.PanicSliceAlen`, with x in `%rdi` (signed if `%edx` is odd) and y in `%rsi`, and exits 2 (D-036). |
| `aether.panicmakelen`, `aether.panicmakecap`, `aether.panicgrowlen` | runtime | Write `panic: runtime error: makeslice: len out of range`, `... makeslice: cap out of range`, or `... growslice: len out of range`, and exit 2 (D-036). |
| `aether.panicmsg`, `aether.panicexit`, `aether.panicfatal` | runtime | Write `panic: ` and a run-time message (D-041), nothing (after generated code printed the panics, D-043), or `fatal error: ` and a message (D-048), and exit 2. |
| `aether.alloc` | runtime | Returns in `%rax` the address of `%rdi` new zero bytes, 8-byte aligned, from the collected heap (D-046); for 0 bytes, `aether.zerobase`. Writes `fatal error: runtime: out of memory` and exits 2 when a request does not fit after a collection. Uses at most 256 bytes below `%rsp`. |
| `aether.allocnoscan` | runtime | `aether.alloc` for an object that holds no pointer, whose words the collector does not scan (D-047). |
| `aether.zerobase` | runtime | The address of every zero-size allocation (D-035). |
| `aether.stacktop`, `aether.gcstress` | runtime | Set by `_start` and kept current by the switch: the top of the running stack, and 1 if the environment has `AETHER_GCSTRESS=1` (D-046). |
| `aether.memmove` | runtime | Copies `%rdx` bytes from `%rsi` to `%rdi` as if through a temporary, so the ranges may overlap (D-036). |
| `aether.gonew`, `aether.goswitch`, `aether.goexit` | runtime | Create a suspended goroutine for an IR function with no parameters or results and return its handle; switch to a handle (0 is main), saving `%rbx`, `%rbp`, `%r12`–`%r15`; end the running goroutine and switch (D-048). |
| `aether.exit`, `aether.syswrite`, `aether.sysread`, `aether.argc`, `aether.argptr`, `aether.arglen` | runtime | The `sys` kinds (D-049): `exit_group(%rdi)`; one `write` or `read` of `%rdi`, `%rsi`, `%rdx`, returning the byte count or the negated errno; the number of arguments and the address and length of argument `%rdi`. They use no stack. |
| `aether.envc`, `aether.envptr`, `aether.envlen`, `aether.syscall6` | runtime | The environment, as the arguments (D-051); and one Linux system call whose seven words (number and six arguments) are at `8(%rsp)` to `56(%rsp)`, the caller's outgoing area, returning the result or the negated errno. |
| `aether.gc`, `aether.setspecials` | runtime | Run a collection (`runtime.GC`); register package runtime's table of weak handles and cleanups with the collector (D-057). |
| `aether.cpufma`, `aether.rand`, `aether.cputicks` | runtime | CPUID/XGETBV's FMA and AVX support (D-053); a wyrand value seeded by `getrandom`; `rdtsc` (D-058). |
| `aether.write` | runtime | Writes `%rdx` bytes at `%rsi` to fd 2, for the runtime's own use (`_start`'s fatal error). Generated code does not call it. |

Some features need far more runtime than others: strings, slices, and maps
need only the allocator; interfaces need type descriptors and itabs, which
lowering emits as data; `defer`, goroutines, channels, and maps are generated
IR; reflection uses full type descriptors emitted only for programs that
import `reflect` or `internal/reflectlite`.

## Package boundaries

Packages exist only where there is code and tests for them (D-016).
Everything is under one module.

| Package | Contents | May depend on |
|---|---|---|
| `cmd/aether` | CLI: `check`, `build`, `tui`; stage order in `check.go` | everything below |
| `internal/diag` | diagnostics, classes, rendering, exit codes | nothing; no `go/*` |
| `internal/frontend` | loader, parse, type-check, overlays, reachability | `go/*`, `diag` |
| `internal/mono` | monomorphization (D-045, D-052) | `frontend`, `diag` |
| `internal/rangefunc` | range over functions (D-055) | `frontend`, `diag` |
| `internal/gate` | subset gate | `frontend`, `diag` |
| `internal/lower` | typed syntax → IR | `frontend`, `ir`, `diag` |
| `internal/ir` | IR, builder, verifier, printer, dominators, SSA promotion, inlining and scalar replacement mechanics | nothing; no `go/*` |
| `internal/interp` | IR interpreter | `ir` |
| `internal/opt` | constant folding, dead code elimination, inlining, redundant nil checks | `ir` |
| `internal/amd64` | backend; runtime sources in `rt/*.s` | `ir`; no `go/*` |
| `internal/toolchain` | find, identify, and run `as` and `ld` | — |
| `internal/tui` | terminal UI (D-061) | `diag` only; compiles through a runner from `cmd/aether` |

Dependency rules, enforced by `cmd/aether/deps_test.go` on `go list -deps` for
compiler (not test) code:
- `diag`, `ir`, and `amd64` import no `go/*` package; the backend sees only IR.
- Only `toolchain` imports `os/exec`, and no other package reaches it
  transitively except through `toolchain`. Nothing imports `go/importer` or
  `go/build`.
- `syscall` is imported only by `toolchain`, by the interpreter's system-call
  emulation (`internal/interp/syscall_linux_amd64.go`), and by the TUI's
  terminal layer (`internal/tui/term_linux.go`), each limited to names that
  cannot start a process.
- Nothing imports `cmd/aether`.
- Architecture-specific code lives only under `internal/amd64`. A shared target
  interface is extracted only when a second architecture exists.

## Diagnostics and error propagation

- **Classes** (D-003): `invalid` (not valid Go), `unsupported` (valid Go
  outside the subset, with a feature name), `internal` (a compiler bug), and
  `tool` (GNU `as`/`ld`).
- **Rendering** (D-018): `file:line:col: class: message`, plus ` [feature]`
  for `unsupported`, one line each, sorted by position. Positions ignore
  `//line` directives. Files are named relative to the command line, or as
  `$GOROOT/src/...` and `$AETHER/...` for standard-library and overlay files.
- **Propagation.** A stage runs only if the earlier ones reported no errors.
  Stages after the gate never produce `invalid` or `unsupported`. A panic
  inside Aether is recovered by the driver and reported as `internal`.
- **No output on failure.** Nothing is created at the output path on any
  error, and an existing file there is left untouched.

| Exit code | Meaning |
|---|---|
| 0 | success |
| 1 | `invalid` |
| 2 | usage error; for `build`, also an unwritable work directory or output (D-022) |
| 3 | `unsupported` |
| 4 | `internal` |
| 5 | `tool` |

If one run produces several classes, the code follows the precedence
`internal`, `tool`, `invalid`, `unsupported`.

## Not implemented

Development ended with Phase 16 (`ROADMAP.md` §Final state). These were never
built:

- Debug information (DWARF) is not emitted.
- No escape analysis: every address-taken variable is on the heap.
- Scalar replacement is limited to frame memory objects whose address reaches
  only field loads and stores at constant offsets (D-067); heap and global
  objects, and any other frame object, stay in memory.
- No value lives in a register across a call; there are no callee-saved
  registers (D-026, D-064).
- One OS thread for all goroutines; OS threads would need a new decision
  (D-048).
- A precise or moving collector would need stack maps the backend does not
  produce (D-046).
