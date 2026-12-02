package ir

import (
	"strings"
	"testing"
)

// copySample builds an SSA function with copies of an f64, a ptr, and an i64,
// one of them read by a φ, around a diamond.
func copySample() (*Program, *Func) {
	p := &Program{}
	f := p.NewFunc("main", "p.go", Pos{1, 1})
	f.SSA = true
	b0, b1, b2 := f.Entry(), f.NewBlock(), f.NewBlock()
	x := f.FloatConst(b0, F64, 1.5, Pos{1, 1})
	n := f.Const(b0, 7, Pos{1, 1})
	q := f.Alloc(b0, f.Const(b0, 8, Pos{1, 1}), Pos{1, 1})
	cx, cn, cq := f.NewCopy(x, Pos{1, 1}), f.NewCopy(n, Pos{1, 1}), f.NewCopy(q, Pos{1, 1})
	b0.Instrs = append(b0.Instrs, cx, cn, cq)
	f.Branch(b0, f.Compare(b0, Lt, cn, n, Pos{1, 1}), b1, b2, Pos{1, 1})
	f.Jump(b1, b2, Pos{1, 1})
	phi := f.Phi(b2, I64, Pos{1, 1})
	phi.AddIncoming(Edge{From: b0, Index: 1}, n)
	phi.AddIncoming(Edge{From: b1}, f.NewCopy(cn, Pos{1, 1}))
	b1.Instrs = append([]*Instr{phi.Args[1]}, b1.Instrs...)
	f.StM(b2, cq, f.Const(b2, 0, Pos{1, 1}), phi, Pos{1, 1})
	f.Println(b2, []*Instr{cx, phi, f.LdM(b2, I64, q, f.Const(b2, 0, Pos{1, 1}), Pos{1, 1})}, Pos{1, 1})
	f.Ret(b2, Pos{1, 1})
	return p, f
}

// TestCopy checks that copies of every kind of value verify and print, and
// that malformed ones are rejected. The interpreter runs copies in the
// backend's tests of the split (TestSplitCalls, TestSplitSuite).
func TestCopy(t *testing.T) {
	p, f := copySample()
	if errs := Verify(p); len(errs) != 0 {
		t.Fatalf("valid program rejected: %v\n%s", errs, p)
	}
	for _, want := range []string{"v4 = copy v0 @1:1", "v5 = copy v1 @1:1", "v6 = copy v3 @1:1", "v9 = copy v5 @1:1"} {
		if !strings.Contains(p.String(), want) {
			t.Errorf("no %q in:\n%s", want, p)
		}
	}
	if c := f.Blocks[0].Instrs[4]; c.Type != F64 || c.Op != Copy {
		t.Errorf("%s has type %s", c, c.Type)
	}
	in := func(p *Program, b, i int) *Instr { return p.Funcs[0].Blocks[b].Instrs[i] }
	tests := []struct {
		name   string
		break_ func(p *Program)
		want   string
	}{
		{"result type", func(p *Program) { in(p, 0, 4).Type = I64 }, "instr 4 (v4 = copy v0): operand v0 has type f64, want i64"},
		{"no operand", func(p *Program) { in(p, 0, 5).Args = nil }, "copy has 0 operands, want 1"},
		{"copy of a tuple", func(p *Program) { in(p, 0, 5).Type = Tuple }, "copy has invalid type tuple"},
		{"no value", func(p *Program) { in(p, 0, 5).Type, in(p, 0, 5).ID = NoType, -1 }, "copy has invalid type none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := copySample()
			tt.break_(p)
			errs := Verify(p)
			for _, err := range errs {
				if strings.Contains(err.Error(), tt.want) {
					return
				}
			}
			t.Errorf("want an error containing %q, got %v", tt.want, errs)
		})
	}
}

// TestClone checks that a clone prints as the original, verifies in its
// place, and shares no block or instruction with it: changing the clone
// leaves the original as it was, and a new value numbered in the clone
// continues the original's numbering.
func TestClone(t *testing.T) {
	p, f := copySample()
	before := p.String()
	g := f.Clone()
	p.Funcs[0] = g
	if p.String() != before {
		t.Fatalf("the clone prints differently:\n%s\nwant:\n%s", p, before)
	}
	if errs := Verify(p); len(errs) != 0 {
		t.Fatalf("the clone does not verify: %v", errs)
	}
	for i, b := range g.Blocks {
		if b == f.Blocks[i] {
			t.Fatalf("b%d is shared", i)
		}
		for j, in := range b.Instrs {
			if in == f.Blocks[i].Instrs[j] {
				t.Fatalf("b%d instr %d is shared", i, j)
			}
			for _, a := range in.Args {
				if a == f.Blocks[0].Instrs[0] || a == f.Blocks[0].Instrs[1] {
					t.Fatalf("%s reads the original's v%d", in, a.ID)
				}
			}
			for _, tg := range in.Targets {
				if tg != g.Blocks[tg.ID] {
					t.Fatalf("%s targets the original's b%d", in, tg.ID)
				}
			}
			for _, e := range in.Edges {
				if e.From != g.Blocks[e.From.ID] {
					t.Fatalf("%s has an edge from the original's b%d", in, e.From.ID)
				}
			}
		}
	}
	// Change the clone everywhere: the original is unchanged.
	c := g.NewCopy(g.Blocks[0].Instrs[0], Pos{1, 1})
	g.Blocks[0].Instrs = append([]*Instr{g.Blocks[0].Instrs[0], c}, g.Blocks[0].Instrs[1:]...)
	g.Blocks[2].Instrs[0].Args[0] = g.Blocks[0].Instrs[2]
	g.Blocks[0].Instrs[len(g.Blocks[0].Instrs)-1].Targets[0] = g.Blocks[2]
	p.Funcs[0] = f
	if p.String() != before {
		t.Errorf("changing the clone changed the original:\n%s", p)
	}
	if want := f.NewCopy(f.Blocks[0].Instrs[0], Pos{1, 1}).ID; c.ID != want {
		t.Errorf("the clone's next value is v%d, the original's v%d", c.ID, want)
	}
}
