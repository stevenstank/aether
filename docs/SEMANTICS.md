# Semantics and supported subset

This document defines which Go programs Aether accepts and how their behavior
relates to gc's. It does not restate the Go specification. Aether's support
for a feature is defined here, never by the fact that `go/parser` or
`go/types` accepts it (D-001, D-002, D-003).

## Reference

- **Normative:** *The Go Programming Language Specification*, language version
  go1.26, and *The Go Memory Model* (June 6, 2022).
- **Oracle, not authority:** gc go1.26.1. Where gc and the spec disagree, the
  spec wins and the difference is recorded here.

## Rules

- The gate is default-deny. A construct is supported only if this document
  says so and the support matrix lists tests for it.
- A program the gate accepts must compile correctly or fail with an `internal`
  error. It must never be silently miscompiled.
- **Compile-time semantics** come from `go/types`: validity, name resolution,
  typing, untyped constant arithmetic, "declared and not used", constant
  division by zero. A constant expression's value is the one `go/types`
  recorded; it is never computed with machine arithmetic. Aether adds the
  program-level checks gc makes outside its type checker: `package main` must
  declare `func main` (`go/types` accepts it without one).
- **Run-time semantics** are Aether's: evaluation order, wraparound, panics,
  memory layout, `defer`, goroutines, and everything the runtime does.
- Adding a feature means updating the gate, lowering, the interpreter, the
  backend, the tests, and this document in the same change.

## Semantic policies

### Integer overflow and constants

- Constant expressions are exact and checked by `go/types`. A constant that
  does not fit its type is `invalid`, even where the same arithmetic on
  variables would wrap.
- Non-constant integer arithmetic wraps at the type's width. Optimizations
  never assume signed overflow cannot happen.
- Division truncates toward zero, and the remainder has the sign of the
  dividend. `MinInt / -1 == MinInt` and `MinInt % -1 == 0`, with no panic (x86
  `idiv` faults on this, so the backend avoids it). A zero divisor at run time
  panics.
- A shift count at or above the width gives 0, or the sign fill for `>>` of a
  signed value. A negative count panics.
- `int`, `uint`, and `uintptr` are 64 bits.

### Evaluation order

- The spec fixes the order of calls, method calls, receives, and `&&`/`||`
  (which short-circuit), but leaves their order relative to other operands
  unspecified (spec §Order of evaluation).
- **Aether's order:** operands strictly left to right, with side effects in
  that order in the IR. No later pass may reorder a call, a panic check, or a
  global access (D-024).
- **gc's order** (go1.26.1, observed): every call in a statement is evaluated
  first and the other operands after them, even `-x` or `x + 0`. So these
  behave differently, and both are allowed (divergence V-4):
  - a variable read before a call that assigns it: `x + f()`, `g(x, f())`,
    `a, b := x, f()`, `return x, f()`;
  - a division, shift, index, or nil check that panics before a call:
    `println(1/z, f())` with `z == 0` calls `f` and then panics under gc, and
    panics without calling `f` in Aether;
  - `string(b)` before a call that changes `b`'s elements, and a method's value
    receiver copied before a call among its arguments that changes it.
- In an assignment, the index operands of each target are evaluated with the
  right-hand side, and the target's checks happen when it is assigned (spec
  §Assignment statements). So in `a[i()] = f()` both calls run before an index
  panic, as with gc.
- Package variables are initialized in `types.Info.InitOrder`; packages in the
  spec's order (repeatedly the first, by import path, whose imports are done).
- Differential tests never depend on these differences (`TESTING.md`).

### Memory

- There is no escape analysis. Every variable whose address is taken, or that
  a closure captures, lives on the heap from its declaration.
- Nil dereferences, index and slice-bounds violations, and the other run-time
  errors are explicit checks in the generated code, never hardware faults.
- The heap is collected by a conservative, non-moving mark-sweep collector
  (D-046). Objects never move.

### Concurrency and the memory model

- All goroutines run on one OS thread (D-048). A goroutine switches inside
  channel operations, `select`, `sync` waits, `Gosched`, at its end, and, once
  its time slice of about 10 ms is used up, at the head of a loop iteration, a
  backward `goto`, or a function entry (D-059, D-060). Code in Aether's
  overlay packages is never preempted.
- So every execution is sequentially consistent, which satisfies the memory
  model for every program, racy ones included. Aether does not try to match
  gc's behavior for racy programs.
- **Optimizer invariant:** every call may read and write all memory. No pass
  keeps a memory value across a call or moves a memory access across one.
  Every happens-before edge from a channel operation is a call.

### `print` and `println`

The spec calls these bootstrapping builtins that may not stay in the language.
Aether supports them as compiler builtins, matching gc:
- output goes to stderr only;
- `println` separates arguments with one space and ends with a newline;
  `print` writes neither;
- all arguments are evaluated before anything is written;
- integers in decimal, signed or unsigned by type; `bool` as `true`/`false`;
  floats in gc's shortest `'g'` form with `NaN`, `+Inf`, `-Inf`, and `-0`;
  strings as their exact bytes;
- write errors are ignored; short writes are continued and `EINTR` retried.

Pointers, slices, maps, func values, interfaces, channels, arrays, structs,
complex numbers, and `unsafe.Pointer` cannot be printed
(`println-argument-type`): gc prints addresses or a format Aether does not
reproduce.

## Known divergences from gc

Every supported feature is tested against a gc-built binary, comparing
stdout, stderr, and exit status (D-014). Where Aether is known to differ, the
test harness applies the normalization listed here and nothing else.

| ID | Area | Divergence | Normalization in tests |
|---|---|---|---|
| V-1 | Startup | If the main stack cannot be mapped (for example under a small `ulimit -v`), the program prints `fatal error: cannot allocate the main stack` and exits 2 before `main` runs. | None: no differential test runs under such limits. `TestRuntimeStack` checks this path. |
| V-2 | Stack overflow | Aether's main stack is at least 256 MiB and a goroutine's 64 MiB, where gc allows 1e9 bytes, so recursion overflows at a different depth. Aether prints only `fatal error: stack overflow`; gc adds `runtime:` lines and a traceback. Both exit 2. | The overflow comparison rule below (`TestStackOverflowAgainstGc`). |
| V-3 | Panics | A panic prints its `panic: ` lines (and `[recovered]` marks) as gc does, but no goroutine traceback, and for a nil dereference no `[signal SIGSEGV …]` line. A fatal error prints only gc's `fatal error: ` line. Both exit 2. | The panic comparison rule below (`panicPrefix`). |
| V-4 | Evaluation order | Strict left to right where gc evaluates calls first (§Evaluation order). | None: test programs never combine, in one statement, a call with an operand it may change or with an operation that may panic. `TestGlobalReadOrder`, `TestABIR1PanicOrder`, and `TestMethodReceiverOrder` pin Aether's order without gc. |
| V-5 | Memory | The collector is conservative and non-moving: a word that looks like a pointer keeps an object alive, and memory use differs from gc's. A collection starts after the larger of 4 MiB and the live bytes have been allocated, so the heap stays below about twice the live bytes plus 4 MiB, plus fragmentation. Live data over the 64 GiB reservation ends with `fatal error: runtime: out of memory`. The interpreter never frees. | `TestGCMemoryBound`, `TestGCStress`. |
| V-6 | Slice capacity | When `append` grows a slice, the new capacity is the largest of the needed length, twice the old capacity, and 4 (D-036); gc rounds to size classes. The capacity of `[]byte(s)`, `[]rune(s)`, `strings.Builder`, and `bytes.Buffer` can also differ. | None: test programs never print a capacity after growth or depend on sharing after a growing `append`. |
| V-7 | Method expressions | *Resolved.* `(*T).M` of a value method called with a nil `*T` panics with gc's `value method main.T.M called using nil *T pointer`. | `TestNilMethodExpression`; `s5_i07`. |
| V-8 | Map order | A range over a map visits entries in insertion order, the same every run; gc's order is random. `sync.Map.Range` follows the same order. | None: test programs print only order-independent results. `TestMapRangeOrder` pins Aether's order. |
| V-9 | Panic values | A panic value of a non-basic type without `Error` or `String` prints as `(T) ` and its data word in hex, an Aether address (only nil, `0x0`, matches). If such a method panics while the panics are printed, gc ends with `panic while printing panic value`; Aether prints that value as empty. | None: test programs panic with such values only when nil. |
| V-10 | Scheduling | One thread; switches only at the points listed in §Concurrency, in gc's `GOMAXPROCS=1` order. `select` chooses among ready cases with a generator of fixed seed. If the preemption timer cannot be set up (for example under `RLIMIT_SIGPENDING` 0), a program with goroutines exits with `fatal error: runtime: cannot start preemption: ...` before running any code, where gc runs. At most 131,072 goroutines can be live; one more is `fatal error: runtime: cannot allocate goroutine stack`. | Test programs print nothing that depends on the schedule. Fatal errors are compared by the panic rule. `TestScheduleOrder` and `TestSelectChoice` pin Aether's order. |

