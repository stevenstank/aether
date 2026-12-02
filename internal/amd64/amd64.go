// Package amd64 is Aether's Linux x86-64 backend (D-007). It turns
// verified IR into GNU assembly in AT&T syntax and supplies the runtime
// sources the program is linked with.
//
// The Phase 3 backend is deliberately naive. Every slot and every IR value
// lives in its own 8-byte stack slot in an rbp-based frame; each instruction
// loads its operands into %rax, computes, and stores the result. There is no
// optimization, so every IR instruction maps to a fixed instruction sequence
// (docs/ARCHITECTURE.md §7).
//
// A function in SSA form (D-025) is translated the same way. A phi has a
// cell like any value and emits no code: each edge into its block copies
// the phi's operand for that edge into the phi's cell, as one parallel
// copy for all of the block's phis (edgeCopies).
//
// EmitWith can also keep values of SSA functions in registers instead of
// cells (experiment RA-0, D-026; regalloc.go), as aether build asks it to
// (D-027), use immediates and fused branches (select.go, D-029), and pass
// arguments and a result in registers (ABI-R1, abir1.go, D-031). Emit does none
// of these.
//
// The package sees only IR: it imports no go/* package.
package amd64

import (
	"bytes"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/stevenstank/aether/internal/ir"
)

// Runtime helper symbols (docs/ARCHITECTURE.md §Runtime integration
// boundary). They take their argument, if any, in %rdi, return nothing,
// require %rsp to be 16-byte aligned at the call, and preserve %rbx, %rbp,
// and %r12-%r15.
const (
	symPrintInt   = "aether.printint"
	symPrintUint  = "aether.printuint"
	symPrintBool  = "aether.printbool"
	symPrintSpace = "aether.printsp"
	symPrintF64   = "aether.printfloat64"
	symPrintF32   = "aether.printfloat32"
	// symPrintStr takes its string's address in %rdi and length in %rsi.
	symPrintStr = "aether.printstr"
	symPrintNL  = "aether.printnl"
)

// panicSyms are the runtime's panic helpers, by run-time error (D-023):
// each writes its message and exits with status 2, and never returns.
// PanicIndex's helper takes the index in %rdi and the length in %rsi; its
// signed index form is symPanicIndex. The slice bounds errors share
// symPanicBounds (D-036).
var panicSyms = [...]string{ir.PanicDivide: "aether.panicdivide", ir.PanicShift: "aether.panicshift", ir.PanicIndex: "aether.panicindexu",
	ir.PanicNil: "aether.panicnil", ir.PanicMakeLen: "aether.panicmakelen", ir.PanicMakeCap: "aether.panicmakecap",
	ir.PanicGrowLen: "aether.panicgrowlen", ir.PanicMsg: "aether.panicmsg", ir.PanicFatal: "aether.panicfatal",
	ir.PanicExit: "aether.panicexit"}

// symPanicBounds takes a slice bounds error's x in %rdi, its y in %rsi, and
// in %edx the error's number from ir.PanicSliceAlen times 2, plus 1 if x is
// signed (D-036).
const symPanicBounds = "aether.panicbounds"

// symMemmove moves %rdx bytes from %rsi to %rdi, allowing overlap (D-036).
const symMemmove = "aether.memmove"

// symAlloc is the heap allocator (D-010, D-035): the size in %rdi, the
// address returned in %rax, under the helper interface otherwise.
const symAlloc = "aether.alloc"

// symAllocNoScan is symAlloc for an object that holds no pointer, whose
// words the collector does not scan (D-047).
const symAllocNoScan = "aether.allocnoscan"

// The goroutine primitives (D-048), under the helper interface:
// aether.gonew takes the code address of the goroutine's function in %rdi
// and returns its handle in %rax; aether.goswitch and aether.goexit take
// the handle to resume in %rdi, and aether.goexit never returns.
const (
	symGoNew    = "aether.gonew"
	symGoSwitch = "aether.goswitch"
	symGoExit   = "aether.goexit"
)

const symPanicIndex = "aether.panicindex"

// A Preempt tests the byte symPreemptReq and, if it is set, calls
// symPreempt, which preserves every general register (D-059, preempt.s).
const (
	symPreemptReq = "aether.preemptreq"
	symPreempt    = "aether.preempt"
)

// A Preempt that begins a function is made by the prologue's stack check
// (D-060): it compares the frame against symStackGuard, which is the stack
// limit, or, while a preemption is requested, above every stack, so that
// the check fails. The failure calls symPreemptEntry, which tells the two
// apart, and then runs the prologue again.
const (
	symStackGuard   = "aether.stackguard"
	symPreemptEntry = "aether.preemptentry"
)

// entryPreempt reports whether f's Preempt at entry is the prologue's: the
// first instruction of an entry block no edge returns to.
func entryPreempt(f *ir.Func) bool {
	entry := f.Entry()
	if len(entry.Instrs) == 0 || entry.Instrs[0].Op != ir.Preempt {
		return false
	}
	for _, b := range f.Blocks {
		if slices.Contains(ir.Succs(b), entry) {
			return false
		}
	}
	return true
}

// symSys are the system calls of ir.Sys (D-049, increment 11.6), under the
// helper interface: their args in %rdi, %rsi, and %rdx, their value in
// %rax. SysCall's seven args do not fit: they go through the outgoing area,
// as a call's do (D-051).
var symSys = [...]string{ir.SysExit: "aether.exit", ir.SysWrite: "aether.syswrite", ir.SysArgc: "aether.argc",
	ir.SysArgPtr: "aether.argptr", ir.SysArgLen: "aether.arglen", ir.SysGC: "aether.gc", ir.SysRead: "aether.sysread",
	ir.SysCall: "aether.syscall6", ir.SysEnvc: "aether.envc", ir.SysEnvPtr: "aether.envptr", ir.SysEnvLen: "aether.envlen",
	ir.SysCPUFMA: "aether.cpufma", ir.SysRand: "aether.rand", ir.SysSpecials: "aether.setspecials", ir.SysTicks: "aether.cputicks",
	ir.SysPreempt: "aether.preemptstart"}

