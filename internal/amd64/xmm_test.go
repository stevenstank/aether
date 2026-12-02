package amd64

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
)

// xmmFunc returns a program whose f takes p0, an int, and computes ni ints
// and nf float64s from it, all live at once, then sums them, the floats
// converted, into an int result. With call, f also calls g(p0) once they
// are all defined and adds its result, so every value is live across it.
func xmmFunc(ni, nf int, call bool) (*ir.Program, *ir.Func) {
	p, f := raFunc(1)
	var g *ir.Func
	if call {
		g = splitHelper(p)
	}
	b := f.Entry()
	x := f.Param(b, 0, p1)
	xf := f.Convert(b, ir.IToF, ir.F64, x, p1)
	var is, fs []*ir.Instr
	for i := range ni {
		is = append(is, f.Binary(b, ir.Mul, x, f.Const(b, int64(i+2), p1), p1))
	}
	for i := range nf {
		fs = append(fs, f.Float(b, ir.FMul, p1, xf, f.FloatConst(b, ir.F64, 0.5+float64(i), p1)))
	}
	sum := f.Const(b, 0, p1)
	if call {
		sum = f.Call(b, g, []*ir.Instr{x}, p1)
	}
	for _, v := range is {
		sum = f.Binary(b, ir.Add, sum, v, p1)
	}
	fsum := f.FloatConst(b, ir.F64, 0, p1)
	for _, v := range fs {
		fsum = f.Float(b, ir.FAdd, p1, fsum, v)
	}
	f.Ret(b, p1, f.Binary(b, ir.Add, sum, f.Convert(b, ir.FToI, ir.I64, fsum, p1), p1))
	return p, f
}

// TestAllocateFloatRegs checks the vector class (D-065): F64 values take
// xmmRegs and nothing else does; each class has its own registers, so p0
// and 10 ints (11) and its conversion and 12 float64s (13) live at once
// need no spill, while one class of 11 would spill; and with 16 float64s,
// 17 F64 values are live where the last constant is defined (15 products,
// the conversion of p0, and the constant: float constants are no
// immediates), so exactly 3 of the products spill.
func TestAllocateFloatRegs(t *testing.T) {
	_, f := xmmFunc(10, 12, false)
	regs, err := allocateClasses(f, nil, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkAllocation(f, regs); err != nil {
		t.Fatal(err)
	}
	spilled := 0
	for _, b := range f.Blocks {
		for _, v := range b.Instrs {
			if v.ID < 0 || v.Op == ir.Const && v.Type != ir.F64 {
				continue
			}
			r, ok := regs[v]
			switch {
			case !ok:
				spilled++
			case (r >= len(allocRegs)) != (v.Type == ir.F64):
				t.Errorf("v%d, of type %s, is in %s", v.ID, v.Type, regName(r))
			}
		}
	}
	if spilled > 0 {
		t.Errorf("%d values spilled with a register class each\n%s", spilled, describe(f, regs))
	}
	if plain, err := allocateExcept(f, nil, true); err != nil || len(plain) >= len(regs) {
		t.Errorf("one class: %d registers, %v; two classes: %d", len(plain), err, len(regs))
	}

	_, f = xmmFunc(0, 16, false)
	regs, err = allocateClasses(f, nil, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkAllocation(f, regs); err != nil {
		t.Fatal(err)
	}
	inXMMRegs := 0
	for v, r := range regs {
		if v.Type == ir.F64 && r >= len(allocRegs) {
			inXMMRegs++
		}
	}
	if spilled := 0; true {
		for _, v := range f.Blocks[0].Instrs {
			if v.Op == ir.FMul {
				if _, ok := regs[v]; !ok {
					spilled++
				}
			}
		}
		if spilled != 3 {
			t.Errorf("%d of 16 live float64s spilled, want 3\n%s", spilled, describe(f, regs))
		}
	}
}

// TestCheckAllocationClasses checks that checkAllocation rejects a vector
// register for a value that is not an F64: an int, or an F32, whose
// canonical form a vector register would not keep.
func TestCheckAllocationClasses(t *testing.T) {
	_, f := xmmFunc(2, 2, false)
	regs, err := allocateClasses(f, nil, true, true)
	if err != nil {
		t.Fatal(err)
	}
	for v := range regs {
		if v.Type == ir.F64 {
			continue
		}
		r := regs[v]
		regs[v] = len(allocRegs)
		if err := checkAllocation(f, regs); err == nil || !strings.Contains(err.Error(), "is in %xmm2") {
			t.Errorf("v%d, of type %s, in %%xmm2: %v", v.ID, v.Type, err)
		}
		regs[v] = r
	}
	p := &ir.Program{}
	g := p.NewFunc("main", "p.go", p1)
	g.SSA = true
	b := g.Entry()
	c := g.FloatConst(b, ir.F32, 1.5, p1)
	g.Println(b, []*ir.Instr{g.Convert(b, ir.FToF, ir.F64, c, p1)}, p1)
	g.Ret(b, p1)
	if err := checkAllocation(g, map[*ir.Instr]int{c: len(allocRegs)}); err == nil || !strings.Contains(err.Error(), "f32") {
		t.Errorf("an F32 in %%xmm2: %v", err)
	}
}

// TestNativeFloatRegs runs xmmFunc's functions natively with aether build's
// options, FloatRegs among them, against the interpreter: with more
// float64s live than vector registers, and with every value live across a
// call (split, D-064).
func TestNativeFloatRegs(t *testing.T) {
	for _, c := range []struct {
		ni, nf int
		call   bool
	}{{10, 12, false}, {0, 16, false}, {5, 16, true}} {
		p, f := xmmFunc(c.ni, c.nf, c.call)
		splitMain(p, f, [][]int64{{3}, {-7}, {1 << 20}})
		if errs := ir.Verify(p); len(errs) > 0 {
			t.Fatal(errs)
		}
		var want bytes.Buffer
		if code, err := interp.Run(p, &want); err != nil || code != 0 {
			t.Fatalf("interpreter: exit %d, %v", code, err)
		}
		asm, err := EmitWith(p, splitOptions)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(blockCode(t, asm, 1, 0), "%xmm2") {
			t.Errorf("%+v: f keeps no float64 in a vector register", c)
		}
		if out, code := execute(t, link(t, t.TempDir(), withRuntime(asm)), nil); code != 0 || out != want.String() {
			t.Errorf("%+v: native exit %d, output differs from the interpreter's:\n%s", c, code, diffLine(out, want.String()))
		}
	}
}