**Panic comparison rule** (V-3). For a program that panics or ends with a
fatal error, let Q be the exact bytes of the gc-built binary's stderr up to
and including the first newline after the first occurrence of `panic: ` (or
`fatal error: `), found anywhere, not only at a line start, because a program
that last used `print` leaves no newline before it. Q also takes in each
following line that begins with a tab: later panics, and the lines of a value
with newlines. The stderr of the Aether-built executable and of the
interpreter must each be exactly Q. All three must write nothing to stdout and
exit with status 2. gc's traceback after Q is not compared.

**Overflow comparison rule** (V-2). It applies to programs whose recursion
never ends and that print nothing during it. Let D be the text
`runtime: goroutine stack exceeds`, and P the exact bytes of gc's stderr before
the first D. gc's stderr from D on must begin with D, a space, digits,
`-byte limit`, and a newline, and the first later line beginning with
`fatal error: ` must be exactly `fatal error: stack overflow`. The rest of
gc's stderr is ignored. The Aether executable's and the interpreter's stderr
must each be exactly P followed by `fatal error: stack overflow` and a
newline. All three must write nothing to stdout and exit 2. A program that
overflows in Aether but not under gc is not compared this way.

**Stack limits** (D-009). Running out of memory while stack pages are first
touched can kill the program with no message (the runtime installs no handler
for that). A small `ulimit -v` makes every program fail at startup with V-1.

---

## Subset S1

S1 was the first milestone's subset (Phase 3), accepted by D-012. It is still
the core of the gate, and its definition and test cases are kept because
tests refer to them. Every later section extends it; where a later section
allows something S1 forbids, the later section wins.

S1 is a single file of `package main` with no imports and only `func main()`;
local `var`, `:=` (including redeclaration, which is an assignment to the
existing variable), and `const` of type `int`; assignment, tuple assignment,
`+= -= *=`, `++`, `--`; integer literals; binary `+ - *`, unary `+ -`, and
parentheses, wrapping in 64-bit two's complement; nested blocks with
shadowing; and `println` of `int` values. A constant expression may use only
what S1 allows, so `var x int = 1.0` is rejected although `go/types` records
it as the `int` 1.

**Verified cases.** Built with gc go1.26.1 and run; the tests rederive each
result from gc and use these values only as a cross-check. `/` separates
output lines and `;` separates statements written on separate lines.

| ID | Exercises | Body of `func main() { … }` | gc stderr (exit 0, empty stdout) |
|---|---|---|---|
| S1-01 | empty `main` | *(empty)* | *(nothing)* |
| S1-02 | `println()` | `println()` | one newline |
| S1-03 | arithmetic, shadowing, `++` wrap | the Milestone 1 program (`ROADMAP.md`) | `-6 42` / `6 -9223372036854775808` |
| S1-04 | `+ - *` and unary wraparound | `hi := 9223372036854775807; lo := -hi - 1; println(hi+1, lo-1, -lo, +lo); println(hi*2, lo*-1, hi*hi, lo*lo); x := 3037000500; println(x * x)` | `-9223372036854775808 9223372036854775807 -9223372036854775808 -9223372036854775808` / `-2 -9223372036854775808 1 0` / `-9223372036709301616` |
| S1-05 | exact constants with oversized intermediates | `const big = 9223372036854775807 * 4 - 3*9223372036854775807; const neg = -9223372036854775807 - 1; x := big; y := neg; println(x, y)` | `9223372036854775807 -9223372036854775808` |
| S1-06 | tuple assignment | `a, b := 1, 2; a, b = b, a; println(a, b); a, b = a+b, a*b; println(a, b)` | `2 1` / `3 2` |
| S1-07 | zero value, compound assignment, `var` forms | `var x int; x += 5; x -= 7; x *= -3; x++; x--; x--; println(x); var p, q int = 10, -10; var r = p * q; println(p, q, r)` | `5` / `10 -10 -100` |
| S1-08 | nested shadowing, empty statement | `x := 1; { x := x + 10; { x := x * 2; println(x) }; x++; println(x) }; println(x); ;` | `22` / `12` / `1` |
| S1-09 | integer formatting | `m := -9223372036854775807 - 1; println(m, 0, -0, -1, 1, 10, -10, 100, 999999999999)` | `-9223372036854775808 0 0 -1 1 10 -10 100 999999999999` |
| S1-10 | short variable redeclaration | `a, b := 1, 2; a, c := 3, 4; println(a, b, c)` | `3 2 4` |

**Invalid cases** (exit 1; `go build` also fails):

| ID | Body | gc diagnostic (abridged) |
|---|---|---|
| S1-N01 | `x := 9223372036854775807 + 1; println(x)` | untyped int constant 9223372036854775808 … (overflows) |
| S1-N02 | `const c int = 9223372036854775807; x := c + 1; println(x)` | c + 1 (constant 9223372036854775808 of type int) overflows int |
| S1-N03 | `x := 1` | declared and not used: x |
| S1-N04 | `const c = -9223372036854775807 - 2; x := c; println(x)` | untyped int constant -9223372036854775809 … (overflows) |
| S1-N05 | the whole file is `package main` | function main is undeclared in the main package (gc reports it at link time; `go/types` does not, so Aether checks it) |

**Feature names.** Unsupported diagnostics end with a feature name in
brackets. The names are a stable contract (D-018), used by tests and by the
`// aether:expect unsupported <feature>` header (`TESTING.md`):

