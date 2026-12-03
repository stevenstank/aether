package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/stevenstank/aether/internal/amd64"
	"github.com/stevenstank/aether/internal/diag"
	"github.com/stevenstank/aether/internal/ir"
	"github.com/stevenstank/aether/internal/opt"
	"github.com/stevenstank/aether/internal/toolchain"
)

// buildOptions are the command-line options of "aether build".
type buildOptions struct {
	out  string // -o: the output path
	x    bool   // -x: log every command and tool version to stderr
	work bool   // -work: keep the work directory and print its path
	o0   bool   // -O0: no SSA promotion and no registers (D-028)

	// progress, if not nil, is told as each step of the build starts, and
	// as each file is assembled; aether tui shows it (D-061).
	progress func(s step, done, total int)
}

// A step of build, in the order they run.
type step int

const (
	stepCheck    step = iota // compileGOROOT
	stepEmit                 // optimize and emit the assembly
	stepAssemble             // GNU as on each file
	stepLink                 // GNU ld
	stepPublish              // the executable to opt.out
)

func (o buildOptions) report(s step, done, total int) {
	if o.progress != nil {
		o.progress(s, done, total)
	}
}

// errUsage reports a problem with the command line or the files it names;
// its message has already been printed.
var errUsage = errors.New("usage error")

func runBuild(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var opt buildOptions
	fs.StringVar(&opt.out, "o", "", "")
	fs.BoolVar(&opt.x, "x", false, "")
	fs.BoolVar(&opt.work, "work", false, "")
	fs.BoolVar(&opt.o0, "O0", false, "")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "aether build: %v\n", err)
		return diag.ExitUsage
	}
	srcs, err := readSources("build", fs.Args(), stderr)
	if err != nil {
		return diag.ExitUsage
	}
	if err := checkOutput(opt.out, fs.Args()); err != nil {
		fmt.Fprintf(stderr, "aether build: %v\n", err)
		return diag.ExitUsage
	}
	ds, err := build(srcs, opt, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "aether build: %v\n", err)
		return diag.ExitUsage
	}
	return report(stderr, ds)
}

// checkOutput validates the output path before anything is built. The
// output may replace an existing regular file, but never the input, a
// directory, a symbolic link, or any other kind of file.
func checkOutput(out string, inputs []string) error {
	if out == "" {
		return errors.New("no output file: use -o FILE")
	}
	fi, err := os.Lstat(out)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("output %s exists and is not a regular file", out)
	}
	for _, in := range inputs {
		if ii, err := os.Stat(in); err == nil && os.SameFile(fi, ii) {
			return fmt.Errorf("output %s is the input file", out)
		}
	}
	return nil
}

// build compiles srcs into the executable opt.out. Problems with the
// program or the tools are returned as diagnostics; failures of Aether's own
// file operations (the work directory, the output file) as an error. On any
// failure, opt.out is neither created nor modified.
func build(srcs []source, opt buildOptions, stderr io.Writer) ([]diag.Diagnostic, error) {
	var asm []byte
	var gorootErr error
	ds := guard(func() []diag.Diagnostic {
		opt.report(stepCheck, 0, 0)
		prog, ds, err := compileGOROOT(srcs)
		if gorootErr = err; err != nil || len(ds) > 0 {
			return ds
		}
		opt.report(stepEmit, 0, 0)
		if opt.o0 {
			// compile verified prog, and nothing has changed it.
			asm, err = amd64.EmitWith(prog, amd64.EmitOptions{Verified: true})
		} else {
			asm, err = emitProgram(prog)
		}
		if err != nil {
			return []diag.Diagnostic{{Class: diag.Internal, Pos: diag.Pos{File: srcs[0].name}, Message: err.Error()}}
		}
		return nil
	})
	if gorootErr != nil {
		return nil, gorootErr
	}
	if len(ds) > 0 {
		return ds, nil
	}
	return assemble(asm, opt, stderr)
}

// Promotion's tables grow with blocks times slots, and so can the φs it
// places, which a program can make arbitrarily large. A function over these
// limits stays slot-based (D-027), which costs speed and nothing else. They
// are well above every function of the S2 suite and of the workloads, which
// TestBuildBackendLimits checks.
const (
	maxPromoteInstrs     = 10_000
	maxPromoteBlockSlots = 1_000_000
)

// promotable reports whether f is within the limits on promotion.
func promotable(f *ir.Func) bool {
	instrs := 0
	for _, b := range f.Blocks {
		instrs += len(b.Instrs)
	}
	return instrs <= maxPromoteInstrs && len(f.Blocks)*len(f.Slots) <= maxPromoteBlockSlots
}

// emitProgram is the backend of aether build (D-027): it promotes every
// function of prog within the limits to SSA form (ir.Promote, D-006), in
// place, folds its constants (opt.Fold), inlines small calls (opt.Inline, D-066), scalarizes memory objects (D-067), removes redundant nil checks (D-068), and emits it with values in registers (RA-0, D-026), coalesced, and instruction
// selection (D-029), which checks every allocation and selection. Any failure is a bug in Aether, not in the program.
func emitProgram(prog *ir.Program) ([]byte, error) {
	return emitProgramWith(prog, amd64.EmitOptions{Registers: true, Select: true, ABIR1: true, TwoAddress: true, Coalesce: true, Split: true, FloatRegs: true})
}

