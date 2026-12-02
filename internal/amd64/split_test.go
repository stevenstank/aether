package amd64

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
)

// splitOptions are aether build's options, with Split (D-064).
var splitOptions = EmitOptions{Registers: true, Select: true, ABIR1: true, TwoAddress: true, Coalesce: true, Split: true, FloatRegs: true}

// splitHelper adds g(x) = 3x + 1 to p, a function to call.
func splitHelper(p *ir.Program) *ir.Func {
	g := p.NewFunc("g", "p.go", p1)
	g.Params, g.Results, g.SSA = []ir.Type{ir.I64}, []ir.Type{ir.I64}, true
	b := g.Entry()
	x := g.Param(b, 0, p1)
	g.Ret(b, p1, g.Binary(b, ir.Add, g.Binary(b, ir.Mul, x, g.Const(b, 3, p1), p1), g.Const(b, 1, p1), p1))
	return g
}

// splitFuncs build the SSA functions the split tests run, by name, each in a
// program with main (completed by raMain from splitArgs) and the helper g.
var splitFuncs = map[string]func() (*ir.Program, *ir.Func){
	// x := p0*p0; if p0 < 0 { y = g(p0) } else { y = p0 + 1 }; return x + y + p0:
	// the join is reached clobbered on one edge, so it reloads x and p0.
	"branch": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		g := splitHelper(p)
		b0, b1, b2, b3 := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		x0 := f.Param(b0, 0, p1)
		x := f.Binary(b0, ir.Mul, x0, x0, p1)
		f.Branch(b0, f.Compare(b0, ir.Lt, x0, f.Const(b0, 0, p1), p1), b1, b2, p1)
		y1 := f.Call(b1, g, []*ir.Instr{x0}, p1)
		f.Jump(b1, b3, p1)
		y2 := f.Binary(b2, ir.Add, x0, f.Const(b2, 1, p1), p1)
		f.Jump(b2, b3, p1)
		y := f.Phi(b3, ir.I64, p1)
		y.AddIncoming(ir.Edge{From: b1}, y1)
		y.AddIncoming(ir.Edge{From: b2}, y2)
		f.Ret(b3, p1, f.Binary(b3, ir.Add, f.Binary(b3, ir.Add, x, y, p1), x0, p1))
		return p, f
	},
	// m := p1*7; for i := 0; i < p0; i++ { t += g(i) ^ m }; return t + m:
	// a call in every iteration, with values from before the loop.
	"loop": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(2)
		g := splitHelper(p)
		b0, b1, b2, b3 := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		n, k := f.Param(b0, 0, p1), f.Param(b0, 1, p1)
		m := f.Binary(b0, ir.Mul, k, f.Const(b0, 7, p1), p1)
		zero := f.Const(b0, 0, p1)
		f.Jump(b0, b1, p1)
		t, i := f.Phi(b1, ir.I64, p1), f.Phi(b1, ir.I64, p1)
		f.Branch(b1, f.Compare(b1, ir.Lt, i, n, p1), b2, b3, p1)
		z := f.Binary(b2, ir.Xor, f.Call(b2, g, []*ir.Instr{i}, p1), m, p1)
		t2 := f.Binary(b2, ir.Add, t, z, p1)
		i2 := f.Binary(b2, ir.Add, i, f.Const(b2, 1, p1), p1)
		f.Jump(b2, b1, p1)
		f.Ret(b3, p1, f.Binary(b3, ir.Add, t, m, p1))
		t.AddIncoming(ir.Edge{From: b0}, zero)
		t.AddIncoming(ir.Edge{From: b2}, t2)
		i.AddIncoming(ir.Edge{From: b0}, zero)
		i.AddIncoming(ir.Edge{From: b2}, i2)
		return p, f
	},
	// if p0 < 2 { return p0 }; return f(p0-1) + f(p0-2): p0 and the first
	// result are live across the recursive calls.
	"recursive": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		b0, b1, b2 := f.Entry(), f.NewBlock(), f.NewBlock()
		n := f.Param(b0, 0, p1)
		f.Branch(b0, f.Compare(b0, ir.Lt, n, f.Const(b0, 2, p1), p1), b1, b2, p1)
		f.Ret(b1, p1, n)
		a := f.Call(b2, f, []*ir.Instr{f.Binary(b2, ir.Sub, n, f.Const(b2, 1, p1), p1)}, p1)
		c := f.Call(b2, f, []*ir.Instr{f.Binary(b2, ir.Sub, n, f.Const(b2, 2, p1), p1)}, p1)
		f.Ret(b2, p1, f.Binary(b2, ir.Add, a, c, p1))
		return p, f
	},
	// a := g(p0); b := g(p0+a); c := g(p0-b); return p0*a + b + c: one
	// block, values live across one, two, or three calls.
	"calls": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		g := splitHelper(p)
		b := f.Entry()
		x := f.Param(b, 0, p1)
		a := f.Call(b, g, []*ir.Instr{x}, p1)
		bb := f.Call(b, g, []*ir.Instr{f.Binary(b, ir.Add, x, a, p1)}, p1)
		c := f.Call(b, g, []*ir.Instr{f.Binary(b, ir.Sub, x, bb, p1)}, p1)
		r := f.Binary(b, ir.Add, f.Binary(b, ir.Add, f.Binary(b, ir.Mul, x, a, p1), bb, p1), c, p1)
		f.Ret(b, p1, r)
		return p, f
	},
	// m := p1*3; for i := 0; i < p0; i++ { t += i*m ^ p1 }; return g(t) +
	// m + p1 + p0: qsort's shape, a loop without calls before one. p0, p1,
	// and m are live across the call after the loop.
	"partition": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(2)
		g := splitHelper(p)
		b0, b1, b2, b3 := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		n, k := f.Param(b0, 0, p1), f.Param(b0, 1, p1)
		m := f.Binary(b0, ir.Mul, k, f.Const(b0, 3, p1), p1)
		zero := f.Const(b0, 0, p1)
		f.Jump(b0, b1, p1)
		t, i := f.Phi(b1, ir.I64, p1), f.Phi(b1, ir.I64, p1)
		f.Branch(b1, f.Compare(b1, ir.Lt, i, n, p1), b2, b3, p1)
		v := f.Binary(b2, ir.Xor, f.Binary(b2, ir.Mul, i, m, p1), k, p1)
		t2 := f.Binary(b2, ir.Add, t, v, p1)
		i2 := f.Binary(b2, ir.Add, i, f.Const(b2, 1, p1), p1)
		f.Jump(b2, b1, p1)
		y := f.Call(b3, g, []*ir.Instr{t}, p1)
		f.Ret(b3, p1, f.Binary(b3, ir.Add, f.Binary(b3, ir.Add, f.Binary(b3, ir.Add, y, m, p1), k, p1), n, p1))
		t.AddIncoming(ir.Edge{From: b0}, zero)
		t.AddIncoming(ir.Edge{From: b2}, t2)
		i.AddIncoming(ir.Edge{From: b0}, zero)
		i.AddIncoming(ir.Edge{From: b2}, i2)
		return p, f
	},
	// The same over memory, as qsort's slice: a := new [p0+1]int; for i :=
	// 0; i < p0; i++ { a[i] = i*p1 }; y := g(p0); return a[0] + y + p0. a's
	// base and p0 are live across the call after the loop.
	"partitionMem": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(2)
		g := splitHelper(p)
		b0, b1, b2, b3 := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		n, k := f.Param(b0, 0, p1), f.Param(b0, 1, p1)
		eight := f.Const(b0, 8, p1)
		base := f.AllocNoScan(b0, f.Binary(b0, ir.Mul, f.Binary(b0, ir.Add, n, f.Const(b0, 1, p1), p1), eight, p1), p1)
		zero := f.Const(b0, 0, p1)
		f.Jump(b0, b1, p1)
		i := f.Phi(b1, ir.I64, p1)
		f.Branch(b1, f.Compare(b1, ir.Lt, i, n, p1), b2, b3, p1)
		f.StM(b2, base, f.Binary(b2, ir.Mul, i, eight, p1), f.Binary(b2, ir.Mul, i, k, p1), p1)
		i2 := f.Binary(b2, ir.Add, i, f.Const(b2, 1, p1), p1)
		f.Jump(b2, b1, p1)
		y := f.Call(b3, g, []*ir.Instr{n}, p1)
		first := f.LdM(b3, ir.I64, base, f.Const(b3, 0, p1), p1)
		f.Ret(b3, p1, f.Binary(b3, ir.Add, f.Binary(b3, ir.Add, first, y, p1), n, p1))
		i.AddIncoming(ir.Edge{From: b0}, zero)
		i.AddIncoming(ir.Edge{From: b2}, i2)
		return p, f
	},
	// m := p1*5; for i := 0; ; { s ^= g(i) + m; i++; if !(i < p0) break }
	// with m passed around the loop by a φ: the φ's operand is read at the
	// end of the loop block, after the call, and the comparison before its
	// branch is fused, so the reload must go before the comparison.
	"edge": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(2)
		g := splitHelper(p)
		b0, b1, b2 := f.Entry(), f.NewBlock(), f.NewBlock()
		n, k := f.Param(b0, 0, p1), f.Param(b0, 1, p1)
		m := f.Binary(b0, ir.Mul, k, f.Const(b0, 5, p1), p1)
		zero := f.Const(b0, 0, p1)
		f.Jump(b0, b1, p1)
		x, i, s := f.Phi(b1, ir.I64, p1), f.Phi(b1, ir.I64, p1), f.Phi(b1, ir.I64, p1)
		y := f.Call(b1, g, []*ir.Instr{i}, p1)
		s2 := f.Binary(b1, ir.Xor, s, f.Binary(b1, ir.Add, y, x, p1), p1)
		i2 := f.Binary(b1, ir.Add, i, f.Const(b1, 1, p1), p1)
		f.Branch(b1, f.Compare(b1, ir.Lt, i2, n, p1), b1, b2, p1)
		f.Ret(b2, p1, f.Binary(b2, ir.Add, s2, m, p1))
		x.AddIncoming(ir.Edge{From: b0}, m)
		x.AddIncoming(ir.Edge{From: b1}, m)
		i.AddIncoming(ir.Edge{From: b0}, zero)
		i.AddIncoming(ir.Edge{From: b1}, i2)
		s.AddIncoming(ir.Edge{From: b0}, zero)
		s.AddIncoming(ir.Edge{From: b1}, s2)
		return p, f
	},
	// a := p0*3; y := g(p0); println(a, y); return a - y: println reads
	// the split value's cell, and the return a reload.
	"println": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		g := splitHelper(p)
		b := f.Entry()
		x := f.Param(b, 0, p1)
		a := f.Binary(b, ir.Mul, x, f.Const(b, 3, p1), p1)
		y := f.Call(b, g, []*ir.Instr{x}, p1)
		f.Println(b, []*ir.Instr{a, y}, p1)
		f.Ret(b, p1, f.Binary(b, ir.Sub, a, y, p1))
		return p, f
	},
	// v_j := p0*(j+2) for j < 14; y := g(p0); return y + v_0 + ... + v_13:
	// more split values live after the call than registers.
	"pressure": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		g := splitHelper(p)
		b := f.Entry()
		x := f.Param(b, 0, p1)
		var vs []*ir.Instr
		for j := range 14 {
			vs = append(vs, f.Binary(b, ir.Mul, x, f.Const(b, int64(j+2), p1), p1))
		}
		s := f.Call(b, g, []*ir.Instr{x}, p1)
		for _, v := range vs {
			s = f.Binary(b, ir.Add, s, v, p1)
		}
		f.Ret(b, p1, s)
		return p, f
	},
	// q := new(int); *q = p0; r := new(int); *r = *q + 1; return *q + *r:
	// a pointer live across an allocation, which may collect.
	"ptr": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		b := f.Entry()
		x := f.Param(b, 0, p1)
		zero, eight := f.Const(b, 0, p1), f.Const(b, 8, p1)
		q := f.Alloc(b, eight, p1)
		f.StM(b, q, zero, x, p1)
		r := f.Alloc(b, eight, p1)
		f.StM(b, r, zero, f.Binary(b, ir.Add, f.LdM(b, ir.I64, q, zero, p1), f.Const(b, 1, p1), p1), p1)
		f.Ret(b, p1, f.Binary(b, ir.Add, f.LdM(b, ir.I64, q, zero, p1), f.LdM(b, ir.I64, r, zero, p1), p1))
		return p, f
	},
	// t := 0; for i := 0; i < p0; i++ { t += i*p1 }; println(t); return t+1:
	// t is a φ of the loop, printed after it, so its cell is written after
	// the loop, not in every iteration.
	"printLoop": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(2)
		b0, b1, b2, b3 := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		n, k := f.Param(b0, 0, p1), f.Param(b0, 1, p1)
		zero := f.Const(b0, 0, p1)
		f.Jump(b0, b1, p1)
		t, i := f.Phi(b1, ir.I64, p1), f.Phi(b1, ir.I64, p1)
		f.Branch(b1, f.Compare(b1, ir.Lt, i, n, p1), b2, b3, p1)
		t2 := f.Binary(b2, ir.Add, t, f.Binary(b2, ir.Mul, i, k, p1), p1)
		i2 := f.Binary(b2, ir.Add, i, f.Const(b2, 1, p1), p1)
		f.Jump(b2, b1, p1)
		f.Println(b3, []*ir.Instr{t}, p1)
		f.Ret(b3, p1, f.Binary(b3, ir.Add, t, f.Const(b3, 1, p1), p1))
		t.AddIncoming(ir.Edge{From: b0}, zero)
		t.AddIncoming(ir.Edge{From: b2}, t2)
		i.AddIncoming(ir.Edge{From: b0}, zero)
		i.AddIncoming(ir.Edge{From: b2}, i2)
		return p, f
	},
	// x := p0*3; if p0 < 0 { return x + g(p0) }; return x - 1: x needs its
	// cell only on the path that calls, so it is written only there.
	"cold": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		g := splitHelper(p)
		b0, b1, b2 := f.Entry(), f.NewBlock(), f.NewBlock()
		x0 := f.Param(b0, 0, p1)
		x := f.Binary(b0, ir.Mul, x0, f.Const(b0, 3, p1), p1)
		f.Branch(b0, f.Compare(b0, ir.Lt, x0, f.Const(b0, 0, p1), p1), b1, b2, p1)
		f.Ret(b1, p1, f.Binary(b1, ir.Add, x, f.Call(b1, g, []*ir.Instr{x0}, p1), p1))
		f.Ret(b2, p1, f.Binary(b2, ir.Sub, x, f.Const(b2, 1, p1), p1))
		return p, f
	},
	// x := p0*3; if p0 < 0 { g(p0) }; println(x); return p0: x crosses the
	// call in one arm and is otherwise only printed, at the join, so its
	// cell must be written where it dominates the println too.
	"printJoin": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		g := splitHelper(p)
		b0, b1, b2 := f.Entry(), f.NewBlock(), f.NewBlock()
		x0 := f.Param(b0, 0, p1)
		x := f.Binary(b0, ir.Mul, x0, f.Const(b0, 3, p1), p1)
		f.Branch(b0, f.Compare(b0, ir.Lt, x0, f.Const(b0, 0, p1), p1), b1, b2, p1)
		f.Call(b1, g, []*ir.Instr{x0}, p1)
		f.Jump(b1, b2, p1)
		f.Println(b2, []*ir.Instr{x}, p1)
		f.Ret(b2, p1, x0)
		return p, f
	},
	// An irreducible cycle, b1 and b2 each entered from b0, calling g in
	// each, with x := p0*3 live around it: the cell is written where x is
	// defined. x < 0 runs b0 b1 b2 b3, x > 0 b0 b2 b1 b3, x = 0 b0 b2 b3.
	"irreducible": func() (*ir.Program, *ir.Func) {
		p, f := raFunc(1)
		g := splitHelper(p)
		b0, b1, b2, b3 := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		x0 := f.Param(b0, 0, p1)
		x := f.Binary(b0, ir.Mul, x0, f.Const(b0, 3, p1), p1)
		zero := f.Const(b0, 0, p1)
		f.Branch(b0, f.Compare(b0, ir.Lt, x0, zero, p1), b1, b2, p1)
		f.Call(b1, g, []*ir.Instr{x}, p1)
		f.Branch(b1, f.Compare(b1, ir.Lt, x0, f.Const(b1, 0, p1), p1), b2, b3, p1)
		f.Call(b2, g, []*ir.Instr{x0}, p1)
		f.Branch(b2, f.Compare(b2, ir.Gt, x0, f.Const(b2, 0, p1), p1), b1, b3, p1)
		f.Ret(b3, p1, f.Binary(b3, ir.Add, x, x0, p1))
		return p, f
	},
}