| Area | Feature names |
|---|---|
| Files and packages | `multiple-files` (files in more than one directory), `package-name`, `import`, `stdlib-package`, `cgo`, `directive`, `empty-result-list` |
| Top-level declarations | `package-level-declaration`, `function-declaration`, `function-without-body` |
| Generics (D-045) | `generic-instance`, `generic-uninstantiated` |
| Statements | `for-range`, `go`, `defer`, `statement` |
| Declarations and assignment | `local-type-declaration`, `blank-identifier`, `assignment-target`, `multi-value-assignment` |
| Types | `non-int-type`, `type-expression`, `frame-size` |
| Literals and identifiers | `predeclared-identifier` |
| Operators | `operator-receive`, `operator-other`, `complex-arithmetic` |
| Calls | `call`, `conversion`, `builtin`, `println-argument-type`, `variadic-call` |
| Other expressions | `composite-literal`, `selector`, `index-expression`, `slice-expression`, `expression` |

`statement` and `expression` are catch-alls: a construct with no specific rule
is still rejected. The gate keeps these names in one registry
(`gate.Features()`). `TestFeatureTableMatchesGate` fails if this table and the
registry differ, and a rejection with an unregistered name is an `internal`
error, so update both together.

**Classification precedence** (D-003):
1. the gate's file-level pre-check (files in several directories, a
   non-`main` package, cgo, directives, an empty result list on `main` or
   `init`);
2. `invalid`;
3. the other `unsupported` checks.

## Subset S2

S2 is what the gate enforces today: S1 extended by every section from here to
the support matrix. The name comes from Phase 4; the later phases extended it
without renaming it. The text of `unsupported` diagnostics still says
"subset S1"; read it as "the supported subset".

## Files and packages

- **Files.** The command line names the `.go` files of `package main`, all in
  one directory (`multiple-files` otherwise; a file of another package is
  `package-name`). Their `//go:build` lines are ignored, as `go build file.go`
  ignores them.
- **Module packages.** Imports of packages of the main module, the nearest
  `go.mod` at or above the files (read for its `module` line only). Files are
  selected as the go command selects them for linux/amd64: no `_test.go` files
  or names starting with `_` or `.`; `_GOOS`/`_GOARCH` suffixes and
  `//go:build` lines evaluated with the tags `linux`, `unix`, `amd64`,
  `purego`, and `go1.1` to `go1.26` (`gc`, `gccgo`, and `cgo` are not set).
- **Standard library.** Compiled from `$GOROOT/src` (`$GOROOT`, or the GOROOT
  of the toolchain that built Aether), whose `VERSION` must be go1.26;
  otherwise a program that imports the standard library is a usage error
  (exit 2). Some packages are Aether's own or patched (§The standard library).
  A standard-library import of `golang.org/x/...` uses GOROOT's vendored copy.
  Diagnostics name files as `$GOROOT/src/...` and `$AETHER/...`.
- **Reachability.** In packages other than `main`, the gate and lowering see
  only what `main` can reach, so an unsupported construct elsewhere in a
  library is not reported.
- **Initialization.** Packages in the spec's order; in each, its variables,
  then its `init` functions in source order; `main` last.
- **Directives.** `//go:build` and `// +build` before the package clause;
  `//go:noinline`, `//go:norace`, `//go:nocheckptr`, and
  `//go:registerparams` on their own line before a function with a body
  (ignored). Every other directive, and these anywhere else, is `directive`.
- `unsupported`: packages outside the main module and GOROOT, a package named
  `main` as an import, cgo, a body-less function outside the overlays'
  intrinsics (`function-without-body`), and a standard-library package that
  does not type-check as Aether selects its files, or that names something
  Aether's replacement packages lack (`stdlib-package`). `invalid`: import
  cycles, missing packages, directories with no file for linux/amd64 or with
  two package names, type errors in module packages, and imports of
  `internal` packages from outside the standard library.

## Functions

- Top-level functions with parameters and results of any supported type,
  named, blank, or unnamed; any number of results; `return` anywhere;
  recursion (V-2); direct calls, also of `main`.
- A call of a multi-result function may supply all the values of a `return`,
  an assignment, a `var` declaration, a call's arguments, or `println`.
- **Variadic** functions, methods, func types, func values, and function
  literals, called with arguments, with `s...`, or with a call's results.
- **Named results** (D-044), `_` included: local variables, zero at entry, which
  the body may assign, take the address of, and capture. A bare `return`
  returns their values. In a function with `defer`, `return e1, …` assigns the
  results before the deferred calls run, so those calls can read and change
  them.
- **`init` functions**, any number, run after the package's variables are
  initialized, in source order.
- A function named `_` is `blank-identifier`.

## Control flow and bool

- `bool`, `true`, `false`; comparisons; `!`; `&&` and `||`, which evaluate their
  right operand only when needed.
- `if` with an optional init statement, `else`, and `else if`.
- The three `for` forms. Each iteration of a three-clause loop has its own
  copy of the loop variables (Go 1.22): a captured or address-taken variable is
  copied to a new heap object before the post statement.
- **`for range`** over integers, arrays, pointers to arrays, slices, strings
  (byte offsets and runes, U+FFFD for each invalid byte), maps (§Maps),
  channels, and functions (Go 1.23 iterators). The range expression is
  evaluated once; an array is ranged over as a copy; variables declared with
  `:=` are new in each iteration.
- **Range over functions** (D-055) supports `break`, `continue`, `return`,
  labeled branches, and `goto` out of the body, with gc's run-time errors for
  an iterator that continues after the loop ended. Aether's are `panic`
  strings with gc's text, not `runtime.Error` values. A `defer` in such a body
  is `for-range`.
- **`switch`** with an optional init and tag, several values per case,
  `default` anywhere, and `fallthrough`. The tag is evaluated once; case values
  are evaluated and compared in order until one matches. Tags may be of any
  comparable type, including arrays, structs, and interfaces; a case value of
  interface type converts the tag to it. Type switches are in §Interfaces.
- Labels, labeled `break` and `continue` (of `for`, `switch`, type switch,
  and `select`), and `goto`, forward and backward.

## Integer types

- `int8` to `int64`, `uint8` to `uint64`, `int`, `uint`, `uintptr`, `byte`,
  and `rune`, wrapping at their width; conversions between them;
  `& | ^ &^`, unary `^`, `/ % << >>` and their compound assignments. A shift
  count may be of any integer type, or an untyped constant (lowered as
  `uint`).
- Division and shift panics: `integer divide by zero`, `negative shift amount`
  (V-3).
- `iota`, constants without a value in a `const` group, and `min` and `max` of
  any number of operands of an ordered type (floats as gc on amd64, bit for
  bit, including `-0` and NaN; strings as `<` compares them).

## Floating point

- `float32` and `float64` everywhere the integer types are allowed, float
  literals, and untyped float constants (also of integer type, as
  `var i int = 1.0`).
- Arithmetic follows IEEE 754: each operation rounds to nearest even at its
  type's precision, with no fused operations (gc's reference binaries are built
  with `GOAMD64=v1`). Division by zero gives an infinity or NaN. Unary `-` flips
  the sign.
- Comparisons are IEEE 754's: NaN is unordered, and `-0 == +0`.
- Conversions round to nearest even once. Float to integer truncates toward
  zero; out-of-range values convert as gc does on amd64 (D-032).
- **Complex numbers** are values without arithmetic: `complex64` and
  `complex128`, constants, imaginary literals, `complex`, `real`, `imag`,
  conversions, `==`, `!=`, and every place a value goes. `+ - * /` and negation
  of non-constant operands are `complex-arithmetic`.

## String constants

- `string` everywhere the other types are allowed; interpreted and raw
  literals; string constants.
- `len(s)` is the number of bytes. `s[i]` is a `byte`; an index out of range
  panics with gc's `index out of range [i] with length n` (or `[i]` for a
  negative signed index; an unsigned index is printed unsigned).
