package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
	"github.com/stevenstank/aether/internal/opt"
)

// TestNilChecksSuite removes redundant nil checks (opt.NilChecks, D-068)
// in every program of the S2 suite and the comparison workloads at their
// smallest sizes, after inlining and scalarization, as aether build does.
// The result must verify and be deterministic, and the interpreter must
// give the same stdout, stderr, and exit status as without the pass.
func TestNilChecksSuite(t *testing.T) {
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
		if _, err := opt.Inline(prog); err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
		if _, err := scalarize(prog); err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
		return prog
	}
	run := func(prog *ir.Program) (result, error) {
		var stdout, stderr bytes.Buffer
		code, err := interp.RunOptions(prog, &stderr, interp.Options{Stdout: &stdout, Steps: interpSteps})
		return result{stdout.String(), stderr.String(), code}, err
	}
	var before, after, changedProgs int
	var skipped []string
	for _, p := range progs {
		plain := build(p)
		var text [2]string
		var prog *ir.Program
		var n int
		var err error
		for i := range text {
			prog = build(p)
			if n, err = nilChecks(prog); err != nil {
				t.Fatalf("%s: %v", p.name, err)
			}
			text[i] = prog.String()
		}
		if text[0] != text[1] {
			t.Fatalf("%s: nil check removal is not deterministic", p.name)
		}
		if errs := ir.Verify(prog); len(errs) > 0 {
			t.Fatalf("%s: IR does not verify: %v", p.name, errs[0])
		}
		before += nilCompares(plain)
		after += nilCompares(prog)
		if n == 0 {
			continue
		}
		changedProgs++
		want, err := run(plain)
		if errors.Is(err, interp.ErrSteps) {
			skipped = append(skipped, p.name)
			continue
		}
		if err != nil {
			t.Fatalf("%s: interpreter: %v", p.name, err)
		}
		got, err := run(prog)
		if err != nil || got != want {
			t.Fatalf("%s: interpreter results differ: %v\n%s", p.name, err, diffResults(got, want))
		}
	}
	if after >= before {
		t.Fatal("no nil check removed")
	}
	t.Logf("%d programs; %d changed; nil comparisons %d -> %d", len(progs), changedProgs, before, after)
	t.Logf("past the step budget, not run (TestBenchCmpWorkloads runs them natively): %v", skipped)
}

// nilCompares returns the number of comparisons of a Ptr with nil in
// prog: lowering's checks, whether they branch to a nil panic or, where a
// panic can be recovered, to its explicit unwinding (D-043), and the
// program's own.
func nilCompares(prog *ir.Program) int {
	isNil := func(x *ir.Instr) bool { return x.Op == ir.Const && x.Type == ir.Ptr && x.Const == 0 }
	n := 0
	for _, f := range prog.Funcs {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if (in.Op == ir.Eq || in.Op == ir.Ne) && in.Args[0].Type == ir.Ptr && (isNil(in.Args[0]) || isNil(in.Args[1])) {
					n++
				}
			}
		}
	}
	return n
}

// nilCheckPrograms exercise what removing nil checks must preserve (D-068):
// every nil dereference still panics, at the same point and after the same
// output, through a parameter, a call's result, a load, a loop's pointer
// that becomes nil, an alias, a field's address, and a method's receiver;
// recovered panics continue where gc's do; and pointers that are never nil
// (new, &T{}, a slice's element, their fields) still give gc's results.
var nilCheckPrograms = map[string]string{
	"nil_recovered": `package main

type node struct {
	v    int
	next *node
}

type box struct{ a, b int }

func (b *box) sum() int  { return b.a + b.b }
func (b *box) none() int { return 7 }

func get(i int) *box {
	if i%3 == 0 {
		return nil
	}
	return &box{i, i * 2}
}

func try(name string, f func()) {
	defer func() {
		r := recover()
		println(name, "recovered", r != nil)
	}()
	f()
	println(name, "done")
}

var global *box

func main() {
	try("param", func() {
		var p *box
		println("before")
		p.a = 1
		println("after")
	})
	try("call", func() {
		s := 0
		for i := 1; i < 10; i++ {
			s += get(i).sum()
			println(i, s)
		}
	})
	try("list", func() {
		l := &node{1, &node{2, &node{3, nil}}}
		for p := l; ; p = p.next {
			println(p.v)
		}
	})
	try("alias", func() {
		p := get(2)
		q := p
		println(p.a, q.b)
		p = nil
		println(q.a)
		println(p.a)
	})
	try("field addr", func() {
		var p *box
		r := &p.b
		println("unreached", *r)
	})
	try("method", func() {
		var p *box
		println(p.none())
		println(p.sum())
	})
	try("global", func() {
		println(global == nil)
		println(global.a)
	})
	try("checked twice", func() {
		p := get(3)
		if p != nil {
			println(p.a, p.b)
		}
		println(p.a)
	})
	try("fine", func() {
		b := new(box)
		b.a, b.b = 3, 4
		s := make([]box, 4)
		for i := range s {
			e := &s[i]
			e.a = i
			e.b = e.a * b.sum()
		}
		println(b.sum(), s[3].b, global == nil)
	})
}
`,
	"nil_fatal": `package main

type T struct{ x, y int }

func walk(ts []*T) int {
	s := 0
	for _, t := range ts {
		s += t.x
		println("at", s)
		s += t.y
	}
	return s
}

func main() {
	a, b := &T{1, 2}, &T{3, 4}
	println(walk([]*T{a, b, a}))
	println(walk([]*T{b, nil, a}))
	println("unreached")
}
`,
}

// TestNilCheckPrograms checks nilCheckPrograms natively against gc, in the
// interpreter, with and without -O0, and with ABI-R1, and that the pass
// removes checks in each.
func TestNilCheckPrograms(t *testing.T) {
	progs := map[string][]byte{}
	for name, src := range nilCheckPrograms {
		progs[name] = []byte(src)
		prog, ds := compile([]source{{name + ".go", []byte(src)}})
		if len(ds) > 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		if err := optimize(prog, buildPasses...); err != nil {
			t.Fatal(err)
		}
		if _, err := opt.Inline(prog); err != nil {
			t.Fatal(err)
		}
		if _, err := scalarize(prog); err != nil {
			t.Fatal(err)
		}
		before := nilCompares(prog)
		if _, err := nilChecks(prog); err != nil {
			t.Fatal(err)
		}
		if after := nilCompares(prog); after >= before || after == 0 {
			t.Errorf("%s: nil checks %d -> %d", name, before, after)
		}
	}
	checkR1Programs(t, progs)
}