// splitArgs are the arguments main calls each function of splitFuncs with.
var splitArgs = map[string][][]int64{
	"branch":       {{-3}, {0}, {5}},
	"loop":         {{0, 1}, {1, 2}, {20, -9}},
	"recursive":    {{0}, {1}, {15}},
	"calls":        {{0}, {7}, {-1 << 40}},
	"partition":    {{0, 4}, {1, -2}, {100, 12345}},
	"partitionMem": {{0, 4}, {1, -2}, {100, 7}},
	"edge":         {{0, 3}, {1, 3}, {50, -1}},
	"println":      {{2}, {-6}},
	"pressure":     {{1}, {-1 << 50}},
	"ptr":          {{41}, {-1}},
	"printLoop":    {{0, 3}, {5, 7}},
	"cold":         {{-4}, {4}},
	"irreducible":  {{-2}, {0}, {3}},
	"printJoin":    {{-2}, {5}},
}

// splitBuild builds the named split test program and verifies it.
func splitBuild(t *testing.T, name string) (*ir.Program, *ir.Func) {
	t.Helper()
	p, f := splitFuncs[name]()
	splitMain(p, f, splitArgs[name])
	if errs := ir.Verify(p); len(errs) > 0 {
		t.Fatalf("%s: Verify: %v\n%s", name, errs, p)
	}
	return p, f
}