- Printing writes the exact bytes, NUL and invalid UTF-8 included.

## Strings at run time

Strings are a pointer and a length; their bytes are a constant's or a heap
object's and never change (D-033, D-037).
- `+` and `+=` concatenate, left to right, into a new string.
- `s[i:j]`, either bound optional, shares the bytes; bounds are checked with
  gc's messages.
- `string(b)` of a `[]byte` and `[]byte(s)` copy; `append(b, s...)` and
  `copy(b, s)` take a string's bytes.
- `==` and `!=` compare bytes; `< <= > >=` order bytes as unsigned numbers, a
  proper prefix first. Both operands are evaluated before comparing.
- Rune literals are untyped rune constants. `string(x)` of an integer is its
  UTF-8 encoding, or `"�"` for a value that is not a code point.
  `[]rune(s)` decodes as `utf8.DecodeRune` does; `string(rs)` encodes each rune.

## Defined types, aliases, and the blank identifier

- Type declarations, at package level or local, of any supported underlying
  type, with methods. Conversions, constants, operators, comparisons, map keys,
  interfaces, and printing follow the underlying type. A panic with a value of
  a defined basic type writes gc's `main.T(v)` (a string as `main.T("s")`).
- Non-generic type aliases, at package level and local. Generic aliases are
  `package-level-declaration`.
- The blank identifier in `var` and `const` declarations, as a target of
  `:=`, `=`, a `select` receive, and a `range` clause.
- A method expression of a type that is neither defined nor an interface, as
  `struct{ T }.m`, is `selector`.

## Arrays and structs

- Array and struct types of supported element and field types, nested to any
  depth, up to 1 GiB, laid out as `types.SizesFor("gc", "amd64")` gives
  (D-034). Assignment, passing, and returning copy the whole value.
- Composite literals, positional or keyed, `[...]T`, elided inner types;
  omitted elements are zero.
- Selectors, also through embedded fields and pointers; indexing with any
  integer type, checked (V-3); `len` and `cap`; fields and elements as
  assignment targets, with `op=`, `++`, and `--`.
- `==` and `!=` compare elements and non-blank fields (floats by IEEE 754,
  strings by bytes).
- Conversions between types of identical underlying type, and slice-to-array
  conversions `[N]T(s)` and `(*[N]T)(s)`, with gc's panic for a short slice.
- **Frame size.** A function or package initialization whose frame could need
  more than 512 MiB, or that would hold an array or struct over 16 MiB in its
  frame, is `frame-size`; gc moves such variables to the heap. Larger values
  work as package variables, behind pointers, and on the heap.

## Pointers

- `*T` of every supported `T`, including recursive types; `&x` of variables,
  fields, elements, and composite literals; `new(T)`; `*p`, `p.f`, `p[i]`, also
  as assignment targets; `==` and `!=`.
- An address-taken variable lives on the heap from its declaration, so each
  execution of the declaration makes a new variable (D-035).