// sysOutgoing is the outgoing area a Sys needs: SysCall's args.
func sysOutgoing(in *ir.Instr) int {
	if in.Op == ir.Sys && in.Index == ir.SysCall {
		return len(in.Args)
	}
	return 0
}

// strSym is the local symbol of the program's string i, in .rodata.
func strSym(i int) string { return fmt.Sprintf(".Lstr.%d", i) }

// symMainStack is the read-only 8-byte datum through which the program tells
// the runtime how many bytes of stack main.main or main.init, whichever
// needs more, uses below _start's call: the return address, the saved %rbp,
// and the frame. _start maps a stack that large, plus what the runtime
// helpers need (D-022).
const symMainStack = "aether.mainstack"

// maxFrame bounds a frame so that its size and every rbp-relative offset fit
// a signed 32-bit displacement with room to spare.
const maxFrame = 1 << 30

// symStackLimit is the runtime's 8-byte stack limit L, and
// symStackOverflow the handler a failed prologue check jumps to (D-009,
// D-011).
const (
	symStackLimit    = "aether.stacklimit"
	symStackOverflow = "aether.stackoverflow"
)

// Frame is the stack layout of one function under ABI-S0 (D-011). Above the
// saved %rbp are the return address and the caller's outgoing area, which
// holds this function's arguments and results. Below it, the slots come
// first, then the values, then this function's own outgoing area:
//
//	16+8*i(%rbp)             argument i, then result j at i = P+j
//	 0(%rbp)                 saved %rbp
//	-8(%rbp) .. -8*S(%rbp)   slot s0 .. s(S-1)
//	-8*(S+1)(%rbp) ..        value cell 0 .. V-1
//	Mem[m](%rbp)             local memory object m (D-034), MemBytes in all
//	 8*k(%rsp)               outgoing word k, k < Out
//
// The memory objects follow the cells in ID order, each at the highest
// offset below the previous one that is a multiple of its alignment; %rbp is
// 16-byte aligned, so each object's address is aligned too. MemBytes, the
// bytes from the last cell down to the last object, is a multiple of 8.
// Size is 8*(S+V+Out) + MemBytes rounded up to a multiple of 16. On entry %rsp is 8
// mod 16 (the caller's call pushed the return address onto an aligned
// stack); the push of %rbp makes it 0 mod 16, and subtracting Size keeps it
// so, which is the alignment every call requires. The prologue checks the
// whole frame against the runtime's stack limit before writing to it.
type Frame struct {
	Slots, Values, Out int
	Mem                []int // the %rbp-relative offset of each local memory object
	MemBytes           int
	Size               int
}

// NewFrame lays out a frame for the given number of slots, values, and
// outgoing words. It fails, rather than emit invalid assembly, if the frame
// would be larger than maxFrame.
func NewFrame(slots, values, out int) (Frame, error) {
	return newFrame(slots, values, out, nil)
}

// newFrame is NewFrame with the function's local memory objects.
func newFrame(slots, values, out int, mems []*ir.Mem) (Frame, error) {
	if slots < 0 || values < 0 || out < 0 || slots > maxFrame/8 || values > maxFrame/8-slots || out > maxFrame/8-slots-values {
		return Frame{}, fmt.Errorf("frame of %d slots, %d values, and %d outgoing words exceeds %d bytes", slots, values, out, maxFrame)
	}
	// below is the bytes from %rbp down to the lowest byte laid out so far.
	below := 8 * (slots + values)
	var offsets []int
	for _, m := range mems {
		// Verify bounds each object by ir.MaxMemSize, so the sum cannot
		// overflow before it is checked.
		below += int(m.Size)
		below = (below + int(m.Align) - 1) &^ (int(m.Align) - 1)
		if below > maxFrame {
			return Frame{}, fmt.Errorf("frame with memory object %s exceeds %d bytes", m.Name, maxFrame)
		}
		offsets = append(offsets, -below)
	}
	below = (below + 7) &^ 7
	memBytes := below - 8*(slots+values)
	size := below + 8*out
	size = (size + 15) &^ 15
	if size > maxFrame {
		return Frame{}, fmt.Errorf("frame of %d bytes exceeds %d bytes", size, maxFrame)
	}
	return Frame{Slots: slots, Values: values, Out: out, Mem: offsets, MemBytes: memBytes, Size: size}, nil
}

// SlotOffset returns the %rbp-relative offset of slot i.
func (f Frame) SlotOffset(i int) int { return -8 * (i + 1) }

// ValueOffset returns the %rbp-relative offset of value cell i.
func (f Frame) ValueOffset(i int) int { return -8 * (f.Slots + i + 1) }

// Emit returns the assembly for prog. It verifies prog first; malformed IR,
// or IR this backend cannot translate, is an error, and no assembly is
// returned. The output depends only on prog: it contains no paths, times,
// or host data.
func Emit(prog *ir.Program) ([]byte, error) { return EmitWith(prog, EmitOptions{}) }

// EmitOptions select variants of the backend.
type EmitOptions struct {
	// Registers keeps values of SSA functions in registers where
	// allocate assigns them (RA-0, D-026). Every allocation is checked
	// with checkAllocation; one that fails is an error.
	Registers bool
	// Select uses immediates and fuses comparisons into branches
	// (select.go). Every selection is checked with checkSelection; one that
	// fails is an error.
	Select bool
	// ABIR1 uses the calling convention ABI-R1 of D-030 (abir1.go) for the
	// whole program, as aether build does since D-031; without it, ABI-S0
	// (D-011). Every entry, call, and return is checked with checkR1; one that
	// fails is an error.
	ABIR1 bool
	// TwoAddress computes arithmetic and conversions in their result's
	// register (arith.go), as aether build does; it needs Select. Every such
	// sequence is checked with checkArith; one that fails is an error.
	TwoAddress bool
	// Verified says that the caller has verified prog with ir.Verify (and
	// ir.VerifyFuncs for any function changed since), so EmitWith does not
	// again. Without it, EmitWith verifies prog first.
	Verified bool
	// FloatRegs gives F64 values the vector registers %xmm2-%xmm15 instead of
	// general registers (D-065), as aether build does; it needs Registers.
	FloatRegs bool
	// Split gives each value live across a call a cell of its own, with
	// copies to and from it, so that the value can be in a register
	// between calls (split.go, D-064), as aether build does; it needs
	// Registers.
	Split bool
	// Coalesce gives values the registers that make moves unnecessary
	// where one is free (preferences in regalloc.go), as aether build
	// does; it needs Registers. The allocation is checked as without it.
	Coalesce bool
	// UniqueCells gives every value without a register its own cell and
	// every slot its own word, as before D-058 (cells.go): a baseline for
	// tests that compare other options' code and frames, which sharing
	// would make depend on how the cells happen to be colored.
	UniqueCells bool
}

