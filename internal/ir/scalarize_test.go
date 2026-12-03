package ir

import (
	"fmt"
	"strings"
	"testing"
)

// scalarFunc returns an SSA function main of a new program, for build to
// fill.
func scalarFunc(build func(p *Program, f *Func)) (*Program, *Func) {
	p := &Program{}
	f := p.NewFunc("main", "p.go", at)
	f.SSA = true
	build(p, f)
	return p, f
}

// callee adds g(ptr) to p.
func callee(p *Program) *Func {
	g := p.NewFunc("g", "p.go", at)
	g.Params, g.SSA = []Type{Ptr}, true
	g.Ret(g.Entry(), at)
	return g
}

// stm and ldm append a store of v and a load of a t at offset off of the
// object whose address is a.
func stm(f *Func, b *Block, a *Instr, off int64, v *Instr) {
	f.StM(b, a, f.Const(b, off, at), v, at)
}

func ldm(f *Func, b *Block, t Type, a *Instr, off int64) *Instr {
	return f.LdM(b, t, a, f.Const(b, off, at), at)
}

// scalarize verifies p, scalarizes f, verifies p again, and checks that
// want objects were scalarized and kept are left, by name.
func scalarize(t *testing.T, p *Program, f *Func, want int, kept ...string) string {
	t.Helper()
	if errs := Verify(p); len(errs) > 0 {
		t.Fatalf("fixture does not verify: %v\n%s", errs, p)
	}
	n, err := Scalarize(f)
	if err != nil {
		t.Fatal(err)
	}
	if errs := Verify(p); len(errs) > 0 {
		t.Fatalf("scalarized program does not verify: %v\n%s", errs, p)
	}
	if n != want {
		t.Errorf("%d objects scalarized, want %d\n%s", n, want, p)
	}
	var names []string
	for i, m := range f.Mems {
		if m.ID != i {
			t.Errorf("mem %s has ID %d at %d", m.Name, m.ID, i)
		}
		names = append(names, m.Name)
	}
	if strings.Join(names, " ") != strings.Join(kept, " ") {
		t.Errorf("objects left %v, want %v\n%s", names, kept, p)
	}
	return mainText(f)
}