- Every access through a nil pointer panics with gc's `invalid memory address
  or nil pointer dereference` message, after the operands of the expression
  using it are evaluated. `len(p)` of a nil pointer to an array does not
  panic, as with gc.
- `new(expr)`, added in Go 1.26, is `builtin`. Pointers to distinct zero-size
  variables may or may not be equal; no test depends on either.

## Slices

- `[]T` of any supported `T`: a pointer, a length, and a capacity (D-036).
- `make([]T, n[, c])` with gc's `makeslice` panics; literals; `s[i]`; `x[i:j]`
  and `x[i:j:k]` of slices, addressable arrays, and pointers to arrays, with
  gc's bounds messages; `len`; `cap`; `append` (shares the array within the
  capacity, grows by V-6 beyond it); `copy`, overlapping or not; `clear`;
  `== nil`; conversions between identical underlying types.
- Slicing an array variable makes it address-taken, so it is on the heap.

## Methods

- Methods on any defined type of the program, with value or pointer receivers
  (D-038). A method is an ordinary function `T.M` whose first parameter is the
  receiver.
- Calls `x.M(args)` with methods promoted through embedded fields, embedded
  pointers, and embedded interfaces at any depth; the implicit `&x` (which puts
  `x` on the heap) and `*p`.
- The receiver is evaluated first, then the arguments (D-024). A value
  receiver is copied, and a nil pointer to it detected, before a call among the
  arguments runs; gc does both after (V-4).
- A pointer receiver may be nil. A value receiver reached through a nil
  pointer, or a promotion through a nil embedded pointer, panics before the
  method runs.

## Func values

- Func types of supported types, as variables, fields, elements, parameters,
  and results; `nil` and comparison with `nil` only (D-039).
- Functions as values; method values `x.M`, which bind the receiver at once;
  method expressions `T.M` and `(*T).M`.
- A call evaluates the func value, then the arguments, then panics if the
  value is nil, as gc does.

## Closures

Function literals capture the variables around them by reference, at any
depth of nesting (D-040). Each captured variable lives on the heap, and a
closure that captures variables allocates. A literal called at once is a call
of a func value. Loop variables of three-clause `for` statements are captured
per iteration (§Control flow and bool).

## Interfaces

- Interface types, declared or literal, embedded, `any`, and `error`;
  implicit and explicit conversions; interfaces embedded in structs (D-041,
  D-055).
- `i.M(args)` evaluates the interface, then the arguments, then panics on a nil
  interface. A nil pointer in an interface is not a nil interface.
- `==` and `!=`: equal when both are nil or the dynamic types are identical
  and the values equal; an uncomparable dynamic type panics with gc's
  `comparing uncomparable type T`.
- Type assertions, single and comma-ok, with gc's messages, including
  `(types from different packages)` and `(types from different scopes)`.
- Type switches with several types per case, `nil`, and `default`; expression
  switches on interface values.
- An interface that can only be a constraint is accepted and left out of the
  program.

## Maps

- `map[K]V` with comparable keys, anywhere a type may appear; `make` with an
  optional size hint (evaluated, otherwise ignored, never panicking); literals;
  `m[k]`; comma-ok reads; `m[k]` as a target of `=`, `op=`, `++`, `--`;
  `delete`; `len`; `clear`; `== nil` (D-042).
- A nil map reads as empty. Assigning to an entry of one panics with
  `assignment to entry in nil map`, after the right side is evaluated.
- Keys compare as `==` does: `+0` and `-0` are one key and the newest stored
  key wins; a NaN key is never found. An unhashable dynamic key type panics
  with gc's two messages (`runtime error: hash of unhashable type T`, or
  `hash of unhashable type: T` for a read or delete on an empty map).
- `for range` in every form. The map is evaluated once; entries are visited in
  insertion order (V-8), each at most once, with its current element; one
  deleted before it is reached is skipped, and one added during the range may
  or may not be visited.
- `m[k] /= y` and `%=` insert the element only after the operation, as gc does,
  so a division by zero does not insert it.

## Defer, panic, and recover

- `defer` of calls of functions, methods, func values, literals, interface
  methods, and of `print`, `println`, `close`, and `delete` (D-043). The
  function value and arguments are evaluated at the statement; the calls run
  last in, first out, when the function returns or a panic passes through it.
  Deferring any other builtin is unsupported (`defer`).
- `panic(v)` of any supported type, and every run-time error, run the deferred
  calls of each frame. The panics are then written oldest first, as gc writes
  them: `Error` or `String` results replace values that have them, strings get
  a tab after each newline, defined basic types print as `main.T(v)`, other
  non-basic values as `(T) 0x…` (V-9), and `panic(nil)` panics with
  `panic called with nil argument`. Exit status 2, no traceback (V-3).
- `recover()` stops the newest panic only when called directly by a deferred
  function while a panic runs it, once per panic. The deferring function then
  returns normally with its results (named results' current values). A
  recovered run-time error is an `error` of gc's dynamic type
  (`runtime.boundsError`, `runtime.errorString`, `runtime.plainError`,
  `maps.unhashableTypeError`, `*runtime.TypeAssertionError`, or
  `*runtime.PanicNilError`). Panics still listed at the end are marked
  ` [recovered]`, or ` [recovered, repanicked]`.
- A panic in a goroutine ends the whole program the same way.

## Generics

- Generic functions and types, methods of generic types, constraints with type
  sets, explicit and inferred instantiation, and instantiated functions as
  values (D-045). Each instance is compiled as its own copy and must be in the
  subset; a rejection is reported at the generic source's position.
- Instances of another package's generic code with any package's types as
  type arguments, named as gc names them (`main.Box[sync/atomic.Int32]`)
  (D-052). Types declared in functions may be type arguments
  (`main.Box[main.tc·1]`) unless they involve a type parameter (D-057).
- Under a type parameter, `T(c)` of a constant stays a non-constant in the
  copies. A type test that a type argument makes redundant or impossible is
  accepted, as in gc.
- `generic-uninstantiated`: a generic function or type (other than an
  interface) that is never instantiated. `generic-instance`: a copy that does
  not type-check, a type argument with unexported names of two packages, or
  more than 1000 instances.

## Goroutines and channels

- `go` of the calls `defer` allows; channel types (elements up to 65,535
  bytes); `make`; send; receive, comma-ok, and as a statement; `close`; `len`;
  `cap`; comparison; `for range`; `select` with `default`, nil channels, and
  `select {}` (D-048).
- A `select` evaluates its operands once, in source order, and assigns a
  receive's variables only in the case it runs. Among ready cases it chooses
  uniformly with a fixed-seed generator (V-10). A send on a closed channel is
  ready, and panics.
- Channel panics are gc's (`send on closed channel`, `close of nil channel`,
  `close of closed channel`, `makechan: size out of range`), recovered as
  `runtime.plainError`. Operations on a nil channel block forever.
- When every goroutine is blocked and no timer or descriptor can wake one, the
  program writes `fatal error: all goroutines are asleep - deadlock!` and exits
  2 without running deferred calls. `go f()` of a nil func value with no
  parameters and results is `fatal error: go of nil func value`, as with gc.
- When `main` returns, the program exits, whatever other goroutines are doing.

## Garbage collection

The heap is collected by a conservative, non-moving, stop-the-world
mark-sweep collector (D-046). Memory is reused and empty pages are returned to
the kernel. Nothing a program prints depends on it; its memory use does (V-5).
`AETHER_GCSTRESS=1` makes collections frequent and overwrites freed memory,
for tests.

## unsafe

`Sizeof`, `Alignof`, and `Offsetof` (gc's layout, except for types of the
packages Aether replaces, such as `sync.Mutex`); `unsafe.Pointer` and its
conversions to and from pointers and `uintptr`; `Add`, `String`,
`StringData`, `Slice`, and `SliceData`, with gc's run-time errors. Since the
collector is conservative, an address kept only in a `uintptr` may keep its
object alive; no program can observe that.

## The standard library

Other packages compile from GOROOT unchanged, as long as everything a program
reaches in them is in the subset. The packages below are Aether's own, patched,
or behave differently from gc:

- **`runtime`** (Aether's): `GOOS`, `GOARCH`, `GC` (collects, then yields),
  `Gosched`, `NumGoroutine`, `KeepAlive`, `AddCleanup` (a cleanup runs once,
  on a goroutine of its own, after its object is collected; not detected: a
  cleanup that keeps its object reachable), `GOROOT` (the environment variable,
  or ""), and `Frame`/`Frames`/`Func` declared. `Caller`, `Callers`,
  `CallersFrames`, `Goexit`, and `SetFinalizer` are unsupported.
- **`os`** (Aether's, gc's behavior and errors): `Args`, `Exit`, the standard
  files, files by name, `File` methods, directories (`ReadDir`, `Stat`,
  `Lstat`, `MkdirTemp`, `CreateTemp`, `RemoveAll`, …), the environment,
  `Hostname`, and `io/fs`'s types. A read of a pipe, terminal, or socket lets
  other goroutines run; writes and regular files block every goroutine.
  Differences: descriptors are the kernel's lowest free numbers (gc's poller
  takes some); `Getwd` fails for a path over 4095 bytes where gc searches;
  `NewFile`, `Pipe`, `Symlink`, `Link`, `Chmod`, `Chtimes`, `Getpid`, and
  process functions are not provided; a `FileInfo`'s `Sys` is nil.
- **`sync`** (Aether's): `Mutex`, `RWMutex` (a waiting writer blocks new
  readers), `WaitGroup` (not `Go`), `Once`, `OnceFunc`/`OnceValue`/
  `OnceValues`, `Pool` (keeps every object), `Map`, and `Cond`. Unlocking an
  unlocked mutex is gc's fatal error. `Unlock` hands the mutex to the
  longest waiter.
- **`sync/atomic`** (Aether's): the `Swap`, `CompareAndSwap`, `Add`, `And`,
  `Or`, `Load`, and `Store` functions of the integer types, and the types
  `Int32`, `Int64`, `Uint32`, `Uint64`, `Uintptr`, `Bool`, `Pointer`, and
  `Value`. Plain memory operations are atomic, since goroutines switch only at
  known points.
- **`reflect`** (Aether's, over Aether's type descriptors): what `fmt`,
  `encoding/json`, `xml`, and `gob` use. `Value.Call` and `MakeFunc` are
  unsupported. Misuse panics with `*reflect.ValueError`, with messages that
  may differ. Pointer and slice types made at run time for types the program
  never names implement no interface with methods.
- **`fmt`** is gc's, with Aether's `reflect`; `internal/fmtsort` sorts the
  indices of the pairs instead of the pairs, with the same, stable order.
- **`time`** is gc's, with a runtime part of Aether's: timers run in the
  scheduler at switches, when every goroutine is blocked, and in polling
  `select`s; a goroutine that never reaches one of those points delays them.
  Go 1.23 timer semantics; `GODEBUG=asynctimerchan=1` works.
- **`math`**: `Exp` and `Log` are gc's amd64 assembly translated to Go and
  give gc's results bit for bit, choosing the FMA path as gc does (also under
  `GODEBUG` `cpu.` options); the FMA path uses software `math.FMA` and is
  slower. **`math/rand`**: seeded generators give gc's sequences; the global
  functions draw from Aether's runtime generator (different numbers).
- **`internal/godebug`** (Aether's): reads the first `GODEBUG` of the
  environment once at start; later `os.Setenv` changes and `#pattern`
  suffixes are ignored.
- **`syscall`** is gc's, except the environment (Aether's) and the open-file
  limit, which gc raises at start and Aether does not.
- **`net`** is gc's, over Aether's epoll poller: TCP, UDP, deadlines, closing a
  descriptor another goroutine waits on. The poller runs at switches (every 61
  switches or about 50 µs) and when every goroutine is blocked.