// splitMain completes main as raMain does, with the argument lists args.
func splitMain(p *ir.Program, f *ir.Func, args [][]int64) {
	m := p.Funcs[0]
	b := m.Entry()
	for _, list := range args {
		var vs []*ir.Instr
		for _, a := range list {
			vs = append(vs, m.Const(b, a, p1))
		}
		m.Println(b, []*ir.Instr{m.Call(b, f, vs, p1)}, p1)
	}
	m.Ret(b, p1)
}

// countOp returns the number of instructions of f with op op.
func countOp(f *ir.Func, op ir.Op) int {
	n := 0
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Op == op {
				n++
			}
		}
	}
	return n
}

// TestSplitCalls splits each function of splitFuncs in place. The split
// program must verify and give the interpreter's results unchanged, every
// function must have something split, every value of the split function
// that is live across a call must be a copy (a cell), and allocating it,
// with and without coalescing, must pass checkAllocation.
func TestSplitCalls(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(splitFuncs)) {
		ref, _ := splitBuild(t, name)
		var want bytes.Buffer
		if code, err := interp.Run(ref, &want); err != nil || code != 0 {
			t.Fatalf("%s: interpreter: exit %d, %v", name, code, err)
		}
		p, f := splitBuild(t, name)
		n := SplitCalls(f)
		if n == 0 {
			t.Fatalf("%s: nothing split", name)
		}
		if errs := ir.Verify(p); len(errs) > 0 {
			t.Fatalf("%s: split IR does not verify: %v\n%s", name, errs, funcText(f))
		}
		var got bytes.Buffer
		if code, err := interp.Run(p, &got); err != nil || code != 0 || got.String() != want.String() {
			t.Fatalf("%s: split IR: exit %d, %v, output differs:\n%s\n%s", name, code, err, diffLine(got.String(), want.String()), funcText(f))
		}
		if again := SplitCalls(f); again != n {
			// The cells are live across the calls, and only they: splitting
			// again splits each cell once more, and nothing else.
			t.Errorf("%s: split %d values, then %d", name, n, again)
		}
		p, f = splitBuild(t, name)
		SplitCalls(f)
		d := ir.Dominators(f)
		for _, v := range splitCandidates(f, d, liveness(f, d)) {
			if v.Op != ir.Copy {
				t.Errorf("%s: v%d is live across a call after the split, and is not its cell", name, v.ID)
			}
		}
		for _, coalesce := range []bool{false, true} {
			regs, err := allocateExcept(f, nil, coalesce)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if err := checkAllocation(f, regs); err != nil {
				t.Fatalf("%s: coalesce %v: %v\n%s", name, coalesce, err, describe(f, regs))
			}
		}
		t.Logf("%s: %d values split, %d copies", name, n, countOp(f, ir.Copy))
	}
}