// TestScalarizeStraight checks a struct of three fields of different types
// in one block: every load takes the value stored last, the object and its
// accesses are gone, and the stores' order with the output is kept.
func TestScalarizeStraight(t *testing.T) {
	p, f := scalarFunc(func(p *Program, f *Func) {
		b := f.Entry()
		s := f.NewMem("s", 16, 8, at)
		a := f.Addr(b, s, at)
		stm(f, b, a, 0, f.Const(b, 1, at))
		stm(f, b, a, 8, f.TypedConst(b, I32, -2, at))
		stm(f, b, a, 12, f.TypedConst(b, Bool, 1, at))
		f.Println(b, []*Instr{ldm(f, b, I64, a, 0), ldm(f, b, I32, a, 8)}, at)
		stm(f, b, a, 0, f.Const(b, 3, at))
		f.Println(b, []*Instr{ldm(f, b, I64, a, 0), ldm(f, b, Bool, a, 12)}, at)
		f.Ret(b, at)
	})
	got := scalarize(t, p, f, 1)
	want := `func main ssa @p.go:6:2
b0:
  v1 = const 1 @6:2
  v2 = const 0 @6:2
  v3 = const i32 -2 @6:2
  v4 = const 8 @6:2
  v5 = const true @6:2
  v6 = const 12 @6:2
  v7 = const 0 @6:2
  v9 = const 8 @6:2
  println v1, v3 @6:2
  v11 = const 3 @6:2
  v12 = const 0 @6:2
  v13 = const 0 @6:2
  v15 = const 12 @6:2
  println v11, v5 @6:2
  ret @6:2
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// TestScalarizeJoin checks phis where stores on both arms of a branch join,
// and a field updated in a loop whose header already has a phi: the new
// phi follows it, and the existing phi's use of a load along the back edge
// takes the value the load had.
func TestScalarizeJoin(t *testing.T) {
	p, f := scalarFunc(func(p *Program, f *Func) {
		b0, yes, no, join, head, body, exit := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		s := f.NewMem("s", 8, 8, at)
		a := f.Addr(b0, s, at)
		f.Branch(b0, f.TypedConst(b0, Bool, 1, at), yes, no, at)
		stm(f, yes, a, 0, f.Const(yes, 1, at))
		f.Jump(yes, join, at)
		stm(f, no, a, 0, f.Const(no, 2, at))
		f.Jump(no, join, at)
		zero := f.Const(join, 0, at)
		f.Jump(join, head, at)
		i := f.Phi(head, I64, at)
		f.Branch(head, f.Compare(head, Lt, i, f.Const(head, 10, at), at), body, exit, at)
		x := ldm(f, body, I64, a, 0)
		stm(f, body, a, 0, f.Binary(body, Add, x, f.Const(body, 3, at), at))
		f.Preempt(body, at)
		f.Jump(body, head, at)
		i.AddIncoming(Edge{From: join}, zero)
		i.AddIncoming(Edge{From: body}, x)
		f.Println(exit, []*Instr{ldm(f, exit, I64, a, 0), i}, at)
		f.Ret(exit, at)
	})
	got := scalarize(t, p, f, 1)
	for _, w := range []string{
		"v17 = phi i64, b1.0: v2, b2.0: v4", // the join
		// The loop's phi, then the field's, each taking the other's value
		// along the back edge.
		"v7 = phi i64, b3.0: v6, b5.0: v18 @6:2\n  v18 = phi i64, b3.0: v17, b5.0: v13",
		"v13 = add v18, v12",
		"preempt",
		"println v18, v7",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	for _, op := range []string{"ldm", "stm", "addr"} {
		if strings.Contains(got, op) {
			t.Errorf("%s left in\n%s", op, got)
		}
	}
}

// TestScalarizeKept checks the objects left in memory, each beside one
// that is scalarized, so that one object's failure does not stop
// another's: an address passed to a call, stored, offset by PAdd, merged
// by a phi, or given to Move; an access at a variable offset; fields that
// overlap; one offset of two types; more than MaxScalarFields fields; a
// field loaded on a path with no store (the precondition of LdM holds at
// run time only if that path is never taken, which cannot be proved); and
// a field loaded with no store at all.
func TestScalarizeKept(t *testing.T) {
	cases := map[string]func(p *Program, f *Func, b *Block, a *Instr) *Block{
		"call": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			f.Call(b, callee(p), []*Instr{a}, at)
			return b
		},
		"stored": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			stm(f, b, f.Alloc(b, f.Const(b, 8, at), at), 0, a)
			return b
		},
		"padd": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			f.Println(b, []*Instr{f.LdM(b, I64, f.PAdd(b, a, f.Const(b, 0, at), at), f.Const(b, 0, at), at)}, at)
			return b
		},
		"phi": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			n := f.NewBlock()
			f.Jump(b, n, at)
			phi := f.Phi(n, Ptr, at)
			phi.AddIncoming(Edge{From: b}, a)
			f.Println(n, []*Instr{ldm(f, n, I64, phi, 0)}, at)
			return n
		},
		"move": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			f.Move(b, f.Alloc(b, f.Const(b, 8, at), at), a, f.Const(b, 8, at), at)
			return b
		},
		"variable": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			off := f.Binary(b, And, f.Const(b, 1, at), f.Const(b, 0, at), at)
			f.Println(b, []*Instr{f.LdM(b, I64, a, off, at)}, at)
			return b
		},
		"overlap": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			// Every load has a store before it: only the overlap keeps it.
			stm(f, b, a, 4, f.TypedConst(b, I32, 9, at))
			f.Println(b, []*Instr{ldm(f, b, I32, a, 4), ldm(f, b, I64, a, 0)}, at)
			return b
		},
		"types": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			f.Println(b, []*Instr{ldm(f, b, U64, a, 0), ldm(f, b, I64, a, 0)}, at)
			return b
		},
		"uninitialized": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			yes, join := f.NewBlock(), f.NewBlock()
			f.Branch(b, f.TypedConst(b, Bool, 1, at), yes, join, at)
			stm(f, yes, a, 8, f.Const(yes, 5, at))
			f.Jump(yes, join, at)
			f.Println(join, []*Instr{ldm(f, join, I64, a, 8)}, at)
			return join
		},
		"outside": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			// Beyond the object, behind a check that never lets it run, as
			// lowering leaves an index folded to a constant (gen0295 of
			// TestTwoAddressNoLarger): valid IR, never a field.
			no, yes := f.NewBlock(), f.NewBlock()
			f.Branch(b, f.TypedConst(b, Bool, 1, at), yes, no, at)
			f.Println(no, []*Instr{ldm(f, no, U8, a, 100)}, at)
			f.Jump(no, yes, at)
			return yes
		},
		"never stored": func(p *Program, f *Func, b *Block, a *Instr) *Block {
			f.Println(b, []*Instr{ldm(f, b, I64, a, 8)}, at)
			return b
		},
	}
	for name, use := range cases {
		t.Run(name, func(t *testing.T) {
			p, f := scalarFunc(func(p *Program, f *Func) {
				b := f.Entry()
				ok, kept := f.NewMem("ok", 8, 8, at), f.NewMem("kept", 16, 8, at)
				ao, ak := f.Addr(b, ok, at), f.Addr(b, kept, at)
				stm(f, b, ao, 0, f.Const(b, 7, at))
				stm(f, b, ak, 0, f.Const(b, 7, at))
				b = use(p, f, b, ak)
				f.Println(b, []*Instr{ldm(f, b, I64, ao, 0)}, at)
				f.Ret(b, at)
			})
			got := scalarize(t, p, f, 1, "kept")
			if strings.Count(got, "addr m0") == 0 {
				t.Errorf("kept's addr gone\n%s", got)
			}
		})
	}
	for _, n := range []int{MaxScalarFields, MaxScalarFields + 1} {
		p, f := scalarFunc(func(p *Program, f *Func) {
			b := f.Entry()
			a := f.Addr(b, f.NewMem("wide", int64(8*n), 8, at), at)
			for i := range n {
				stm(f, b, a, int64(8*i), f.Const(b, int64(i), at))
			}
			for i := range n {
				f.Println(b, []*Instr{ldm(f, b, I64, a, int64(8*i))}, at)
			}
			f.Ret(b, at)
		})
		if n <= MaxScalarFields {
			scalarize(t, p, f, 1)
		} else {
			scalarize(t, p, f, 0, "wide")
		}
	}
}

// TestScalarizeUnused checks that an object with no access left is
// dropped, and that an ordinary function is refused.
func TestScalarizeUnused(t *testing.T) {
	p, f := scalarFunc(func(p *Program, f *Func) {
		f.NewMem("dead", 24, 8, at)
		f.Addr(f.Entry(), f.NewMem("addronly", 8, 8, at), at)
		f.Ret(f.Entry(), at)
	})
	scalarize(t, p, f, 2)
	f.SSA = false
	if _, err := Scalarize(f); err == nil {
		t.Error("an ordinary function was scalarized")
	}
}

// TestVerifyScalarized checks that the verifier rejects what a faulty
// scalarization could leave: an addr of an object it dropped, and a slot's
// load in a function in SSA form.
func TestVerifyScalarized(t *testing.T) {
	build := func(p *Program, f *Func) {
		b := f.Entry()
		a := f.Addr(b, f.NewMem("s", 8, 8, at), at)
		stm(f, b, a, 0, f.Const(b, 1, at))
		f.Println(b, []*Instr{ldm(f, b, I64, a, 0)}, at)
		f.Ret(b, at)
	}
	p, f := scalarFunc(build)
	dropped := f.Mems[0]
	scalarize(t, p, f, 1)
	b := f.Entry()
	b.Instrs = append([]*Instr{{Op: Addr, Type: Ptr, Mem: dropped, ID: 99, Pos: at}}, b.Instrs...)
	if errs := Verify(p); len(errs) == 0 || !strings.Contains(errs[0].Error(), "addr operand is not a memory object") {
		t.Errorf("dangling addr: %v", errs)
	}
	p, f = scalarFunc(build)
	s := f.NewSlot("s.0", I64, at)
	b = f.Entry()
	b.Instrs = append([]*Instr{{Op: Load, Type: I64, Slot: s, ID: 99, Pos: at}}, b.Instrs...)
	if errs := Verify(p); len(errs) == 0 || !strings.Contains(fmt.Sprint(errs), "in a function in SSA form") {
		t.Errorf("slot left: %v", errs)
	}
}
