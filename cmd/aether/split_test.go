package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stevenstank/aether/internal/amd64"
	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
)

// TestSplitSuite splits every function aether build promotes, in the S2
// suite and the comparison workloads at their smallest sizes, as
// EmitOptions.Split does before allocation (D-064). The split program must
// verify, splitting must be deterministic, and the interpreter must give the
// same stdout, stderr, and exit status as without it.
func TestSplitSuite(t *testing.T) {
	progs, _ := s2Suite(t)
	for _, w := range cmpWorkloads(t) {
		progs = append(progs, s2Program{w.name + ".go", w.at(w.sizesOrNone()[0])})
	}
	build := func(p s2Program) *ir.Program {
		prog, ds := compile([]source{{p.name, p.src}})
		if len(ds) > 0 {
			t.Fatalf("%s: %v", p.name, ds)
		}
		if err := optimize(prog, buildPasses...); err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
		return prog
	}
	run := func(prog *ir.Program) (result, error) {
		var stdout, stderr bytes.Buffer
		code, err := interp.RunOptions(prog, &stderr, interp.Options{Stdout: &stdout, Steps: interpSteps})
		return result{stdout.String(), stderr.String(), code}, err
	}
	var funcs, splitFuncs, values, copies int
	var skipped []string
	for _, p := range progs {
		want, err := run(build(p))
		if errors.Is(err, interp.ErrSteps) {
			skipped = append(skipped, p.name)
			continue
		}
		if err != nil {
			t.Fatalf("%s: interpreter: %v", p.name, err)
		}
		var text [2]string
		var split *ir.Program
		for i := range text {
			split = build(p)
			for _, f := range split.Funcs {
				if !f.SSA {
					continue
				}
				if n := amd64.SplitCalls(f); n > 0 && i == 0 {
					splitFuncs++
					values += n
				}
				if i == 0 {
					funcs++
				}
			}
			text[i] = split.String()
		}
		if text[0] != text[1] {
			t.Fatalf("%s: splitting is not deterministic", p.name)
		}
		copies += bytes.Count([]byte(text[0]), []byte(" = copy "))
		if errs := ir.Verify(split); len(errs) > 0 {
			t.Fatalf("%s: split IR does not verify: %v", p.name, errs[0])
		}
		got, err := run(split)
		if err != nil || got != want {
			t.Fatalf("%s: interpreter results differ after splitting: %v\n%s", p.name, err, diffResults(got, want))
		}
	}
	if splitFuncs == 0 {
		t.Fatal("nothing split")
	}
	t.Logf("%d programs run; %d SSA functions, %d split: %d values, %d copies", len(progs)-len(skipped), funcs, splitFuncs, values, copies)
	t.Logf("past the step budget, not run (TestBenchCmpWorkloads runs them natively): %v", skipped)
}