// EmitWith is Emit with options.
func EmitWith(prog *ir.Program, opts EmitOptions) ([]byte, error) {
	if !opts.Verified {
		if errs := ir.Verify(prog); len(errs) > 0 {
			return nil, fmt.Errorf("amd64: malformed IR: %v", errs[0])
		}
	}
	var b bytes.Buffer
	b.WriteString("# Generated by Aether's amd64 backend.\n")
	b.WriteString("\t.text\n")
	// Verify guarantees exactly one main function.
	var stack int
	for fi, f := range prog.Funcs {
		fr, err := emitFunc(&b, fi, f, opts)
		if err != nil {
			return nil, err
		}
		if f.Name == "main" || f == prog.Init {
			stack = max(stack, 16+fr.Size)
		}
	}
	if prog.Init == nil {
		// _start always calls main.init (D-009); without package
		// initialization it only returns.
		fmt.Fprintf(&b, "\t.globl\t%s\n\t.type\t%s, @function\n%s:\n\tret\n\t.size\t%s, .-%s\n", symInit, symInit, symInit, symInit, symInit)
	}
	if len(prog.Globals) > 0 {
		// Each global is 8 bytes in canonical form, zero at startup.
		b.WriteString("\t.bss\n\t.p2align\t3\n")
		for _, g := range prog.Globals {
			sym := globalSym(g)
			fmt.Fprintf(&b, "\t.type\t%s, @object\n\t.size\t%s, 8\n%s:\n\t.zero\t8\n", sym, sym, sym)
		}
	}
	if err := emitMems(&b, prog); err != nil {
		return nil, err
	}
	fmt.Fprintf(&b, "\t.section\t.rodata\n\t.p2align\t3\n\t.globl\t%s\n\t.type\t%s, @object\n\t.size\t%s, 8\n%s:\n\t.quad\t%d\n",
		symMainStack, symMainStack, symMainStack, symMainStack, stack)
	// The bytes of each string, exactly, with no terminator (D-033).
	for i, str := range prog.Strings {
		fmt.Fprintf(&b, "%s:\n", strSym(i))
		for len(str) > 0 {
			n := min(len(str), 16)
			parts := make([]string, n)
			for j := range n {
				parts[j] = fmt.Sprint(str[j])
			}
			fmt.Fprintf(&b, "\t.byte\t%s\n", strings.Join(parts, ", "))
			str = str[n:]
		}
	}
	// No executable stack.
	b.WriteString("\t.section\t.note.GNU-stack,\"\",@progbits\n")
	return b.Bytes(), nil
}

// funcSym is the symbol of an Aether-compiled function (D-011). The
// program's Init is main.init, which _start calls before main.main.
func funcSym(f *ir.Func) string { return sym("main." + f.Name) }

// sym returns name as a symbol of the assembly: quoted if it has
// characters other than letters, digits, '_', and '.', as the names of
// instances of generic code do (D-045). Go names never have '"' or '\\'.
func sym(name string) string {
	for _, c := range name {
		if !(c == '_' || c == '.' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z') {
			return strconv.Quote(name)
		}
	}
	return name
}

const symInit = "main.init"

// callTarget is the operand of a call's call instruction: the callee's
// symbol, or for a CallInd its code address, which is in %rcx (D-039).
func callTarget(in *ir.Instr) string {
	if in.Op == ir.CallInd {
		return "*%rcx"
	}
	return funcSym(in.Callee)
}

// globalSym is the symbol of a global variable, local to the program's
// object file. Go gives package-level variables and functions distinct
// names, and no variable is named init or main.
func globalSym(g *ir.Global) string { return sym("main." + g.Name) }

// memSym is the symbol of a global memory object (D-034), like a global
// variable's local to the program's object file.
func memSym(m *ir.Mem) string { return sym("main." + m.Name) }

// emitMems emits the program's global memory objects in .bss, zero at
// startup, each aligned as it requires. A symbol that another global or
// memory object also has is an error, never a silent alias.
func emitMems(b *bytes.Buffer, prog *ir.Program) error {
	if len(prog.Mems) == 0 {
		return nil
	}
	syms := map[string]bool{}
	for _, g := range prog.Globals {
		syms[globalSym(g)] = true
	}
	// Those that hold no pointer are in a section of their own, which the
	// collector does not scan (D-057, heap.s).
	for _, noscan := range []bool{false, true} {
		if noscan {
			b.WriteString("\t.section\t" + noscanSection + ",\"aw\",@nobits\n")
		} else {
			b.WriteString("\t.bss\n")
		}
		for _, m := range prog.Mems {
			if m.NoScan != noscan {
				continue
			}
			sym := memSym(m)
			if syms[sym] {
				return fmt.Errorf("amd64: global memory object %s: symbol %s is not unique", m, sym)
			}
			syms[sym] = true
			fmt.Fprintf(b, "\t.p2align\t%d\n\t.type\t%s, @object\n\t.size\t%s, %d\n%s:\n\t.zero\t%d\n",
				bits.TrailingZeros64(uint64(m.Align)), sym, sym, m.Size, sym, m.Size)
		}
	}
	return nil
}

// noscanSection is the section of the global memory objects that hold no
// pointer: the linker places it among .bss's, from __start_aether_noscan
// to __stop_aether_noscan, which the collector skips (D-057).
const noscanSection = "aether_noscan"

