package ir

import (
	"strings"
	"testing"
)

// inlineFixture builds a program whose main calls callee, which build
// fills, and returns main and the call's block and index.
func inlineFixture(t *testing.T, params, results []Type, callee func(g *Func), caller func(f *Func, g *Func) (*Block, int)) (*Program, *Func) {
	t.Helper()
	p := &Program{}
	g := p.NewFunc("g", "p.go", at)
	g.Params, g.Results, g.SSA = params, results, true
	callee(g)
	f := p.NewFunc("main", "p.go", at)
	f.SSA = true
	b, k := caller(f, g)
	if errs := Verify(p); len(errs) > 0 {
		t.Fatalf("fixture does not verify: %v\n%s", errs, p)
	}
	if err := Inline(f, b, k); err != nil {
		t.Fatal(err)
	}
	if errs := Verify(p); len(errs) > 0 {
		t.Fatalf("inlined program does not verify: %v\n%s", errs, p)
	}
	return p, f
}

// mainText returns main's printed form.
func mainText(f *Func) string {
	var b strings.Builder
	f.write(&b)
	return b.String()
}

// TestInlineSingleBlock checks that a single-block callee is spliced into
// the caller's block, its param replaced by the arg, its memory object
// made the caller's, and its result replacing the call's uses.
func TestInlineSingleBlock(t *testing.T) {
	_, f := inlineFixture(t, []Type{I64}, []Type{I64}, func(g *Func) {
		m := g.NewMem("tmp", 8, 8, at)
		b := g.Entry()
		x := g.Param(b, 0, at)
		a := g.Addr(b, m, at)
		g.StM(b, a, g.Const(b, 0, at), g.Binary(b, Mul, x, x, at), at)
		g.Ret(b, at, g.LdM(b, I64, a, g.Const(b, 0, at), at))
	}, func(f, g *Func) (*Block, int) {
		f.NewMem("own", 16, 8, at)
		b := f.Entry()
		c := f.Call(b, g, []*Instr{f.Const(b, 7, at)}, at)
		f.Println(b, []*Instr{c}, at)
		f.Ret(b, at)
		return b, 1
	})
	want := `func main ssa @p.go:6:2
  mem m0 own 16 align 8 @6:2
  mem m1 tmp 8 align 8 @6:2
b0:
  v0 = const 7 @6:2
  v2 = addr m1 @6:2
  v3 = const 0 @6:2
  v4 = mul v0, v0 @6:2
  stm v2, v3, v4 @6:2
  v5 = const 0 @6:2
  v6 = ldm i64, v2, v5 @6:2
  println v6 @6:2
  ret @6:2
`
	if got := mainText(f); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestInlineJoin checks a callee with two returns and two results, called
// for a tuple in a loop: the returns join in a new block with a phi per
// result, the Extracts go, and the loop header's phi now takes its back
// edge from the block holding the rest of the caller's block.
func TestInlineJoin(t *testing.T) {
	p, f := inlineFixture(t, []Type{I64}, []Type{I64, I64}, func(g *Func) {
		b0, b1, b2 := g.Entry(), g.NewBlock(), g.NewBlock()
		x := g.Param(b0, 0, at)
		g.Branch(b0, g.Compare(b0, Lt, x, g.Const(b0, 0, at), at), b1, b2, at)
		g.Ret(b1, at, g.Neg(b1, x, at), g.Const(b1, -1, at))
		g.Ret(b2, at, x, g.Const(b2, 1, at))
	}, func(f, g *Func) (*Block, int) {
		b0, head, body, exit := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
		start := f.Const(b0, -3, at)
		f.Jump(b0, head, at)
		i := f.Phi(head, I64, at)
		f.Branch(head, f.Compare(head, Lt, i, f.Const(head, 3, at), at), body, exit, at)
		c := f.Call(body, g, []*Instr{i}, at)
		abs, sign := f.Extract(body, c, 0, at), f.Extract(body, c, 1, at)
		f.Println(body, []*Instr{abs, sign}, at)
		next := f.Binary(body, Add, i, f.Const(body, 1, at), at)
		f.Jump(body, head, at)
		i.AddIncoming(Edge{b0, 0}, start)
		i.AddIncoming(Edge{body, 0}, next)
		f.Ret(exit, at)
		return body, 0
	})
	text := mainText(f)
	for _, want := range []string{
		"v1 = phi i64, b0.0: v0, b5.0: v8", // the back edge leaves the join
		"b3:\n  v11 = neg v1",              // the callee's returns, after the call's block
		"b4:\n  v13 = const 1",
		"b5:\n  v14 = phi i64, b3.0: v11, b4.0: v1 @6:2\n  v15 = phi i64, b3.0: v12, b4.0: v13", // the join
		"println v14, v15",
		"branch v3, b2, b6", // the loop's exit follows the copy
	} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "extract") || strings.Contains(text, "call") {
		t.Errorf("call or extract left:\n%s", text)
	}
	if len(p.Funcs) != 2 {
		t.Errorf("callee removed")
	}
}

// TestInlineLoopCallee checks a callee whose entry branches into a loop:
// the loop's phis take their entry edge from the caller's block, and the
// single return continues with the rest of the caller's block.
func TestInlineLoopCallee(t *testing.T) {
	_, f := inlineFixture(t, []Type{I64}, []Type{I64}, func(g *Func) {
		b0, head, body, exit := g.Entry(), g.NewBlock(), g.NewBlock(), g.NewBlock()
		n := g.Param(b0, 0, at)
		zero := g.Const(b0, 0, at)
		g.Jump(b0, head, at)
		i := g.Phi(head, I64, at)
		g.Branch(head, g.Compare(head, Lt, i, n, at), body, exit, at)
		next := g.Binary(body, Add, i, g.Const(body, 1, at), at)
		g.Jump(body, head, at)
		i.AddIncoming(Edge{b0, 0}, zero)
		i.AddIncoming(Edge{body, 0}, next)
		g.Ret(exit, at, i)
	}, func(f, g *Func) (*Block, int) {
		b := f.Entry()
		c := f.Call(b, g, []*Instr{f.Const(b, 5, at)}, at)
		f.Println(b, []*Instr{c}, at)
		f.Ret(b, at)
		return b, 1
	})
	text := mainText(f)
	for _, want := range []string{"phi i64, b0.0: v", "b3:\n  println v", "jump b1"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in:\n%s", want, text)
		}
	}
	if len(f.Blocks) != 4 {
		t.Errorf("%d blocks, want 4:\n%s", len(f.Blocks), text)
	}
}

// TestInlineErrors checks the calls Inline refuses.
func TestInlineErrors(t *testing.T) {
	p := &Program{}
	g := p.NewFunc("g", "p.go", at)
	g.SSA = true
	g.Panic(g.Entry(), PanicNil, at)
	f := p.NewFunc("main", "p.go", at)
	f.SSA = true
	b := f.Entry()
	f.Call(b, g, nil, at)
	f.Call(b, f, nil, at)
	f.Ret(b, at)
	for k, want := range []string{"never returns", "cannot inline main", "is not a call"} {
		if err := Inline(f, b, k); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("instruction %d: got %v, want %q", k, err, want)
		}
	}
}