// TestSplitNative runs each function of splitFuncs natively, built with
// Split under ABI-R1 and ABI-S0, against the interpreter. Emitting checks
// every allocation, selection, register-form sequence, and ABI-R1 site,
// must be deterministic, and must not change the program.
func TestSplitNative(t *testing.T) {
	s0 := splitOptions
	s0.ABIR1 = false
	for _, name := range slices.Sorted(maps.Keys(splitFuncs)) {
		p, _ := splitBuild(t, name)
		var want bytes.Buffer
		if code, err := interp.Run(p, &want); err != nil || code != 0 {
			t.Fatalf("%s: interpreter: exit %d, %v", name, code, err)
		}
		before := p.String()
		for _, opts := range []EmitOptions{splitOptions, s0} {
			asm, err := EmitWith(p, opts)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if again, err := EmitWith(p, opts); err != nil || !bytes.Equal(asm, again) {
				t.Fatalf("%s: emitting is not deterministic: %v", name, err)
			}
			if p.String() != before {
				t.Fatalf("%s: emitting changed the program", name)
			}
			if out, code := execute(t, link(t, t.TempDir(), withRuntime(asm)), nil); code != 0 || out != want.String() {
				t.Errorf("%s: ABI-R1 %v: native exit %d, output differs from the interpreter's:\n%s",
					name, opts.ABIR1, code, diffLine(out, want.String()))
			}
		}
	}
}