// emitProgramWith is emitProgram's pipeline with any options. Only tests pass
// any but emitProgram's.
//
// prog must be as compile returns it, verified. optimize changes only the
// functions it promotes, so only those are verified again before emission,
// which then verifies nothing.
func emitProgramWith(prog *ir.Program, opts amd64.EmitOptions) ([]byte, error) {
	if err := optimize(prog, buildPasses...); err != nil {
		return nil, err
	}
	if _, err := opt.Inline(prog); err != nil {
		return nil, err
	}
	if _, err := scalarize(prog); err != nil {
		return nil, err
	}
	if _, err := nilChecks(prog); err != nil {
		return nil, err
	}
	var changed []*ir.Func
	for _, f := range prog.Funcs {
		if f.SSA {
			changed = append(changed, f)
		}
	}
	if errs := ir.VerifyFuncs(prog, changed); len(errs) > 0 {
		return nil, fmt.Errorf("malformed IR after optimization: %v", errs[0])
	}
	opts.Verified = true
	return amd64.EmitWith(prog, opts)
}

// scalarize replaces the memory objects of prog's functions in SSA form
// whose accesses are all fields by SSA values (ir.Scalarize, D-067), after
// inlining, which exposes most of them, and folds constants and removes dead
// code in each function changed. It reports the objects replaced.
func scalarize(prog *ir.Program) (int, error) {
	n := 0
	for _, f := range prog.Funcs {
		if !f.SSA {
			continue
		}
		k, err := ir.Scalarize(f)
		if err != nil {
			return n, err
		}
		if k == 0 {
			continue
		}
		n += k
		for _, p := range buildPasses {
			if _, err := p(f); err != nil {
				return n, err
			}
		}
	}
	return n, nil
}

// nilChecks removes the nil checks of prog's functions in SSA form that
// provenance or a dominating check proves redundant (opt.NilChecks, D-068),
// after inlining and scalarization, which bring checks of one pointer
// together, and folds and removes dead code in each function changed. It
// reports the functions changed.
func nilChecks(prog *ir.Program) (int, error) {
	n := 0
	for _, f := range prog.Funcs {
		if !f.SSA {
			continue
		}
		changed, err := opt.NilChecks(f)
		if err != nil {
			return n, err
		}
		if !changed {
			continue
		}
		n++
		for _, p := range buildPasses {
			if _, err := p(f); err != nil {
				return n, err
			}
		}
	}
	return n, nil
}

// A pass transforms an SSA function in place and reports whether it changed
// it (internal/opt).
type pass func(*ir.Func) (bool, error)

// buildPasses are aether build's passes, in order: constant folding, then
// dead code elimination, which folding cannot use.
var buildPasses = []pass{opt.Fold, opt.DCE}

// optimize promotes every function of prog within the limits to SSA form and
// runs passes on each one promoted. Only tests pass other passes than
// buildPasses, to measure them.
func optimize(prog *ir.Program, passes ...pass) error {
	for _, f := range prog.Funcs {
		if !promotable(f) {
			continue
		}
		if err := ir.Promote(f); err != nil {
			return err
		}
		for _, p := range passes {
			if _, err := p(f); err != nil {
				return err
			}
		}
	}
	return nil
}

// assemble assembles asm, the program's assembly, links it with the
// runtime into the executable opt.out, and reports problems as build does.
func assemble(asm []byte, opt buildOptions, stderr io.Writer) ([]diag.Diagnostic, error) {
	var log io.Writer
	if opt.x {
		log = stderr
	}
	opt.report(stepAssemble, 0, 0)
	var tools [2]toolchain.Tool
	for i, name := range []string{"as", "ld"} {
		t, err := toolchain.Find(name, log)
		if err != nil {
			return toolDiag(err), nil
		}
		tools[i] = t
	}
	as, ld := tools[0], tools[1]

	work, err := os.MkdirTemp("", "aether-build-")
	if err != nil {
		return nil, err
	}
	if opt.work {
		fmt.Fprintf(stderr, "WORK=%s\n", work)
	} else {
		defer os.RemoveAll(work)
	}
	if log != nil {
		fmt.Fprintf(log, "cd %s\n", work)
	}
	// Fixed relative names in a fresh directory: the bytes produced do not
	// depend on where the directory is (D-008).
	files := []amd64.File{{Name: "prog.s", Data: asm}}
	files = append(files, amd64.Runtime()...)
	var objs []string
	for i, f := range files {
		opt.report(stepAssemble, i, len(files))
		if err := os.WriteFile(filepath.Join(work, f.Name), f.Data, 0o644); err != nil {
			return nil, err
		}
		obj := strings.TrimSuffix(f.Name, ".s") + ".o"
		if err := as.Run(work, []string{"--64", "-o", obj, f.Name}, log); err != nil {
			return toolDiag(err), nil
		}
		objs = append(objs, obj)
	}
	opt.report(stepAssemble, len(files), len(files))
	opt.report(stepLink, 0, 0)
	if err := ld.Run(work, append(linkArgs, objs...), log); err != nil {
		return toolDiag(err), nil
	}
	if _, err := os.Stat(filepath.Join(work, linkOutput)); err != nil {
		return toolDiag(&toolchain.Error{Tool: ld.Name, Path: ld.Path, Version: ld.Version,
			Msg: "succeeded without writing " + linkOutput}), nil
	}
	opt.report(stepPublish, 0, 0)
	return nil, publish(filepath.Join(work, linkOutput), opt.out)
}

// linkOutput is the linker's output in the work directory.
const linkOutput = "a.out"

// linkArgs precede the object files on the ld command line: a static
// executable entered at the runtime's _start, with no libraries.
var linkArgs = []string{"-static", "-nostdlib", "-e", "_start", "-o", linkOutput}

func toolDiag(err error) []diag.Diagnostic {
	return []diag.Diagnostic{{Class: diag.Tool, Message: err.Error()}}
}

// publish copies the linked executable to a temporary file next to out and
// renames it over out, so out is replaced only by a complete executable and
// is untouched if anything fails.
func publish(exe, out string) (err error) {
	data, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), ".aether-out-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(0o755); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), out)
}