// emitFunc emits f, the program's function number fi, and returns its
// frame.
func emitFunc(b *bytes.Buffer, fi int, f *ir.Func, opts EmitOptions) (Frame, error) {
	if opts.ABIR1 {
		if err := checkR1Entry(f); err != nil {
			return Frame{}, err
		}
	}
	if opts.Split && opts.Registers && f.SSA && countValues(f) <= maxAllocValues {
		// On a clone, so that prog is unchanged (split.go, D-064). A split
		// that takes the function past the allocator's limit is dropped:
		// without registers, the copies would only cost.
		g := f.Clone()
		if SplitCalls(g) > 0 && countValues(g) <= maxAllocValues {
			f = g
		}
	}
	regs := map[*ir.Instr]int{}
	var sel *selection
	none := valueSet{}
	if opts.Select {
		sel = selectFunc(f)
		sel.twoAddr = opts.TwoAddress
		none = sel.noLocation()
	}
	if opts.Registers {
		var err error
		if regs, err = allocateClasses(f, none, opts.Coalesce, opts.FloatRegs); err != nil {
			return Frame{}, err
		}
		if err := checkAllocation(f, regs); err != nil {
			return Frame{}, err
		}
	}
	if sel != nil {
		if err := checkSelection(f, sel, regs); err != nil {
			return Frame{}, err
		}
	}
	// Each value without a register or an immediate has a cell, and a
	// Tuple call one per result, shared with values never live at the
	// same time, as are the words of slots (cells.go, D-058).
	out := 0
	for _, blk := range f.Blocks {
		for _, in := range blk.Instrs {
			if in.IsCall() {
				out = max(out, outgoingWords(in, opts.ABIR1))
			}
			out = max(out, sysOutgoing(in))
		}
	}
	plan := shareCells(f, regs, none, opts.ABIR1, opts.UniqueCells)
	slotWord, words := shareSlots(f, opts.UniqueCells)
	if err := checkCells(f, plan, slotWord, words); err != nil {
		return Frame{}, err
	}
	cells, tuples, values := plan.cells, plan.tuples, plan.n
	fr, err := newFrame(words, values, out, f.Mems)
	if err != nil {
		return Frame{}, fmt.Errorf("amd64: func %s: %v", f.Name, err)
	}
	sym := funcSym(f)
	fmt.Fprintf(b, "\t.globl\t%s\n\t.type\t%s, @function\n%s:\n", sym, sym, sym)
	// The bound check comes before anything is written below the return
	// address: entry %rsp must be at least L + Size + 8 (D-011). %rax is
	// free, since neither ABI-S0 nor ABI-R1 passes anything in it at entry.
	// A Preempt at entry checks against the guard instead (D-060).
	guard := entryPreempt(f)
	limit, fail := symStackLimit, symStackOverflow
	if guard {
		limit, fail = symStackGuard, fmt.Sprintf(".L%d.g", fi)
	}
	fmt.Fprintf(b, "\tmovq\t%s(%%rip), %%rax\n\taddq\t$%d, %%rax\n\tcmpq\t%%rax, %%rsp\n\tjb\t%s\n",
		limit, fr.Size+8, fail)
	b.WriteString("\tpushq\t%rbp\n\tmovq\t%rsp, %rbp\n")
	if fr.Size > 0 {
		fmt.Fprintf(b, "\tsubq\t$%d, %%rsp\n", fr.Size)
	}
	// Blocks are emitted in order, each under a local label; the entry
	// block follows the prologue.
	label := func(blk *ir.Block) string { return fmt.Sprintf(".L%d.b%d", fi, blk.ID) }
	e := &emitter{b: b, fr: fr, f: f, fi: fi, label: label, cells: cells, regs: regs, tuples: tuples, slotWord: slotWord, sel: sel, guard: guard}
	var blocks []*ir.Block
	if sel != nil {
		sel.fwd = e.forwarders()
	}
	if opts.ABIR1 {
		e.r1 = &abiR1{uses: useCounts(f), sites: map[*ir.Instr][2]int{}}
		e.r1.entry[0] = b.Len()
		e.r1Entry()
		e.r1.entry[1] = b.Len()
	}
	for _, blk := range f.Blocks {
		if sel == nil || sel.fwd[blk] == nil {
			blocks = append(blocks, blk)
		}
	}
	for i, blk := range blocks {
		e.next = nil
		if i+1 < len(blocks) {
			e.next = blocks[i+1]
		}
		fmt.Fprintf(b, "%s:\n", label(blk))
		for _, in := range blk.Instrs {
			fmt.Fprintf(b, "\t# %s @%s\n", in, in.Pos)
			start := b.Len()
			if err := e.instr(blk, in); err != nil {
				return Frame{}, fmt.Errorf("amd64: func %s: %s: %v", f.Name, in, err)
			}
			if e.r1 != nil {
				e.r1.sites[in] = [2]int{start, b.Len()}
			}
		}
	}
	if err := e.err; err != nil {
		return Frame{}, fmt.Errorf("amd64: func %s: %v", f.Name, err)
	}
	for n := range e.preempts {
		fmt.Fprintf(b, ".L%d.p%d:\n\tcall\t%s\n\tjmp\t.L%d.r%d\n", fi, n, symPreempt, fi, n)
	}
	if guard {
		// The prologue runs again after the preemption, or the overflow.
		fmt.Fprintf(b, ".L%d.g:\n\tcall\t%s\n\tjmp\t%s\n", fi, symPreemptEntry, sym)
	}
	if err := e.checkArith(); err != nil {
		return Frame{}, fmt.Errorf("amd64: func %s: two-address: %v", f.Name, err)
	}
	if e.r1 != nil {
		if err := e.checkR1(); err != nil {
			return Frame{}, fmt.Errorf("amd64: func %s: abi-r1: %v", f.Name, err)
		}
	}
	fmt.Fprintf(b, "\t.size\t%s, .-%s\n", sym, sym)
	return fr, nil
}

