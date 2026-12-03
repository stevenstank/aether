package opt

import (
	"testing"

	"github.com/stevenstank/aether/internal/ir"
)

// nilCheck appends lowering's check of p to b, a branch to a block of its
// own that panics, and returns the block that continues.
func nilCheck(f *ir.Func, b *ir.Block, p *ir.Instr) *ir.Block {
	fail, ok := f.NewBlock(), f.NewBlock()
	f.Branch(b, f.Compare(b, ir.Eq, p, f.TypedConst(b, ir.Ptr, 0, at), at), fail, ok, at)
	f.Panic(fail, ir.PanicNil, at)
	return ok
}

// use appends a load through p, so that the check guards something.
func use(f *ir.Func, b *ir.Block, p *ir.Instr) {
	f.Println(b, []*ir.Instr{f.LdM(b, ir.I64, p, f.Const(b, 0, at), at)}, at)
}

// nilChecksLeft builds an SSA function top(p, q ptr) with build, runs
// NilChecks, Fold, and DCE, and returns the panics left.
func nilChecksLeft(t *testing.T, build func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block) int {
	t.Helper()
	prog := &ir.Program{}
	g := prog.NewFunc("g", "p.go", at)
	g.Results, g.SSA = []ir.Type{ir.Ptr}, true
	g.Ret(g.Entry(), at, g.TypedConst(g.Entry(), ir.Ptr, 0, at))
	f := prog.NewFunc("top", "p.go", at)
	f.Params, f.SSA = []ir.Type{ir.Ptr, ir.Ptr}, true
	b := f.Entry()
	p, q := f.Param(b, 0, at), f.Param(b, 1, at)
	f.Ret(build(prog, f, b, p, q), at)
	if errs := ir.VerifyFuncs(prog, prog.Funcs); len(errs) > 0 {
		t.Fatalf("fixture: %v\n%s", errs, prog)
	}
	if _, err := NilChecks(f); err != nil {
		t.Fatal(err)
	}
	for _, pass := range []func(*ir.Func) (bool, error){Fold, DCE} {
		if _, err := pass(f); err != nil {
			t.Fatal(err)
		}
	}
	if errs := ir.VerifyFuncs(prog, prog.Funcs); len(errs) > 0 {
		t.Fatalf("after: %v\n%s", errs, prog)
	}
	n := 0
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.Panic && in.Index == ir.PanicNil {
				n++
			}
		}
	}
	return n
}