// blockCode returns the code of block b of function f in asm (function
// index fi): from its label to the next label.
func blockCode(t *testing.T, asm []byte, fi, b int) string {
	t.Helper()
	label := fmt.Sprintf(".L%d.b%d:\n", fi, b)
	i := bytes.Index(asm, []byte(label))
	if i < 0 {
		t.Fatalf("no label %s", strings.TrimSpace(label))
	}
	rest := string(asm[i+len(label):])
	if j := regexp.MustCompile(`(?m)^\S`).FindStringIndex(rest); j != nil {
		rest = rest[:j[0]]
	}
	return rest
}

// frameOperand matches an instruction operand in the frame.
var frameOperand = regexp.MustCompile(`(?m)^\t[a-z].*\(%rbp\)`)

// TestSplitPartitionLoop checks the case Split is for, qsort's shape: values
// used in a loop without calls and live across a call after it stay in
// registers in the loop. Without Split, RA-0 reads them from their cells in
// every iteration; with it, the loop's blocks (b1 and b2 of function 1)
// touch no frame memory and contain no copy, and the cells are written
// once, before the loop.
func TestSplitPartitionLoop(t *testing.T) {
	for _, name := range []string{"partition", "partitionMem"} {
		p, _ := splitBuild(t, name)
		plain := splitOptions
		plain.Split = false
		for _, opts := range []EmitOptions{plain, splitOptions} {
			asm, err := EmitWith(p, opts)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			var loop string
			for _, b := range []int{1, 2} {
				loop += blockCode(t, asm, 1, b)
			}
			mem := frameOperand.FindAllString(loop, -1)
			switch {
			case !opts.Split && len(mem) == 0:
				t.Errorf("%s: without Split, the loop already touches no frame memory: the test shows nothing\n%s", name, loop)
			case opts.Split && len(mem) > 0:
				t.Errorf("%s: with Split, the loop touches frame memory: %q\n%s", name, mem, loop)
			case opts.Split && strings.Contains(loop, "copy"):
				t.Errorf("%s: with Split, the loop contains a copy\n%s", name, loop)
			}
			t.Logf("%s: Split %v: %d frame operands in the loop", name, opts.Split, len(mem))
		}
	}
}