// setcc maps a comparison to the set instruction that tests its signed
// condition after "cmpq y, x" (which computes x - y), and setccUnsigned
// to the one that tests its unsigned condition. Canonical values of an
// unsigned type are zero-extended, so a 64-bit unsigned comparison is
// exact for every width; sign-extended values make the signed one exact.
var (
	setcc         = map[ir.Op]string{ir.Eq: "sete", ir.Ne: "setne", ir.Lt: "setl", ir.Le: "setle", ir.Gt: "setg", ir.Ge: "setge"}
	setccUnsigned = map[ir.Op]string{ir.Eq: "sete", ir.Ne: "setne", ir.Lt: "setb", ir.Le: "setbe", ir.Gt: "seta", ir.Ge: "setae"}
)

// canonical maps an integer type narrower than 64 bits to the instruction
// that puts %rax in its canonical form (D-023): the low bits sign- or
// zero-extended. A 32-bit move to %eax zeroes the upper half.
var canonical = map[ir.Type]string{
	ir.I8: "movsbq\t%al, %rax", ir.I16: "movswq\t%ax, %rax", ir.I32: "movslq\t%eax, %rax",
	ir.U8: "movzbl\t%al, %eax", ir.U16: "movzwl\t%ax, %eax", ir.U32: "movl\t%eax, %eax",
}

// emitter holds what translating one function's instructions needs.
type emitter struct {
	b      *bytes.Buffer
	fr     Frame
	f      *ir.Func
	fi     int // the function's index in the program
	label  func(*ir.Block) string
	cells  map[*ir.Instr]int // the cell of each value without a register
	regs   map[*ir.Instr]int // the register of each value with one (regName)
	tuples map[*ir.Instr]int // each Tuple call's first result cell
	// slotWord is the frame word of each slot (cells.go).
	slotWord []int
	sel      *selection  // instruction selection, or nil (select.go)
	r1       *abiR1      // ABI-R1's state, or nil for ABI-S0 (abir1.go)
	next     *ir.Block   // the block emitted after the current one, or nil
	arith    []arithSite // the register-form sequences (arith.go)
	preempts int         // the Preempts emitted
	guard    bool        // the Preempt at entry is the prologue's (entryPreempt)
	err      error       // the first error of the current function
}

// val is the location of v: its register or its cell, or the operand of an
// immediate. A value with no location that is read is an internal error.
func (e *emitter) val(v *ir.Instr) string {
	if e.sel != nil {
		if c, ok := e.sel.imm[v]; ok {
			return fmt.Sprintf("$%d", c)
		}
	}
	if r, ok := e.regs[v]; ok {
		return regName(r)
	}
	cell, ok := e.cells[v]
	if !ok {
		e.fail(fmt.Errorf("v%d has no location", v.ID))
	}
	return fmt.Sprintf("%d(%%rbp)", e.fr.ValueOffset(cell))
}

// op emits one instruction.
func (e *emitter) op(format string, args ...any) {
	e.b.WriteByte('\t')
	fmt.Fprintf(e.b, format, args...)
	e.b.WriteByte('\n')
}