- **`net/http`** is gc's: client, server, `ServeMux` patterns, keep-alive,
  cancellation, timeouts, `Shutdown`, `httptest`, TLS (`crypto/tls`), and
  HTTP/2. A handler's panic is logged without its stack; `httptrace`'s
  composition of two `ClientTrace`s is unsupported.
- **`flag`** and **`log`**: they find no caller positions, so `log`'s file
  prefixes are `???:0` and `flag`'s redefinition message has `?:0`.
- **`runtime/debug`**: `SetMaxStack`, `SetGCPercent`, and `SetMemoryLimit`
  record and return settings without effect (V-2); `FreeOSMemory` collects.
- **`weak`**: pointers are cleared when the object is collected; a stale
  conservative root can keep one set, which gc allows. **`unique`** and the FIPS
  cache hold their values strongly.
- **`errors`** is gc's, `As` and `AsType` included, over Aether's
  `internal/reflectlite`. Whether one interface type implements another is not
  decided at run time; gc's packages never ask.
- **`iter`** (Aether's): `Seq` and `Seq2`. `Pull` and `Pull2` are unsupported.
- **`strings`**, **`bytes`**: gc's, with `internal/bytealg` in portable Go
  (same results). Builder and Buffer capacities may differ (V-6).
- **`hash/crc32`**: gc's table-driven version (same results).

## Support matrix

| Feature | Spec section | State | Tests |
|---|---|---|---|
| Single-file `package main`, no imports, `func main()` | Program execution | Supported (native) | S1-01; IR goldens; Milestone 1 test |
| `var` declarations of `int`, with and without initializers | Variable declarations | Supported (native) | `run_declaration_forms`, S1-07; `TestLowerConstructs` |
| Short variable declarations, including redeclaration | Short variable declarations | Supported (native) | S1-06, S1-10; `TestLowerConstructs` |
| Local `const` declarations (untyped or `int`) | Constant declarations | Supported (native) | S1-05, `run_declaration_forms` |
| Integer literals (decimal, `0x`, `0o`, `0`, `0b`, `_`) | Integer literals | Supported (native) | `run_declaration_forms` |
| Exact constant expressions | Constant expressions | Supported (native) | S1-05; `TestLowerConstructs` |
| Assignment and tuple assignment | Assignment statements | Supported (native) | S1-06; generated programs |
| `+=`, `-=`, `*=`, `++`, `--` | Assignment statements, IncDec statements | Supported (native) | S1-03, S1-07 |
| Binary `+ - *`, unary `+ -`, parentheses, with wraparound | Arithmetic operators, Integer overflow | Supported (native) | S1-03, S1-04; `internal/interp` and `internal/amd64` boundary tests |
| Nested blocks, shadowing, empty statements | Blocks, Declarations and scope | Supported (native) | S1-03, S1-08 |
| `println` with `int` arguments | Bootstrapping | Supported (native) | S1-02, S1-09 |
| Functions with `int` parameters and at most one `int` result, `return`, direct calls | Function declarations, Calls, Return statements | Supported (native) | `s2_f01_functions`; `TestNativeCalls`; gate and lowering tests |
| `bool`, comparisons, `!`, `&&`, `\|\|` with short-circuit evaluation | Boolean types, Comparison operators, Logical operators | Supported (native) | `s2_c02_bool`; `TestNativeControlFlow`; gate and lowering tests |
| `if`/`else`, the three `for` forms, unlabeled `break`/`continue` | If statements, For statements, Break and Continue statements | Supported (native) | `s2_c01_control_flow`, `s2_c03_recursion` |
| Multiple results and multi-value calls | Function types, Return statements, Assignment statements, Calls | Supported (native) | `s2_t01_multiple_results`; `TestNativeTuples`; `TestVerifyTuples`; gate tests |
| Every integer type, conversions, `& \| ^ &^`, unary `^`, `print` | Numeric types, Conversions, Arithmetic operators | Supported (native) | `s2_i01_integer_tables`, `s2_i02_conversions_print`; `TestIntegerTypes`, `TestConversions` |
| `/ % << >>` with the run-time panics (V-3) | Arithmetic operators, Run-time panics | Supported (native), with divergence V-3 | `s2_d01_division_shifts` to `s2_d06_panic_in_loop`; `TestIntegerTypes`, `TestPanics`, `TestPanicPrefix` |
| Package-level `var` and `const`, initialization in `InitOrder` | Variable declarations, Constant declarations, Package initialization | Supported (native), with divergence V-4 | `s2_g01_package_vars` to `s2_g05_init_calls_main`; `TestNativeGlobals`, `TestGlobalsAndInit`, `TestVerifyGlobals`, `TestGlobalReadOrder`; gate tests |
| Expression `switch` on `bool` and integer tags, unlabeled `break` | Switch statements, Break statements | Supported (native) | `s2_s01_switch`, `s2_s02_switch_panic`; gate tests; `TestLowerSwitch` |
| `float64`, `float32`: arithmetic, comparisons, conversions, constants, calls, globals, printing | Floating-point types, Arithmetic operators, Comparison operators, Conversions | Supported (native) | `s3_f01_float_arith` to `s3_f04_float_calls`; generated float programs; `TestNativeFloat`, `TestPrintFloat`, `TestVerifyFloat`; gate tests |
| `string`: constants, variables, calls, globals, `len`, indexing with index panics, printing | String types, String literals, Length and capacity, Index expressions | Supported (native), with divergence V-3 | `s3_s01_string_basics` to `s3_s07_index_empty`; generated string programs; `TestNativeStrings`, `TestPanicIndex`, `TestVerifyStrings`; gate tests |
| Arrays and structs: type declarations, literals, fields, indexing with index panics, copies, parameters, results, globals, `len`, `==`, `!=` | Array types, Struct types, Composite literals, Selectors, Index expressions, Assignment statements, Comparison operators | Supported (native), with divergences V-3 and V-4 | `s3_a01_struct_basics` to `s3_a09_aggregate_swap`; generated array and struct programs; `TestLayoutAgainstGc`; `TestNativeMemory`, `TestFrameMems`, `TestMemoryRoundTrip`, `TestVerifyMem`; gate tests |
| Pointers: `*T`, `&`, `new`, `*p`, auto-dereference, nil checks, address-taken variables on the heap, `==`, `!=` | Pointer types, Address operators, Allocation, Selectors, Index expressions, Run-time panics | Supported (native), with divergences V-3 and V-4 | `s3_p01_pointer_basics` to `s3_p08_nil_address`; generated pointer programs; `TestNativeHeap`, `TestHeap`, `TestHeapErrors`; gate tests |
| Slices: `make`, literals, indexing, two- and three-index slice expressions of slices, arrays, and pointers to arrays, `len`, `cap`, `append`, `copy`, nil comparisons | Slice types, Making slices, Index expressions, Slice expressions, Appending to and copying slices | Supported (native), with divergences V-3, V-5, and V-6 | `s3_l01_slice_basics` to `s3_l08_nil_array_slice`; `TestNativeMove`, `TestNativeBounds`, `TestMove`, `TestBoundsMessage`, `TestVerifySlices`; gate tests |
| Strings at run time: `+`, `+=`, `s[i:j]`, `string(b)`, `[]byte(s)`, `append(b, s...)`, `copy(b, s)`, `==`, `!=`, `switch` on strings, `==` of arrays and structs holding strings, `< <= > >=`, rune literals, `string(x)` of integers, `[]rune(s)`, `string(rs)` | Arithmetic operators, Slice expressions, Conversions, Appending to and copying slices, Comparison operators, Switch statements, Rune literals | Supported (native), with divergences V-3 to V-6 | `s3_c01_concatenation` to `s3_c14_utf8_tables`; generated string operations and rune statements; `TestStringEquality`, `TestStreqFunc`, `TestStringOrder`, `TestRuneConversions`, `TestGeneratedStringFuncs`, `TestMemoryPreconditions`; gate tests |
| Methods: declarations on defined array and struct types, value and pointer receivers, calls with the implicit `&` and `*`, promotion through embedded fields and pointers, pointer receivers on nil | Method declarations, Method sets, Selectors, Calls | Supported (native), with divergences V-3, V-4, and V-5 | `s5_m01_method_basics` to `s5_m05_type_aether`; generated method programs; `TestMethodPrograms`, `TestMethodReceiverOrder`; gate tests |
| Func values: func types, functions as values, calls of func values, `nil` and comparison with it, method values, method expressions | Function types, Method values, Method expressions, Calls, Comparison operators | Supported (native), with divergences V-3 to V-5 (V-7 resolved in Phase 11) | `s5_f01_func_values` to `s5_f04_nil_method_value`; generated func value programs; `TestFuncValuePrograms`, `TestNilMethodExpression`, `TestIndirectCalls`, `TestVerifyIndirect`; gate tests |
| Closures: function literals capturing the variables around them by reference, nested, returned, stored, and called at once | Function literals | Supported (native), with divergences V-3 to V-5 | `s5_c01_closures`, `s5_c02_closure_panic`; generated closure programs; `TestClosurePrograms`; gate tests |
| Interfaces: types, conversions, method calls, method values and expressions, comparisons, type assertions, type switches | Interface types, Conversions, Type assertions, Type switches, Comparison operators | Supported (native), with divergences V-3 to V-5 | `s5_i01_interfaces` to `s5_i06_nil_interface_call`; generated interface programs; `TestInterfacePrograms`, `TestGcName`, `TestPanicMsg`, `TestPanicPrefix`; gate tests |
| Maps: types, `make`, literals, `m[k]`, comma-ok reads, assignments with `op=`, `++`, `--`, `delete`, `len`, `clear`, nil comparisons, interface keys, `for range` | Map types, Making slices, maps and channels, Composite literals, Index expressions, Deletion of map elements, Clear, Length and capacity, For statements with range clause | Supported (native), with divergences V-3 to V-5 and V-8 | `s5_k01_map_basics` to `s5_k09_map_range`; generated map programs; `TestMapPrograms`, `TestMapRangeOrder`, `TestPanicPrefix`; gate tests |
| Defer, panic, and recover: `defer` of calls of functions, variadic ones included, methods, func values, literals, interface methods, `print`, `println`, `close`, and `delete`; `panic(v)`; unwinding through deferred calls, run-time errors included; `recover`, with run-time errors as gc's `error` values | Defer statements, Handling panics, Run-time panics | Supported (native), with divergences V-3 to V-5 and V-9 | `s5_d01_defer_basics` to `s5_d11_repanic`, `s5_d14_defer_builtins_variadic`; `TestDeferPrograms`, `TestPanicMsg`, `TestPanicPrefix`; gate tests |
| Named results: variables zero at entry, bare `return`, set by deferred calls and by recovering functions | Function declarations, Return statements, Defer statements | Supported (native), with divergences V-3 to V-5 | `s5_n01_named_results`, `s5_d12_named_defer`, `s5_d13_named_recover`; generated named-result programs; `TestNamedResultPrograms`, `TestDeferPrograms`; gate tests |
| Generics: generic functions and types, methods of generic types, explicit and inferred instantiation, constraints with type sets, instantiated functions as values, instance types embedded in structs, type tests a type argument makes redundant or impossible | Type parameter declarations, Instantiations, Type inference | Supported (native), with divergences V-3 to V-5 | `s5_g01_generic_funcs` to `s5_g06_generic_instance_tests`; generated generic programs; `TestGenericPrograms`, `TestInstantiate`; gate tests |
| Goroutines and channels: `go`, channel types, `make`, send, receive, comma-ok, `close`, `len`, `cap`, comparison, `for range`, nil channels, deadlock detection, `select` | Go statements, Channel types, Send statements, Receive operator, Close, For statements with range clause, Select statements | Supported (native), with divergences V-2, V-3, V-5, and V-10 | `s6_g01_channels` to `s6_g09_select_deadlock`; generated goroutine and channel programs; `TestChanPrograms`, `TestScheduleOrder`, `TestSelectChoice`, `TestGoNilFuncArgs`, `TestGCMemoryBound`, `TestPanicPrefix`, `TestGoroutineGC`, `TestGCStress`; gate tests |
| Garbage collection of the heap: unreachable objects freed and their memory reused, with a bound on memory use | Memory model (allocation), Run-time panics | Supported (native), with divergence V-5 | `TestGCStress` (every corpus program, generated allocation programs, and every generator, under stress), `TestGCMemoryBound` |
| Unbounded recursion: stack overflow (V-2) | — | Supported (native), with divergence V-2 | `TestStackOverflowAgainstGc`, `TestStackOverflow`, `TestNativeStackOverflow`, `TestStackBoundary` |
| Directives: `//go:build` and `// +build` before the package clause (ignored for files named on the command line, as by `go build file.go`); `//go:noinline`, `//go:norace`, `//go:nocheckptr`, `//go:registerparams` on their own line before a function with a body (ignored) | Program execution; gc's directives | Supported (native) | `s7_r02_directives`; `TestRejectedFileLevel`; `TestGorootRun` |
| Defined types of every supported underlying type, with methods, conversions, and interfaces | Type definitions, Method declarations, Conversions | Supported (native) | `s7_t01_defined_types`, `s7_t02_local_types`; gate tests; `TestGorootRun` |
| The blank identifier in declarations and assignments | Blank identifier, Assignment statements | Supported (native) | `s7_b01_blank` to `s7_b03_blank_declarations`; gate tests; `TestGorootRun` |
| `for range` over integers, arrays, pointers to arrays, slices, and strings; labels, labeled `break` and `continue`, `goto`; `init` functions | For statements with range clause, Labeled statements, Goto statements, Package initialization | Supported (native) | `s7_g01_range` to `s7_g04_generic_range`; gate tests; `TestGorootRun` |
| Several files of `package main`; packages of the main module, imported, with build constraints and the specification's initialization order | Source file organization, Import declarations, Package initialization, Build constraints (go command) | Supported (native) | `TestPackagePrograms` (`testdata/packages`, against gc); `TestPackageRejects`; loader tests |
| `time` (gc's), its clocks, `Sleep` and timers in the scheduler, zones, `syscall` (Aether's), `runtime.GOROOT` | The packages' documentation | Supported (native) | `TestStdPrograms` (`timefmt`, `timers`, `mapedge`, against gc, natively and in the interpreter); `TestTimeZoneEnv`; `TestOSPrograms`; `$GOROOT/test` (`maplinear`, `chanlinear`, `sigchld`, ...) |
| `math.Exp` and `math.Log` (gc's amd64 results, both FMA paths), what is built on them, `math/rand`, and `GODEBUG` settings | The packages' documentation | Supported (native) | `TestMathExpLog` (`testdata/mathprog/explog.go`, millions of inputs, against gc, with and without FMA, natively and in the interpreter); `TestMathRandGodebug`; `TestStdPrograms` (`mathrand`); `TestSysOps` |
| `unicode/utf8`, `unicode`, `math/bits`, `math`, `strconv`, `errors.New`, compiled from GOROOT | Import declarations; the packages' documentation | Supported (native) | `TestStdPrograms` (`testdata/std`, against gc); `TestStdRejects`; `TestGOROOTVersion` |
| `iota`, constants without a value, `min` and `max` of integers, `fallthrough`, variadic functions, methods, and func values, switches on interface values | Iota, Constant declarations, Min and max, Fallthrough statements, Passing arguments to ... parameters, Expression switches | Supported (native) | `s7_l01_constants_minmax_fallthrough`, `s7_l02_variadic_switch`, `s7_l03_variadic_values`, `s7_w01_switch_compare`; gate tests |
| `runtime` (`GOOS`, `GOARCH`, `GC`, `Gosched`, `NumGoroutine`), `os` (`Args`, `Exit`, `Stdin`, `Stdout`, `Stderr`), `sync` (`Mutex`, `RWMutex`, `WaitGroup`, `Once`), `sync/atomic`, as Aether's own packages | Import declarations; the packages' documentation | Supported (native) | `TestStdPrograms` (`testdata/std`, against gc, natively and in the interpreter); `TestStdRejects`; `TestSys`, `TestSysNative`, `TestSysRead`, `TestSysReadNative`, `TestSysOps` |
| Instances of another package's generic code; `clear` of a slice; `cmp`, `slices`, `sort`, `maps`, `errors` (not `As`), `iter` | Instantiations, Clear; the packages' documentation | Supported (native), except as above | `TestPackagePrograms` (`cmd/generic`); `TestPackageRejects`; `TestStdPrograms` (`generics`, `errors`); `TestStdRejects`; gate tests |
| `unsafe` (`Sizeof`, `Alignof`, `Offsetof`, `Pointer`, `Add`, `String`, `StringData`, `Slice`, `SliceData`); `strings`, `bytes`, `sync.Pool` | Package unsafe; the packages' documentation | Supported (native) | `TestStdPrograms` (`strings`, `unsafe`, `unsafepanic`); `TestStdRejects` |
| Complex numbers as values (no arithmetic); `reflect` in part | Numeric types, Manipulating complex numbers, Package reflect | Supported (native) | `s7_c01_complex`, `unsupported_complex_arithmetic`; `TestStdPrograms` (`reflect`); gate tests |
| `fmt`, with `internal/fmtsort` | Package fmt | Supported (native) | `TestStdPrograms` (`fmt`, against gc, natively and in the interpreter); `TestStdin` |
| `min` and `max` of floats and strings; `sync/atomic` `Pointer` and `Value`; `sync` `Map`, `OnceFunc`, `OnceValue`, `OnceValues`; `runtime` `Frame` and `Frames`; `reflect` `Indirect` and `CanSet`; `hash/crc32`; `encoding/binary`; `errors.As` with `internal/reflectlite` | Min and max; the packages' documentation | Supported (native) | `s7_l04_minmax_ordered`; `TestStdPrograms` (`minmax`, `atomicvalue`, `syncmap`, `syncmappanic`, `oncepanic`, `frames`, `crc32`, `binary`, `errorsas`, `errorsaspanic`); `TestStdRejects`; gate tests |
| Range over functions; per-iteration `for` variables; interfaces embedded in structs; slice-to-array conversions; non-generic type aliases; `flag`, `log`, `context`, `runtime/debug`, `unique`, `math/big`, `net/url`, hashing `crypto`; `os` files and directories over `io/fs`; `reflect` for `encoding/json`, `xml`, `gob` | For statements with range clause, Struct types, Conversions, Alias declarations; the packages' documentation | Supported (native) | `TestStdPrograms` (`rangefunc`, `rangefunc2`, `loopvar`, `loopvar2`, `embedif`, `embedif2`, `slicetoarray`, `slicetoarraypanic`, `flag`, `log`, `crypto`, `json`, `taggedinstance`, `alias`, `multivalueiface`); corpus `run_embedded_interface`, `run_slice_to_array`, `run_loop_variable_address`, `run_loop_variable_capture`; `eval/practical-v2` |
| Instances of another package's generic code with any package's types, and gc's names of type arguments | Instantiation; the packages' documentation | Supported (native) | `TestPackagePrograms` (`hosted`, against gc); `TestPackageRejects`; `TestStdRejects`; `TestPathPrefix` |
| `os` files by name (`Open`, `Create`, `OpenFile`, `ReadFile`, `WriteFile`, `Mkdir`, `MkdirAll`, `Remove`, `Rename`, `Getwd`, `Chdir`), `File` methods (`Close`, `ReadAt`, `WriteAt`, `Seek`, `Sync`, `Truncate`, `Fd`), the environment, and `os`'s errors | The package's documentation | Supported (native) | `TestOSPrograms` (`testdata/osprog`, against gc, natively and in the interpreter, comparing the directory left); `TestStdRejects`; `TestSysOps` |
| `net` over the network poller (TCP, UDP, deadlines), `syscall` (gc's) | The packages' documentation | Supported (native) | `TestNativePrograms` (`testdata/net`, against gc, natively, with and without `-O0` and collector stress); `TestStdPrograms` |
| `net/http` (client, server, TLS, HTTP/2, `httptest`), `crypto/tls`, `crypto/rand`, `weak`, `runtime.AddCleanup`, `sync.Cond`; arrays and structs up to 1 GiB outside frames; local types as type arguments | The packages' documentation; Instantiations | Supported (native) | `TestNativePrograms` (`testdata/net/http.go`, `leak.go`, `testdata/native`, against gc, natively, with and without `-O0` and collector stress); `TestStdPrograms` (`synccond`, `largearray`, `localtypes`); `TestStdRejects`; `TestPackagePrograms` (`cmd/curve`); corpus `run_generic_local_type_arg`; `eval/practical-v2` (`10-httpapi`) |
| Scheduler fairness (time slices, the network polled by time), reads of pipes and terminals that let other goroutines run, `Gosched` and `GC` running due timers and cleanups; frames sharing cells (deeper recursion) | Go statements; the packages' documentation | Supported (native), with divergences V-2 and V-10 | `TestNativePrograms` (`testdata/net/fairness.go`, `httplife.go`, `testdata/native/cleanups.go`); `TestStdinWaits`; `TestDeepRecursion`; `TestSharedCellsNoLarger`; `TestShareCells`, `TestCheckCellsRejects`, `TestTicks` |
| Preemption at loop back edges and function entries: goroutines spinning in loops or recursion let the others, timers, the poller, and the collector run | Go statements; the packages' documentation | Supported (native), with divergence V-10 | `TestNativePrograms` (`testdata/native/preempt.go`, `preempt_recover.go`); `TestPreemption`; `TestPreemptStart`; `TestPreemptOps`; the S2 corpus `.ir` files |
| Everything else | — | Unsupported | gate tests, corpus |

"Tests" names corpus programs (`cmd/aether/testdata/check`, cases from
§Subset S1) and Go tests. Every corpus program expected to run, and 200
generated programs, are run by `TestDifferentialAgainstGc`, which requires
the stdout, stderr, and exit status of both the interpreter and the
executable built by `aether build` to equal those of the gc-built binary.
`internal/amd64` tests also run every operation at the integer boundaries
natively. These are finite tests, not a proof of correctness.
