package opt

import (
	"slices"
	"testing"

	"github.com/stevenstank/aether/internal/ir"
)

var inlAt = ir.Pos{Line: 1, Col: 1}

// leafFunc adds an SSA function name(x) i64 returning x plus n additions:
// its cost is n.
func leafFunc(p *ir.Program, name string, n int) *ir.Func {
	g := p.NewFunc(name, "p.go", inlAt)
	g.Params, g.Results, g.SSA = []ir.Type{ir.I64}, []ir.Type{ir.I64}, true
	b := g.Entry()
	x := g.Param(b, 0, inlAt)
	for range n {
		x = g.Binary(b, ir.Add, x, g.Const(b, 1, inlAt), inlAt)
	}
	g.Ret(b, inlAt, x)
	return g
}

// callerFunc adds an SSA function name(x) i64 that calls each of callees
// in turn on x, and returns the last result.
func callerFunc(p *ir.Program, name string, callees ...*ir.Func) *ir.Func {
	f := p.NewFunc(name, "p.go", inlAt)
	f.Params, f.Results, f.SSA = []ir.Type{ir.I64}, []ir.Type{ir.I64}, true
	b := f.Entry()
	x := f.Param(b, 0, inlAt)
	for _, g := range callees {
		x = f.Call(b, g, []*ir.Instr{x}, inlAt)
	}
	f.Ret(b, inlAt, x)
	return f
}

// callees returns the names of the functions f calls directly, in order.
func callees(f *ir.Func) []string {
	var names []string
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.Call {
				names = append(names, in.Callee.Name)
			}
		}
	}
	return names
}

