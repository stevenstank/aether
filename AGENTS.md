# AGENTS.md: Working Rules for Aether

Aether is an independent Go compiler written in Go, targeting Linux x86-64. Read
`docs/ROADMAP.md` §Final state for where it ended, and `docs/DECISIONS.md`
before changing anything architectural.

## Scope

- **The project is closed** (2026-12-04, after Phase 16). There is no current
  phase: no new phases, language or library features, or optimizations. A
  change is limited to fixing a bug in existing scope, keeping the build and
  tests working, or correcting the documentation, and follows every rule
  below.
- The supported Go subset is defined **only** by `docs/SEMANTICS.md`. Never
  describe Aether as a compatible Go compiler. Describe it as a compiler for a
  named subset.
- The official Go toolchain must **never** compile the program under test. It
  may only be used as a test oracle and to build Aether itself.
- The build path may invoke only GNU `as` and `ld` as external tools, and only
  from `internal/toolchain` (D-007, D-008). Aether owns everything up to and
  including the emitted assembly. Do not start work on a custom assembler or
  linker without a new decision.

## Repository layout

- `cmd/aether`: the CLI. `check.go` runs the stages in the D-003 order.
- `internal/diag`: diagnostics, rendering, and exit codes. No `go/*` imports.
- `internal/frontend`: a wrapper around `go/parser` and `go/types`, plus
  program-level checks.
- `internal/gate`: the S2 subset gate (default-deny).
- `internal/mono`: monomorphization: generic code copied per instance and
  type-checked again, before the gate (D-045).
- `internal/rangefunc`: range over functions rewritten as calls of the
  iterator, after the last type check and before the gate (D-055).
- `internal/ir`: the IR, its printer, and its verifier. No `go/*` imports.
- `internal/lower`: typed AST to IR.
- `internal/interp`: the IR interpreter, a test oracle (D-005, D-021).
- `internal/amd64`: the x86-64 backend; its runtime is GNU assembly in
  `internal/amd64/rt/*.s` (no Go files there). No `go/*` imports.
- `internal/toolchain`: finds, identifies, and runs GNU `as` and `ld`; the
  only package that starts processes.
- `cmd/aether/build.go`: `aether build` (D-022).
- `cmd/aether/tui.go` and `internal/tui`: `aether tui` (D-061). The TUI
  imports only `internal/diag` and compiles through the driver's runner,
  which calls the same functions as `check` and `build`.
- `cmd/aether/testdata/check`: the classification corpus. Each `*.go` file has
  an `// aether:expect` header and a reviewed `*.golden` file. Each `run` file
  also has a reviewed `*.ir` file with its lowered IR.

## Validation

```
gofmt -l $(git ls-files -co --exclude-standard '*.go' | grep -v /testdata/)
go vet ./...
go test -timeout 75m ./...
```

- The full suite runs longer than `go test`'s default 10-minute timeout, so
  always pass `-timeout 75m` (`cmd/aether` alone takes 44 to 48 minutes).

- The gofmt command must print nothing. Corpus files under `testdata/` are
  deliberately not gofmt-clean.
- Regenerate goldens only intentionally, with
  `go test ./cmd/aether -run 'TestCheckCorpus|TestLowerCorpus' -update`, and
  review the diff.
- When the gate changes, also fuzz: `tools/fuzz.sh FuzzCheck 60s`. When
  lowering, the IR, or the interpreter changes, also fuzz `FuzzGenerated`,
  long enough to finish baseline coverage and mutate (`tools/fuzz.sh
  FuzzGenerated 50m`; 60 s does not). When the runtime's heap or collector,
  or lowering's choice of noscan allocations, changes, also fuzz `FuzzGC`
  (D-046, D-047).
  - `tools/fuzz.sh` saves the complete output and reports the exit status
    and whether inputs were mutated. Never truncate fuzz output, and never
    run one worker per CPU (`TESTING.md`, fuzz incidents FI-1 and FI-2).
- A new unsupported feature name must be added both to the gate's registry
  (`featureNames` in `internal/gate/gate.go`) and to the `SEMANTICS.md`
  feature table. `TestFeatureTableMatchesGate` enforces this.

## Code quality

- Go 1.26, standard library only (D-013). `gofmt`, `go vet ./...`, and
  `go test -timeout 75m ./...` must pass.
- No placeholder packages, empty files, stub implementations, or speculative
  interfaces. A package or abstraction is created only with real code and tests
  that use it (D-016).
- `internal/ir` and `internal/amd64` must not import `go/*` packages.
  Architecture-specific code lives only under `internal/<arch>`.
- Never import `go/importer` or `go/build`: they can run the `go` command
  (D-002). `os/exec` may enter the dependency graph only through
  `internal/toolchain`.
- Unsupported constructs must be rejected by the subset gate with an
  `unsupported` diagnostic. Later stages report anything unexpected as an
  `internal` error. **Never generate code you are not sure is correct.**
- Optimizations must not assume signed overflow cannot occur and must not
  reorder observable side effects.
- Output must be deterministic: no dependence on map iteration order, time, or
  absolute paths.

## Testing

- Every behavior change includes tests. Every bug fix includes a regression
  test.
- Supported features need differential tests against a gc-built binary
  (`go build`, never `go run`). See `docs/TESTING.md`.
- Do not mark a feature supported in `docs/SEMANTICS.md` without tests that
  prove it.
- Benchmarks follow `docs/BENCHMARKS.md`. Never report numbers that were not
  measured, and always record the environment.

## Dependencies

- No new module dependency without a `docs/DECISIONS.md` entry giving purpose,
  alternatives, and consequences.
- Do not install system packages or change machine or global Git configuration.

## Architecture changes

- Any change to a stage boundary, the IR contract, the runtime interface,
  diagnostic classes, or CLI exit codes needs a `docs/DECISIONS.md` entry, new
  or superseding.
- Proposed decisions must be resolved before code depends on them. Never
  describe a Proposed decision as accepted.

## Documentation

- Keep `README.md`, `docs/ARCHITECTURE.md`, `docs/SEMANTICS.md`,
  `docs/ROADMAP.md`, and `docs/DECISIONS.md` consistent. Update them in the
  same change as the code.
- Record reused components honestly. `go/parser` and `go/types` are not
  Aether's own frontend.

## Git

- **Never** commit, push, create branches, open pull requests, or rewrite
  history unless the owner explicitly asks for that in the current request.
  Commit only locally, as the owner's configured Git identity, with no Claude
  co-author, contributor, or generated-by attribution; verify each commit's
  author, committer, and message afterwards. Push only when asked to push.

## Reporting

- Report only what you actually did and observed. If tests were not run, say
  so. If something failed, show the output.
- Distinguish verified facts from assumptions and open questions.
- Do not claim the compiler supports anything beyond what tests demonstrate.