// instr emits in, an instruction of block blk.
func (e *emitter) instr(blk *ir.Block, in *ir.Instr) error {
	b, fr, f, label, tuples, val, op := e.b, e.fr, e.f, e.label, e.tuples, e.val, e.op
	res := func() string { return val(in) }
	if e.sel != nil && e.selected(blk, in) {
		return e.err
	}
	switch in.Op {
	case ir.Const:
		if isXMM(res()) {
			// No immediate reaches a vector register (D-065).
			op("movabsq\t$%d, %%rax", in.Const)
			op("movq\t%%rax, %s", res())
		} else if in.Const >= math.MinInt32 && in.Const <= math.MaxInt32 {
			// The 32-bit immediate is sign-extended to 64 bits.
			op("movq\t$%d, %s", in.Const, res())
		} else {
			op("movabsq\t$%d, %%rax", in.Const)
			op("movq\t%%rax, %s", res())
		}
	case ir.Load:
		op("movq\t%d(%%rbp), %%rax", fr.SlotOffset(e.slotWord[in.Slot.ID]))
		op("movq\t%%rax, %s", res())
	case ir.Store:
		e.put(in.Args[0], fmt.Sprintf("%d(%%rbp)", fr.SlotOffset(e.slotWord[in.Slot.ID])))
	case ir.GLoad:
		op("movq\t%s(%%rip), %%rax", globalSym(in.Global))
		op("movq\t%%rax, %s", res())
	case ir.GStore:
		e.put(in.Args[0], globalSym(in.Global)+"(%rip)")
	case ir.Add, ir.Sub, ir.Mul, ir.And, ir.Or, ir.Xor:
		// addq, subq, and the two-operand imulq keep the low 64 bits of
		// the result, whose low width bits are exact, and so do the bitwise
		// operations; canonicalizing then gives the IR's wrapping
		// semantics at every width. The flags they set are not used.
		mnemonic := map[ir.Op]string{ir.Add: "addq", ir.Sub: "subq", ir.Mul: "imulq", ir.And: "andq", ir.Or: "orq", ir.Xor: "xorq"}[in.Op]
		e.load(in.Args[0], "%rax")
		op("%s\t%s, %%rax", mnemonic, val(in.Args[1]))
		canon(op, in.Type)
		op("movq\t%%rax, %s", res())
	case ir.AndNot:
		e.load(in.Args[1], "%rcx")
		op("notq\t%%rcx")
		e.load(in.Args[0], "%rax")
		op("andq\t%%rcx, %%rax")
		canon(op, in.Type)
		op("movq\t%%rax, %s", res())
	case ir.Div, ir.Rem:
		// Lowering guarantees a nonzero divisor. A signed division by -1
		// is done without idivq, which faults on the minimum divided by
		// -1 (E10): the quotient is the negation, wrapping, and the
		// remainder 0. Numeric local labels keep each sequence's own.
		e.load(in.Args[1], "%rcx")
		e.load(in.Args[0], "%rax")
		if in.Type.Signed() {
			op("cmpq\t$-1, %%rcx")
			op("jne\t1f")
			if in.Op == ir.Div {
				op("negq\t%%rax")
			} else {
				op("xorl\t%%eax, %%eax")
			}
			op("jmp\t2f")
			b.WriteString("1:\n")
			op("cqto")
			op("idivq\t%%rcx")
		} else {
			op("xorl\t%%edx, %%edx")
			op("divq\t%%rcx")
		}
		if in.Op == ir.Rem {
			op("movq\t%%rdx, %%rax")
		}
		if in.Type.Signed() {
			b.WriteString("2:\n")
		}
		canon(op, in.Type)
		op("movq\t%%rax, %s", res())
	case ir.Shl, ir.Shr:
		// x86 shifts use the count modulo 64 (E10), so a count at or above
		// the width selects 0, or for an arithmetic right shift the sign
		// fill, instead. The count is unsigned, so the comparison is too.
		e.load(in.Args[1], "%rcx")
		e.load(in.Args[0], "%rax")
		switch {
		case in.Op == ir.Shl:
			op("shlq\t%%cl, %%rax")
			op("xorl\t%%edx, %%edx")
		case in.Type.Signed():
			op("movq\t%%rax, %%rdx")
			op("sarq\t$63, %%rdx")
			op("sarq\t%%cl, %%rax")
		default:
			op("shrq\t%%cl, %%rax")
			op("xorl\t%%edx, %%edx")
		}
		op("cmpq\t$%d, %%rcx", in.Args[0].Type.Width())
		op("cmovaeq\t%%rdx, %%rax")
		canon(op, in.Type)
		op("movq\t%%rax, %s", res())
	case ir.Panic:
		sym := panicSyms[in.Index]
		if in.Index == ir.PanicMsg || in.Index == ir.PanicFatal {
			// The message's Ptr and length (D-041).
			e.load(in.Args[0], "%rax")
			e.load(in.Args[1], "%rcx")
			op("movq\t%%rax, %%rdi")
			op("movq\t%%rcx, %%rsi")
		}
		if ir.IsBounds(in.Index) {
			// Through the scratch registers, so that neither load
			// overwrites the other operand.
			e.load(in.Args[0], "%rax")
			e.load(in.Args[1], "%rcx")
			op("movq\t%%rax, %%rdi")
			op("movq\t%%rcx, %%rsi")
			signed := in.Args[0].Type.Signed()
			switch {
			case in.Index != ir.PanicIndex:
				sym = symPanicBounds
				code := 2 * (in.Index - ir.PanicSliceAlen)
				if signed {
					code++
				}
				op("movl\t$%d, %%edx", code)
			case signed:
				sym = symPanicIndex
			}
		}
		op("call\t%s", sym)
	case ir.Str:
		op("leaq\t%s(%%rip), %%rax", strSym(in.Index))
		op("movq\t%%rax, %s", res())
	case ir.LoadB:
		// Lowering has checked the offset against the length.
		e.load(in.Args[0], "%rax")
		e.load(in.Args[1], "%rcx")
		op("movzbl\t(%%rax,%%rcx), %%eax")
		op("movq\t%%rax, %s", res())
	case ir.Addr:
		t := e.target(in)
		if in.Mem.Global {
			op("leaq\t%s(%%rip), %s", memSym(in.Mem), t)
		} else {
			op("leaq\t%d(%%rbp), %s", fr.Mem[in.Mem.ID], t)
		}
		e.finish(in, t)
	case ir.LdM:
		if dst := val(in); isXMM(dst) {
			op("movq\t%s, %s", e.memOperand(in), dst) // an F64 (D-065)
			break
		}
		t := e.target(in)
		ld := ldmOps[in.Type]
		op("%s\t%s, %s", ld.mnemonic, e.memOperand(in), sized(t, ld.n))
		e.finish(in, t)
	case ir.StM:
		mem := e.memOperand(in)
		v := in.Args[2]
		n := v.Type.MemSize()
		src := val(v)
		if !isReg(src) && !isImm(src) {
			// %rdx: memOperand uses only %rax and %rcx.
			op("movq\t%s, %%rdx", src)
			src = "%rdx"
		}
		if isReg(src) {
			src = sized(src, n)
		}
		op("mov%s\t%s, %s", map[int64]string{1: "b", 2: "w", 4: "l", 8: "q"}[n], src, mem)
	case ir.Alloc:
		// A call of the runtime: no value stays in a register across it
		// (clobbers).
		e.load(in.Args[0], "%rdi")
		if in.Const == 1 {
			op("call\t%s", symAllocNoScan)
		} else {
			op("call\t%s", symAlloc)
		}
		e.finish(in, "%rax")
	case ir.Move:
		// A call of the runtime (clobbers). Through the scratch registers,
		// which hold no value, so that no load overwrites an operand not
		// yet loaded.
		e.load(in.Args[0], "%rax")
		e.load(in.Args[1], "%rcx")
		e.load(in.Args[2], "%rdx")
		op("movq\t%%rax, %%rdi")
		op("movq\t%%rcx, %%rsi")
		op("call\t%s", symMemmove)
	case ir.Sys:
		// A call of the runtime (clobbers), its args through the scratch
		// registers as Move's, or SysCall's through the outgoing area.
		if in.Index == ir.SysCall {
			for i, a := range in.Args {
				e.put(a, fmt.Sprintf("%d(%%rsp)", 8*i))
			}
			op("call\t%s", symSys[in.Index])
			e.finish(in, "%rax")
			break
		}
		scratch := []string{"%rax", "%rcx", "%rdx"}
		for i, a := range in.Args {
			e.load(a, scratch[i])
		}
		if len(in.Args) > 0 {
			op("movq\t%%rax, %%rdi")
		}
		if len(in.Args) > 1 {
			op("movq\t%%rcx, %%rsi")
		}
		op("call\t%s", symSys[in.Index])
		if in.Type != ir.NoType {
			e.finish(in, "%rax")
		}
	case ir.PAdd:
		// Through %rax, so that the result's register is written only
		// after both operands are read.
		e.load(in.Args[0], "%rax")
		op("addq\t%s, %%rax", val(in.Args[1]))
		e.finish(in, "%rax")
	case ir.Neg, ir.Com, ir.Conv:
		// negq maps the minimum to itself, as the IR requires; a conversion
		// is only the canonicalization to the new type.
		e.load(in.Args[0], "%rax")
		switch in.Op {
		case ir.Neg:
			op("negq\t%%rax")
		case ir.Com:
			op("notq\t%%rax")
		}
		canon(op, in.Type)
		op("movq\t%%rax, %s", res())
	case ir.Eq, ir.Ne, ir.Lt, ir.Le, ir.Gt, ir.Ge:
		// Bool operands are 0 or 1, so the same signed test is exact for
		// Eq and Ne on them.
		cc := setcc[in.Op]
		if t := in.Args[0].Type; t.IsInteger() && !t.Signed() {
			cc = setccUnsigned[in.Op]
		}
		e.load(in.Args[0], "%rax")
		op("cmpq\t%s, %%rax", val(in.Args[1]))
		op("%s\t%%al", cc)
		op("movzbl\t%%al, %%eax")
		op("movq\t%%rax, %s", res())
	case ir.Not:
		e.load(in.Args[0], "%rax")
		op("xorq\t$1, %%rax")
		op("movq\t%%rax, %s", res())
	case ir.FAdd, ir.FSub, ir.FMul, ir.FDiv, ir.FNeg, ir.FEq, ir.FNe, ir.FLt, ir.FLe, ir.FGt, ir.FGe, ir.IToF, ir.FToF, ir.FToI:
		return e.float(in)
	case ir.Phi:
		// Its cell is written on each edge into the block (edgeCopies).
	case ir.Jump:
		e.edgeCopies(ir.Edge{From: blk, Index: 0})
		op("jmp\t%s", label(in.Targets[0]))
	case ir.Branch:
		// An edge whose target has phis gets its copies on the path taken
		// only along that edge: after the conditional jump, or under a
		// label of its own. This splits critical and parallel edges in the
		// emitted code without changing the CFG. The copies do not change
		// the flags.
		then, els := ir.Edge{From: blk, Index: 0}, ir.Edge{From: blk, Index: 1}
		e.load(in.Args[0], "%rax")
		op("testq\t%%rax, %%rax")
		switch {
		case !hasPhis(in.Targets[0]):
			op("jnz\t%s", label(in.Targets[0]))
			e.edgeCopies(els)
			op("jmp\t%s", label(in.Targets[1]))
		case !hasPhis(in.Targets[1]):
			op("jz\t%s", label(in.Targets[1]))
			e.edgeCopies(then)
			op("jmp\t%s", label(in.Targets[0]))
		default:
			elsLabel := fmt.Sprintf("%s.%d", label(blk), 1)
			op("jz\t%s", elsLabel)
			e.edgeCopies(then)
			op("jmp\t%s", label(in.Targets[0]))
			fmt.Fprintf(b, "%s:\n", elsLabel)
			e.edgeCopies(els)
			op("jmp\t%s", label(in.Targets[1]))
		}
	case ir.Println, ir.Print:
		// The operands are already in the frame, which the helpers do not
		// touch, so they survive the calls. Each call is made with %rsp
		// aligned (see Frame). Print has no separators and no newline.
		for i := 0; i < len(in.Args); i++ {
			a := in.Args[i]
			if i > 0 && in.Op == ir.Println {
				op("call\t%s", symPrintSpace)
			}
			if a.Type == ir.Ptr {
				// A string: its address and length (D-033).
				e.load(a, "%rax")
				e.load(in.Args[i+1], "%rcx")
				op("movq\t%%rax, %%rdi")
				op("movq\t%%rcx, %%rsi")
				op("call\t%s", symPrintStr)
				i++
				continue
			}
			e.load(a, "%rdi")
			switch {
			case a.Type == ir.F64:
				op("call\t%s", symPrintF64)
			case a.Type == ir.F32:
				op("call\t%s", symPrintF32)
			case a.Type == ir.Bool:
				op("call\t%s", symPrintBool)
			case a.Type.Signed():
				op("call\t%s", symPrintInt)
			case a.Type.IsInteger():
				op("call\t%s", symPrintUint)
			default:
				return fmt.Errorf("cannot print %s", a.Type)
			}
		}
		if in.Op == ir.Print {
			break
		}
		op("call\t%s", symPrintNL)
	case ir.Param:
		if e.r1 != nil {
			e.r1Param(in)
			break
		}
		op("movq\t%d(%%rbp), %%rax", 16+8*in.Index)
		op("movq\t%%rax, %s", res())
	case ir.GoNew:
		// Calls of the runtime (clobbers).
		op("leaq\t%s(%%rip), %%rdi", funcSym(in.Callee))
		op("call\t%s", symGoNew)
		e.finish(in, "%rax")
	case ir.Preempt:
		if e.guard && in == e.f.Entry().Instrs[0] {
			break // made by the prologue
		}
		// Not a call: the request is tested inline, and the call, which
		// preserves every register, is out of line after the function's
		// blocks (emitFunc), so that a loop's iterations run straight on.
		n := e.preempts
		e.preempts++
		op("cmpb\t$0, %s(%%rip)", symPreemptReq)
		op("jne\t.L%d.p%d", e.fi, n)
		fmt.Fprintf(b, ".L%d.r%d:\n", e.fi, n)
	case ir.GoSwitch, ir.GoExit:
		e.load(in.Args[0], "%rdi")
		if in.Op == ir.GoSwitch {
			op("call\t%s", symGoSwitch)
		} else {
			op("call\t%s", symGoExit)
		}
	case ir.FuncAddr:
		t := e.target(in)
		op("leaq\t%s(%%rip), %s", funcSym(in.Callee), t)
		e.finish(in, t)
	case ir.Call, ir.CallInd:
		if e.r1 != nil {
			e.r1Call(in)
			break
		}
		// Arguments and results go through the outgoing area at the
		// bottom of the frame (D-011); %rsp is aligned (see Frame).
		args := in.CallArgs()
		for i, a := range args {
			e.put(a, fmt.Sprintf("%d(%%rsp)", 8*i))
		}
		if in.Op == ir.CallInd {
			e.load(in.Args[0], "%rcx")
		}
		op("call\t%s", callTarget(in))
		// Results are copied out before any other call can reuse the
		// outgoing area.
		switch in.Type {
		case ir.NoType:
		case ir.Tuple:
			for j := range in.CallResults() {
				op("movq\t%d(%%rsp), %%rax", 8*(len(args)+j))
				op("movq\t%%rax, %d(%%rbp)", fr.ValueOffset(tuples[in]+j))
			}
		default:
			op("movq\t%d(%%rsp), %%rax", 8*len(args))
			op("movq\t%%rax, %s", res())
		}
	case ir.Extract:
		op("movq\t%d(%%rbp), %%rax", fr.ValueOffset(tuples[in.Args[0]]+in.Index))
		op("movq\t%%rax, %s", res())
	case ir.Ret:
		if e.r1 != nil {
			e.r1Ret(in)
			break
		}
		for j, a := range in.Args {
			e.put(a, fmt.Sprintf("%d(%%rbp)", 16+8*(len(f.Params)+j)))
		}
		op("movq\t%%rbp, %%rsp")
		op("popq\t%%rbp")
		op("ret")
	case ir.Copy:
		// A split value's cell or one of its registers (split.go, D-064).
		// Every location holds the canonical 64 bits, whatever the type.
		src, dst := val(in.Args[0]), res()
		switch {
		case src == dst:
		case isReg(src) || isReg(dst):
			op("movq\t%s, %s", src, dst)
		default:
			op("movq\t%s, %%rax", src)
			op("movq\t%%rax, %s", dst)
		}
	default:
		return fmt.Errorf("no instruction selection for %s", in.Op)
	}
	return nil
}