// TestSplitPlacement checks where the copies go on the shapes that decide
// it: a join reached clobbered on one edge reads the cells, directly where a
// value has one use there (branch), a block reached
// unclobbered on every edge reads the register (branch's other arm), and a
// φ operand read after a call is reloaded before the fused comparison of its
// block's branch (edge).
func TestSplitPlacement(t *testing.T) {
	_, f := splitBuild(t, "branch")
	SplitCalls(f)
	b0, b2, b3 := f.Blocks[0], f.Blocks[2], f.Blocks[3]
	spills := 0
	for _, in := range b0.Instrs {
		if in.Op == ir.Copy {
			spills++
		}
	}
	if spills != 2 {
		t.Errorf("branch: %d cells written in b0, want 2 (p0 and x)\n%s", spills, funcText(f))
	}
	if n := countIn(b2, ir.Copy); n != 0 {
		t.Errorf("branch: %d copies in the arm without a call, want none\n%s", n, funcText(f))
	}
	// Each of p0 and x has one use in the join, which reads its cell
	// directly instead of a reload.
	if n := countIn(b3, ir.Copy); n != 0 {
		t.Errorf("branch: %d reloads in the join, want none\n%s", n, funcText(f))
	}
	for _, in := range b3.Instrs {
		if in.Op == ir.Add && in.Args[0].Op != ir.Copy && in.Args[1].Op != ir.Copy {
			t.Errorf("branch: %s in the join reads no cell\n%s", in, funcText(f))
		}
	}

	_, f = splitBuild(t, "edge")
	SplitCalls(f)
	b1 := f.Blocks[1]
	n := len(b1.Instrs)
	br, cmp, reload := b1.Instrs[n-1], b1.Instrs[n-2], b1.Instrs[n-3]
	if br.Op != ir.Branch || !cmp.Op.IsComparison() || br.Args[0] != cmp || reload.Op != ir.Copy || reload.Args[0].Op != ir.Copy {
		t.Fatalf("edge: the loop block does not end reload, comparison, branch:\n%s", funcText(f))
	}
	for _, phi := range b1.Instrs {
		if phi.Op == ir.Phi && phi.Args[1] == reload {
			goto found
		}
	}
	t.Fatalf("edge: no φ reads the reload on the back edge:\n%s", funcText(f))
found:
	if sel := selectFunc(f); !sel.skip[cmp] {
		t.Errorf("edge: the comparison before the branch is not fused after the split")
	}
}