// TestNilChecks checks which checks are removed: by provenance (Alloc,
// Addr, Str, PAdd of such, a loop's phi of such), and by a dominating check
// of the same value, either way round and as p != nil; and which are kept:
// a parameter, a call's result, a load, a global, a phi with a nil value, a
// PAdd of an unchecked pointer, a check after a join, a check in the other
// arm, the first check itself, and a pointer derived from a checked one.
func TestNilChecks(t *testing.T) {
	cases := []struct {
		name  string
		left  int
		build func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block
	}{
		{"alloc", 0, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			a := f.Alloc(b, f.Const(b, 16, at), at)
			b = nilCheck(f, b, a)
			use(f, b, a)
			return b
		}},
		{"zero-size alloc", 0, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			return nilCheck(f, b, f.Alloc(b, f.Const(b, 0, at), at))
		}},
		{"addr and str", 0, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			b = nilCheck(f, b, f.Addr(b, f.NewMem("m", 8, 8, at), at))
			prog.Intern("s")
			return nilCheck(f, b, f.Str(b, 0, at))
		}},
		{"padd of alloc", 0, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			a := f.Alloc(b, f.Const(b, 64, at), at)
			x := f.PAdd(b, a, f.Const(b, 8, at), at)
			return nilCheck(f, b, x)
		}},
		{"loop phi of allocs", 0, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			a := f.Alloc(b, f.Const(b, 64, at), at)
			head, body, exit := f.NewBlock(), f.NewBlock(), f.NewBlock()
			f.Jump(b, head, at)
			x := f.Phi(head, ir.Ptr, at)
			f.Branch(head, f.Compare(head, ir.Ne, x, a, at), body, exit, at)
			ok := nilCheck(f, body, x)
			y := f.PAdd(ok, x, f.Const(ok, 8, at), at)
			f.Jump(ok, head, at)
			x.AddIncoming(ir.Edge{From: b}, a)
			x.AddIncoming(ir.Edge{From: ok}, y)
			return exit
		}},
		{"dominating check", 1, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			b = nilCheck(f, b, p)
			use(f, b, p)
			yes, no, join := f.NewBlock(), f.NewBlock(), f.NewBlock()
			f.Branch(b, f.Compare(b, ir.Eq, q, q, at), yes, no, at)
			yes = nilCheck(f, yes, p)
			f.Jump(yes, join, at)
			f.Jump(no, join, at)
			return nilCheck(f, join, p)
		}},
		{"user's p != nil, nil first", 0, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			yes, no := f.NewBlock(), f.NewBlock()
			f.Branch(b, f.Compare(b, ir.Ne, f.TypedConst(b, ir.Ptr, 0, at), p, at), yes, no, at)
			yes = nilCheck(f, yes, p)
			use(f, yes, p)
			f.Ret(no, at)
			return yes
		}},
		{"parameter", 1, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			return nilCheck(f, b, p)
		}},
		{"call result", 1, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			return nilCheck(f, b, f.Call(b, prog.Funcs[0], nil, at))
		}},
		{"load", 1, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			a := f.Alloc(b, f.Const(b, 8, at), at)
			return nilCheck(f, b, f.LdM(b, ir.Ptr, a, f.Const(b, 0, at), at))
		}},
		{"phi with nil", 1, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			a := f.Alloc(b, f.Const(b, 8, at), at)
			yes, join := f.NewBlock(), f.NewBlock()
			f.Branch(b, f.Compare(b, ir.Eq, q, q, at), yes, join, at)
			nil0 := f.TypedConst(yes, ir.Ptr, 0, at)
			f.Jump(yes, join, at)
			x := f.Phi(join, ir.Ptr, at)
			x.AddIncoming(ir.Edge{From: b, Index: 1}, a)
			x.AddIncoming(ir.Edge{From: yes}, nil0)
			return nilCheck(f, join, x)
		}},
		{"padd of parameter", 1, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			return nilCheck(f, b, f.PAdd(b, p, f.Const(b, 0, at), at))
		}},
		{"check after a join", 2, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			yes, join := f.NewBlock(), f.NewBlock()
			f.Branch(b, f.Compare(b, ir.Eq, q, q, at), yes, join, at)
			yes = nilCheck(f, yes, p)
			f.Jump(yes, join, at)
			return nilCheck(f, join, p)
		}},
		{"target also reached unchecked", 2, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			// x checks p and continues at join, which y, not checking p,
			// also reaches: p may be nil in join.
			x, y, fail, join := f.NewBlock(), f.NewBlock(), f.NewBlock(), f.NewBlock()
			f.Branch(b, f.Compare(b, ir.Eq, q, q, at), x, y, at)
			f.Branch(x, f.Compare(x, ir.Eq, p, f.TypedConst(x, ir.Ptr, 0, at), at), fail, join, at)
			f.Panic(fail, ir.PanicNil, at)
			f.Jump(y, join, at)
			return nilCheck(f, join, p)
		}},
		{"check in the other arm", 2, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			yes, no, join := f.NewBlock(), f.NewBlock(), f.NewBlock()
			f.Branch(b, f.Compare(b, ir.Eq, q, q, at), yes, no, at)
			yes = nilCheck(f, yes, p)
			no = nilCheck(f, no, p)
			f.Jump(yes, join, at)
			f.Jump(no, join, at)
			return join
		}},
		{"another value from a checked one", 2, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			b = nilCheck(f, b, q)
			x := f.LdM(b, ir.Ptr, q, f.Const(b, 0, at), at)
			b = nilCheck(f, b, x)
			return nilCheck(f, b, q) // removed; x's kept
		}},
		{"other pointer checked", 2, func(prog *ir.Program, f *ir.Func, b *ir.Block, p, q *ir.Instr) *ir.Block {
			b = nilCheck(f, b, q)
			return nilCheck(f, b, f.PAdd(b, p, f.Const(b, 0, at), at))
		}},
	}
	for _, c := range cases {
		if got := nilChecksLeft(t, c.build); got != c.left {
			t.Errorf("%s: %d checks left, want %d", c.name, got, c.left)
		}
	}
}