// ldmOps gives, for each type with a memory form, the instruction that
// loads it from memory in canonical form (D-023, D-034), and the size of
// the register it writes: a narrow signed type sign-extends to 64 bits,
// and an unsigned type, Bool, or F32 zero-extends through a 32-bit write.
var ldmOps = map[ir.Type]struct {
	mnemonic string
	n        int64
}{
	ir.I8: {"movsbq", 8}, ir.U8: {"movzbl", 4}, ir.Bool: {"movzbl", 4},
	ir.I16: {"movswq", 8}, ir.U16: {"movzwl", 4},
	ir.I32: {"movslq", 8}, ir.U32: {"movl", 4}, ir.F32: {"movl", 4},
	ir.I64: {"movq", 8}, ir.U64: {"movq", 8}, ir.F64: {"movq", 8}, ir.Ptr: {"movq", 8},
}

// sized returns the n-byte name of the 64-bit register r.
func sized(r string, n int64) string {
	switch n {
	case 4:
		return subRegs[r][0]
	case 2:
		return subRegs[r][1]
	case 1:
		return subRegs[r][2]
	}
	return r
}

// memOperand returns the memory operand of an LdM or StM: its address
// args[0] plus its offset args[1]. The address is used in its register, or
// loaded into %rax; the offset is a displacement if it is an immediate, or
// used in its register, or loaded into %rcx. So it uses no scratch register
// but %rax and %rcx.
func (e *emitter) memOperand(in *ir.Instr) string {
	base := e.val(in.Args[0])
	if !isReg(base) {
		e.load(in.Args[0], "%rax")
		base = "%rax"
	}
	off := e.val(in.Args[1])
	if isImm(off) {
		// An offset into an object of at most ir.MaxMemSize bytes.
		return fmt.Sprintf("%s(%s)", off[1:], base)
	}
	if !isReg(off) {
		e.load(in.Args[1], "%rcx")
		off = "%rcx"
	}
	return fmt.Sprintf("(%s,%s)", base, off)
}