// funcText prints f.
func funcText(f *ir.Func) string { return (&ir.Program{Funcs: []*ir.Func{f}}).String() }

func countIn(b *ir.Block, op ir.Op) int {
	n := 0
	for _, in := range b.Instrs {
		if in.Op == op {
			n++
		}
	}
	return n
}

// TestSplitDropsOverLimit checks that a split taking a function past
// maxAllocValues is not used: the function keeps RA-0's allocation instead
// of losing every register.
func TestSplitDropsOverLimit(t *testing.T) {
	p, f := raFunc(1)
	g := splitHelper(p)
	b := f.Entry()
	x := f.Param(b, 0, p1)
	// One value split, at the limit before the split: x, the call, and
	// maxAllocValues-2 negations of it.
	s := f.Call(b, g, []*ir.Instr{x}, p1)
	for range maxAllocValues - 3 {
		s = f.Neg(b, s, p1)
	}
	f.Ret(b, p1, f.Binary(b, ir.Add, s, x, p1))
	splitMain(p, f, [][]int64{{5}})
	if countValues(f) != maxAllocValues {
		t.Fatalf("%d values, want %d", countValues(f), maxAllocValues)
	}
	asm, err := EmitWith(p, splitOptions)
	if err != nil {
		t.Fatal(err)
	}
	plain := splitOptions
	plain.Split = false
	want, err := EmitWith(p, plain)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(asm, want) {
		t.Errorf("the split past the limit was used")
	}
	if !strings.Contains(blockCode(t, asm, 1, 0), "%rbx") {
		t.Errorf("the function has no registers")
	}
}

