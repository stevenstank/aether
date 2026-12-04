package main

import (
	"errors"
	"flag"
	"io"
	"os"
	"runtime"
	"testing"

	"github.com/stevenstank/aether/internal/diag"
	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
)

// FuzzCheck checks that no input, valid or not, makes check panic or report
// an internal error (docs/ROADMAP.md, Phase 1). Since Phase 2, check lowers
// and verifies every accepted program, and the IR is also interpreted, which
// must succeed. The corpus files seed it.
func FuzzCheck(f *testing.F) {
	stopMemProfileInFuzzWorker()
	for _, path := range corpus(f) {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		compileAndRun(t, src)
	})
}

// FuzzGenerated runs generated S1 programs through lowering, the verifier,
// and the interpreter. Unlike FuzzCheck, whose inputs are mostly rejected
// before lowering, nearly every input here reaches it. A generated program
// may only be rejected as invalid, for an overflowing constant. Since the
// D-006 experiment, every function of an accepted program is also promoted
// to SSA form, which must give the same interpreter results
// (checkPromotion). Since experiment RA-0 (D-026), the promoted program is
// also emitted with registers, which checks every allocation, and run
// natively when it finishes (checkRegistersGenerated). Since Phase 7
// increment 7.2, each seed's slice program goes through the same checks,
// since Phase 8 increment 8.1 its method program, since 8.2 its func value
// program, since 8.3 its closure program, and since 8.4 its interface
// program.
func FuzzGenerated(f *testing.F) {
	stopMemProfileInFuzzWorker()
	f.Add(uint64(1))
	f.Fuzz(checkGeneratedSeed)
}

// generatedKinds are the programs FuzzGenerated builds from each seed
// besides generate's: the slice program (gen_slice_test.go), which is never
// invalid, since Phase 7 increment 7.2; the method program
// (gen_method_test.go) since Phase 8 increment 8.1; the func value program
// (gen_funcvalue_test.go) since 8.2; the closure program
// (gen_closure_test.go) since 8.3; the interface program (gen_iface_test.go)
// since 8.4; the map program (gen_map_test.go) since 8.5; the named-result
// program (gen_named_test.go) since 8.7; the generic program
// (gen_generic_test.go) since 8.8; and the goroutine and channel program
// (gen_chan_test.go) since Phase 10 increment 10.4.
var generatedKinds = []struct {
	name     string
	generate func(uint64) string
}{
	{"slice", generateSlices},
	{"method", generateMethods},
	{"func value", generateFuncValues},
	{"closure", generateClosures},
	{"interface", generateIfaces},
	{"map", generateMaps},
	{"named-result", generateNamed},
	{"generic", generateGenerics},
	{"channel", generateChans},
}

// checkGeneratedSeed is FuzzGenerated's check of one seed: each program of
// generatedKinds must be accepted, and with generate's program, which may
// only be rejected as invalid, must pass compileAndRun, checkPromotion,
// and checkRegistersGenerated.
func checkGeneratedSeed(t *testing.T, seed uint64) {
	for _, k := range generatedKinds {
		src := []byte(k.generate(seed))
		if ds := compileAndRun(t, src); len(ds) > 0 {
			t.Fatalf("%s program rejected: %s\n%s", k.name, ds[0], src)
		}
		checkRegistersGenerated(t, src, checkPromotion(t, "gen.go", src, 1_000_000, &promoteStats{}))
	}
	src := []byte(generate(seed))
	ds := compileAndRun(t, src)
	if len(ds) > 0 {
		if diag.ExitCode(ds) != diag.ExitInvalid {
			t.Fatalf("generated program rejected: %s\n%s", ds[0], src)
		}
		return
	}
	checkRegistersGenerated(t, src, checkPromotion(t, "gen.go", src, 1_000_000, &promoteStats{}))
}

// stopMemProfileInFuzzWorker turns off the runtime's heap profile sampling
// in a fuzz worker process (fuzz incident FI-3, docs/TESTING.md). Each
// sampled allocation's call stack gets a profile bucket that is never
// freed, and every collection walks all of them. A worker lives for the
// whole run, its inputs keep reaching new call stacks, and FuzzGenerated
// collects about 340 times per input, so each input cost more CPU the
// longer the worker ran, until one took over the 10 s Go's fuzzer allows a
// call and the worker was killed. A worker never writes a heap profile;
// other test processes keep the default, and -memprofile with it.
func stopMemProfileInFuzzWorker() {
	if w := flag.Lookup("test.fuzzworker"); w != nil && w.Value.String() == "true" {
		runtime.MemProfileRate = 0
	}
}

// compileAndRun compiles src, failing on a panic or internal error, then
// interprets the IR if there is any, failing if that does not succeed. A
// valid program may loop forever, so running out of the step budget is not
// a failure.
func compileAndRun(t *testing.T, src []byte) []diag.Diagnostic {
	t.Helper()
	var prog *ir.Program
	ds := guard(func() (ds []diag.Diagnostic) {
		prog, ds = compile([]source{{name: "fuzz.go", data: src}})
		return ds
	})
	for _, d := range ds {
		if d.Class == diag.Internal {
			t.Fatalf("internal error: %s\nsource:\n%s", d, src)
		}
	}
	if prog != nil {
		if _, err := interp.RunSteps(prog, io.Discard, 1_000_000); err != nil && !errors.Is(err, interp.ErrSteps) {
			t.Fatalf("interpreter: %v\nsource:\n%s", err, src)
		}
	}
	return ds
}

// TestStopMemProfileInFuzzWorker checks that heap profile sampling is
// turned off in a fuzz worker process, and only there (FI-3).
func TestStopMemProfileInFuzzWorker(t *testing.T) {
	rate := runtime.MemProfileRate
	t.Cleanup(func() {
		runtime.MemProfileRate = rate
		flag.Set("test.fuzzworker", "false")
	})
	runtime.MemProfileRate = 512 * 1024
	stopMemProfileInFuzzWorker()
	if runtime.MemProfileRate != 512*1024 {
		t.Fatalf("outside a fuzz worker: MemProfileRate %d, want 512 KiB", runtime.MemProfileRate)
	}
	if err := flag.Set("test.fuzzworker", "true"); err != nil {
		t.Fatal(err)
	}
	stopMemProfileInFuzzWorker()
	if runtime.MemProfileRate != 0 {
		t.Fatalf("in a fuzz worker: MemProfileRate %d, want 0", runtime.MemProfileRate)
	}
}