// canon emits the canonicalization of %rax to the integer type t, if t is
// narrower than 64 bits.
func canon(op func(string, ...any), t ir.Type) {
	if c, ok := canonical[t]; ok {
		op("%s", c)
	}
}

// indexOfEdge returns the index of phi's operand for edge. Verify guarantees
// there is exactly one.
func indexOfEdge(phi *ir.Instr, edge ir.Edge) int { return slices.Index(phi.Edges, edge) }

// hasPhis reports whether blk begins with a phi.
func hasPhis(blk *ir.Block) bool { return len(blk.Instrs) > 0 && blk.Instrs[0].Op == ir.Phi }

// edgeCopies emits the copies that give the phis of edge's target their
// values along it (D-025). The phis take their values together, so this is
// a parallel copy: a phi's operand may be another phi of the same block,
// whose old value must be read before its cell is overwritten. A copy is
// emitted once no remaining copy reads its destination. If none is ready,
// the destinations of the remaining copies are a permutation of their
// sources, a set of cycles: saving one destination in %rcx breaks its
// cycle. A copy of a cell to itself is omitted.
func (e *emitter) edgeCopies(edge ir.Edge) {
	type move struct{ dst, src string }
	var moves []move
	blk := edge.From.Instrs[len(edge.From.Instrs)-1].Targets[edge.Index]
	for _, phi := range blk.Instrs {
		if phi.Op != ir.Phi {
			break
		}
		// Verify guarantees exactly one operand for the edge.
		src, dst := e.val(phi.Args[indexOfEdge(phi, edge)]), e.val(phi)
		if src != dst {
			moves = append(moves, move{dst, src})
		}
	}
	for len(moves) > 0 {
		i := slices.IndexFunc(moves, func(m move) bool {
			return !slices.ContainsFunc(moves, func(n move) bool { return n.src == m.dst })
		})
		if i < 0 {
			d := moves[0].dst
			e.op("movq\t%s, %%rcx", d)
			for j := range moves {
				if moves[j].src == d {
					moves[j].src = "%rcx"
				}
			}
			continue
		}
		if m := moves[i]; m.src == "%rcx" {
			e.op("movq\t%%rcx, %s", m.dst)
		} else if e.sel != nil && (isReg(m.src) || isReg(m.dst) || isImm(m.src)) {
			// After the conditional jump: the flags are dead here.
			e.move(m.src, m.dst)
		} else {
			e.op("movq\t%s, %%rax", m.src)
			e.op("movq\t%%rax, %s", m.dst)
		}
		moves = slices.Delete(moves, i, i+1)
	}
}