// TestCallSCCs checks the components and their order: callees first, a
// cycle as one component, in program order.
func TestCallSCCs(t *testing.T) {
	p := &ir.Program{}
	leaf := leafFunc(p, "leaf", 1)
	a := callerFunc(p, "a", leaf)
	b := callerFunc(p, "b", a)
	a.Blocks[0].Instrs = slices.Insert(a.Blocks[0].Instrs, 1, &ir.Instr{Op: ir.Call, Type: ir.I64, Callee: b, Args: []*ir.Instr{a.Blocks[0].Instrs[0]}, ID: 99, Pos: inlAt})
	self := callerFunc(p, "self")
	self.Blocks[0].Instrs = slices.Insert(self.Blocks[0].Instrs, 1, &ir.Instr{Op: ir.Call, Type: ir.I64, Callee: self, Args: []*ir.Instr{self.Blocks[0].Instrs[0]}, ID: 99, Pos: inlAt})
	callerFunc(p, "top", b, self)
	var got [][]string
	for _, scc := range callSCCs(p) {
		var names []string
		for _, f := range scc {
			names = append(names, f.Name)
		}
		got = append(got, names)
	}
	want := [][]string{{"leaf"}, {"a", "b"}, {"self"}, {"top"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestInlinePolicy checks which calls Inline inlines outside loops: not a
// call of a recursive function, nor of a callee over the cost, nor one that never
// returns, nor an indirect call; a callee with its own calls inlined
// first, so that a chain inlines completely.
func TestInlinePolicy(t *testing.T) {
	p := &ir.Program{}
	small := leafFunc(p, "small", 3)
	big := leafFunc(p, "big", InlineColdCost+1)
	edge := leafFunc(p, "edge", InlineColdCost)
	mid := callerFunc(p, "mid", small, small)
	self := callerFunc(p, "self", small)
	self.Blocks[0].Instrs = slices.Insert(self.Blocks[0].Instrs, 1, &ir.Instr{Op: ir.Call, Type: ir.I64, Callee: self, Args: []*ir.Instr{self.Blocks[0].Instrs[0]}, ID: 99, Pos: inlAt})
	noret := p.NewFunc("noret", "p.go", inlAt)
	noret.Params, noret.Results, noret.SSA = []ir.Type{ir.I64}, []ir.Type{ir.I64}, true
	noret.Panic(noret.Entry(), ir.PanicNil, inlAt)
	main := callerFunc(p, "top", mid, big, edge, self, noret)
	b := main.Entry()
	code := main.FuncAddr(b, small, inlAt)
	ind := main.CallInd(b, &ir.Sig{Params: []ir.Type{ir.I64}, Results: []ir.Type{ir.I64}}, code, []*ir.Instr{b.Instrs[0]}, inlAt)
	b.Instrs = append(b.Instrs[:len(b.Instrs)-3], b.Instrs[len(b.Instrs)-2], ind, b.Instrs[len(b.Instrs)-3])
	if errs := ir.VerifyFuncs(p, p.Funcs); len(errs) > 0 {
		t.Fatalf("fixture: %v\n%s", errs, p)
	}
	n, err := Inline(p)
	if err != nil {
		t.Fatal(err)
	}
	if errs := ir.VerifyFuncs(p, p.Funcs); len(errs) > 0 {
		t.Fatalf("after inlining: %v\n%s", errs, p)
	}
	if got, want := callees(main), []string{"big", "self", "noret"}; !slices.Equal(got, want) {
		t.Errorf("top calls %v, want %v\n%s", got, want, p)
	}
	if got := callees(self); !slices.Equal(got, []string{"self"}) {
		t.Errorf("self calls %v, want [self]", got)
	}
	if !slices.ContainsFunc(main.Entry().Instrs, func(in *ir.Instr) bool { return in.Op == ir.CallInd }) {
		t.Error("indirect call gone")
	}
	// mid's two calls, then mid's and edge's bodies into main, and small
	// into self.
	if n != 5 {
		t.Errorf("%d calls inlined, want 5", n)
	}
}

// TestInlineValueLimit checks that a caller stops gaining calls at
// InlineMaxValues, and a recursive one bodies with memory objects at
// InlineMemBytes.
func TestInlineValueLimit(t *testing.T) {
	p := &ir.Program{}
	g := leafFunc(p, "g", 20) // 41 values
	gs := make([]*ir.Func, 100)
	for i := range gs {
		gs[i] = g
	}
	f := callerFunc(p, "top", gs...)
	if _, err := Inline(p); err != nil {
		t.Fatal(err)
	}
	vals := 0
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Type != ir.NoType {
				vals++
			}
		}
	}
	left := len(callees(f))
	if left == 0 || left == 100 {
		t.Errorf("%d calls left of 100", left)
	}
	if vals > InlineMaxValues+left {
		t.Errorf("%d values, over %d", vals, InlineMaxValues)
	}

	p = &ir.Program{}
	m := leafFunc(p, "m", 1)
	m.NewMem("tmp", InlineMemBytes/2, 8, inlAt)
	rec := callerFunc(p, "rec", m, m, m)
	rec.Blocks[0].Instrs = slices.Insert(rec.Blocks[0].Instrs, 1, &ir.Instr{Op: ir.Call, Type: ir.I64, Callee: rec, Args: []*ir.Instr{rec.Blocks[0].Instrs[0]}, ID: 99, Pos: inlAt})
	if _, err := Inline(p); err != nil {
		t.Fatal(err)
	}
	if got := callees(rec); !slices.Equal(got, []string{"rec", "m"}) {
		t.Errorf("rec calls %v, want [rec m]", got)
	}
}

// TestInlineHot checks that a call in a loop gets InlineCost, and one
// after it InlineColdCost, and inCycle on a loop with a self-loop inside.
func TestInlineHot(t *testing.T) {
	p := &ir.Program{}
	edge := leafFunc(p, "edge", InlineCost)
	over := leafFunc(p, "over", InlineCost+1)
	f := p.NewFunc("top", "p.go", inlAt)
	f.Params, f.Results, f.SSA = []ir.Type{ir.I64}, []ir.Type{ir.I64}, true
	b0, head, body, spin, exit := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock(), f.NewBlock()
	x := f.Param(b0, 0, inlAt)
	f.Jump(b0, head, inlAt)
	i := f.Phi(head, ir.I64, inlAt)
	f.Branch(head, f.Compare(head, ir.Lt, i, x, inlAt), body, exit, inlAt)
	y := f.Call(body, edge, []*ir.Instr{i}, inlAt)
	z := f.Call(body, over, []*ir.Instr{y}, inlAt)
	f.Jump(body, spin, inlAt)
	f.Branch(spin, f.Compare(spin, ir.Lt, z, x, inlAt), spin, head, inlAt)
	i.AddIncoming(ir.Edge{From: b0}, x)
	i.AddIncoming(ir.Edge{From: spin, Index: 1}, z)
	f.Ret(exit, inlAt, f.Call(exit, edge, []*ir.Instr{x}, inlAt))
	if errs := ir.VerifyFuncs(p, p.Funcs); len(errs) > 0 {
		t.Fatalf("fixture: %v\n%s", errs, p)
	}
	if got, want := inCycle(f), []bool{false, true, true, true, false}; !slices.Equal(got, want) {
		t.Errorf("inCycle = %v, want %v", got, want)
	}
	if _, err := Inline(p); err != nil {
		t.Fatal(err)
	}
	if errs := ir.VerifyFuncs(p, p.Funcs); len(errs) > 0 {
		t.Fatalf("after inlining: %v\n%s", errs, p)
	}
	if got, want := callees(f), []string{"over", "edge"}; !slices.Equal(got, want) {
		t.Errorf("top calls %v, want %v\n%s", got, want, p)
	}
}