// TestSplitStorePlacement checks where the cell is written (D-064, step 2):
// after a loop when the value is a φ of the loop needed in memory only
// after it (printLoop), only on the path that calls (cold), and where the
// value is defined in irreducible control flow (irreducible). In printLoop
// the loop then keeps t in a register, natively too.
func TestSplitStorePlacement(t *testing.T) {
	cellOf := func(f *ir.Func, b *ir.Block, v *ir.Instr) bool {
		for _, in := range b.Instrs {
			if in.Op == ir.Copy && in.Args[0] == v {
				return true
			}
		}
		return false
	}
	_, f := splitBuild(t, "printLoop")
	tv := f.Blocks[1].Instrs[0]
	SplitCalls(f)
	for _, b := range f.Blocks[1:3] {
		if n := countIn(b, ir.Copy); n != 0 {
			t.Errorf("printLoop: %d copies in loop block b%d\n%s", n, b.ID, funcText(f))
		}
	}
	if !cellOf(f, f.Blocks[3], tv) {
		t.Errorf("printLoop: t's cell is not written after the loop\n%s", funcText(f))
	}
	p, _ := splitBuild(t, "printLoop")
	asm, err := EmitWith(p, splitOptions)
	if err != nil {
		t.Fatal(err)
	}
	if loop := blockCode(t, asm, 1, 1) + blockCode(t, asm, 1, 2); frameOperand.MatchString(loop) {
		t.Errorf("printLoop: the loop touches frame memory:\n%s", loop)
	}

	_, f = splitBuild(t, "cold")
	x := f.Blocks[0].Instrs[2] // param, const 3, x
	SplitCalls(f)
	if countIn(f.Blocks[0], ir.Copy) != 0 || !cellOf(f, f.Blocks[1], x) {
		t.Errorf("cold: x's cell is not written only on the path that calls\n%s", funcText(f))
	}

	_, f = splitBuild(t, "irreducible")
	x = f.Blocks[0].Instrs[2]
	if _, reducible := loopNest(f, ir.Dominators(f)); reducible {
		t.Fatal("irreducible: loopNest reports reducible control flow")
	}
	SplitCalls(f)
	if !cellOf(f, f.Blocks[0], x) {
		t.Errorf("irreducible: x's cell is not written where x is defined\n%s", funcText(f))
	}
}

// TestLoopNest checks loop headers and depths on raFuncs' shift, a loop
// around a diamond, and that its control flow is reducible.
func TestLoopNest(t *testing.T) {
	_, f := raBuild(t, "shift")
	loops, reducible := loopNest(f, ir.Dominators(f))
	if !reducible {
		t.Error("shift: reported irreducible")
	}
	// b1 is the loop's head; b2 to b5 its body; b0 and b6 outside.
	want := [][]int{nil, {1}, {1}, {1}, {1}, {1}, nil}
	for id, w := range want {
		if !slices.Equal(loops[id], w) {
			t.Errorf("b%d: loop headers %v, want %v", id, loops[id], w)
		}
	}
}

// TestSpillWeight checks that, where more values are live than registers,
// the one used inside a loop keeps its register over values used more
// often outside it: uses weigh 8 to their loop depth (useWeight). hot
// (p1) is used once, in the loop; p2 to p12 twice each, after it.
func TestSpillWeight(t *testing.T) {
	_, f := raFunc(13)
	b0, b1, b2, b3 := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
	var ps []*ir.Instr
	for i := range 13 {
		ps = append(ps, f.Param(b0, i, p1))
	}
	zero := f.Const(b0, 0, p1)
	f.Jump(b0, b1, p1)
	tv, i := f.Phi(b1, ir.I64, p1), f.Phi(b1, ir.I64, p1)
	f.Branch(b1, f.Compare(b1, ir.Lt, i, ps[0], p1), b2, b3, p1)
	t2 := f.Binary(b2, ir.Add, tv, ps[1], p1)
	i2 := f.Binary(b2, ir.Add, i, f.Const(b2, 1, p1), p1)
	f.Jump(b2, b1, p1)
	sum := tv
	for _, x := range ps[2:] {
		sum = f.Binary(b3, ir.Add, f.Binary(b3, ir.Add, sum, x, p1), x, p1)
	}
	f.Ret(b3, p1, sum)
	tv.AddIncoming(ir.Edge{From: b0}, zero)
	tv.AddIncoming(ir.Edge{From: b2}, t2)
	i.AddIncoming(ir.Edge{From: b0}, zero)
	i.AddIncoming(ir.Edge{From: b2}, i2)
	regs, err := allocate(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkAllocation(f, regs); err != nil {
		t.Fatal(err)
	}
	for _, v := range []*ir.Instr{ps[0], ps[1], tv, i} {
		if _, ok := regs[v]; !ok {
			t.Errorf("v%d, used in the loop, has no register\n%s", v.ID, describe(f, regs))
		}
	}
}
