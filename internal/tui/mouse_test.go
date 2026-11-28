package tui

import (
	"bytes"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stevenstank/aether/internal/diag"
)

func mouseAt(b MouseButton, x, y int) Key {
	return Key{Code: KeyMouse, Mouse: Mouse{Button: b, X: x, Y: y}}
}

func TestParseMouse(t *testing.T) {
	tests := []struct {
		in   string
		want []Key
	}{
		{"\x1b[<0;10;5M", []Key{mouseAt(MouseLeft, 9, 4)}},
		{"\x1b[<0;10;5m", nil},                                // a release
		{"\x1b[<2;1;1M", []Key{mouseAt(MouseRight, 0, 0)}},    // the right button
		{"\x1b[<1;3;3M", []Key{mouseAt(MouseMiddle, 2, 2)}},   // the middle button
		{"\x1b[<64;7;8M", []Key{mouseAt(MouseWheelUp, 6, 7)}}, // the wheel
		{"\x1b[<65;7;8M", []Key{mouseAt(MouseWheelDown, 6, 7)}},
		{"\x1b[<16;2;2M", []Key{mouseAt(MouseLeft, 1, 1)}},        // ctrl+click: modifiers are ignored
		{"\x1b[<69;2;2M", []Key{mouseAt(MouseWheelDown, 1, 1)}},   // shift+wheel
		{"\x1b[<32;2;2M\x1b[<35;4;4M", nil},                       // motions
		{"\x1b[<0;300;120M", []Key{mouseAt(MouseLeft, 299, 119)}}, // beyond X10's 223
		{"\x1b[<0;10M", nil},                                      // malformed: dropped whole
		{"\x1b[<0;0;5M", nil},
		{"\x1b[<0;1;99999999999999999999Mq", []Key{runeKey('q')}}, // out of range
		// X10, from a terminal without mode 1006: each byte is a value plus 32.
		{"\x1b[M" + string([]byte{32, 33 + 9, 33 + 4}), []Key{mouseAt(MouseLeft, 9, 4)}},
		{"\x1b[M" + string([]byte{32 + 3, 40, 40}), nil}, // a release
		{"\x1b[M" + string([]byte{32 + 65, 34, 35}), []Key{mouseAt(MouseWheelDown, 1, 2)}},
		{"\x1b[M ", nil}, // truncated
		// Reports mixed with keys, as one read returns them.
		{"j\x1b[<0;1;2Mk\x1b[A", []Key{runeKey('j'), mouseAt(MouseLeft, 0, 1), runeKey('k'), {Code: KeyUp}}},
	}
	for _, tt := range tests {
		if got := parseKeys([]byte(tt.in)); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseKeys(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestMouseSupported(t *testing.T) {
	for _, tt := range []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{"TERM": "xterm-256color"}, true},
		{map[string]string{"TERM": "tmux-256color", "AETHER_TUI_MOUSE": "1"}, true},
		{map[string]string{"TERM": "xterm", "AETHER_TUI_MOUSE": "0"}, false},
		{map[string]string{"TERM": "xterm", "AETHER_TUI_MOUSE": "off"}, false},
		{map[string]string{"TERM": "linux"}, false},
	} {
		if got := mouseSupported(func(k string) string { return tt.env[k] }); got != tt.want {
			t.Errorf("mouseSupported(%v) = %v", tt.env, got)
		}
	}
}

func TestScrollList(t *testing.T) {
	off, cur := 0, 0
	scrollList(&off, &cur, 100, 10, 3)
	if off != 3 || cur != 3 {
		t.Errorf("down: off %d cur %d", off, cur)
	}
	cur = 12
	scrollList(&off, &cur, 100, 10, 50)
	if off != 53 || cur != 53 {
		t.Errorf("far down: off %d cur %d", off, cur)
	}
	scrollList(&off, &cur, 100, 10, 1000)
	if off != 90 || cur != 90 {
		t.Errorf("past the end: off %d cur %d", off, cur)
	}
	cur = 99
	scrollList(&off, &cur, 100, 10, -3)
	if off != 87 || cur != 96 {
		t.Errorf("up: off %d cur %d", off, cur)
	}
	off, cur = 0, 2
	scrollList(&off, &cur, 5, 10, 3) // all in view: nothing moves
	if off != 0 || cur != 2 {
		t.Errorf("short list: off %d cur %d", off, cur)
	}
	scrollList(&off, &cur, 0, 10, 3)
}

// mouseModel returns a test model with mouse reports on, drawn once.
func mouseModel(t *testing.T, root string, run Runner) *model {
	m := newTestModel(t, root, run)
	m.mouseOK, m.mouseOn = true, true
	m.view()
	return m
}

// find returns the screen position of the first occurrence of text, at
// or after row y0.
func find(t *testing.T, m *model, text string, y0 int) (int, int) {
	t.Helper()
	s := m.view()
	for y := y0; y < s.H; y++ {
		line := s.Line(y)
		if i := strings.Index(line, text); i >= 0 {
			return textWidth(line[:i]), y
		}
	}
	t.Fatalf("%q not on the screen:\n%s", text, s)
	return 0, 0
}

// click draws the model, so that the zones are those on the screen, and
// clicks the first occurrence of text.
func click(t *testing.T, m *model, b MouseButton, text string) {
	t.Helper()
	x, y := find(t, m, text, 0)
	m.update(keyMsg(mouseAt(b, x, y)))
}

func TestClickExplorer(t *testing.T) {
	root := workspace(t, testFiles)
	m := mouseModel(t, root, nil)
	m.focus = paneSource
	click(t, m, MouseLeft, "▸ hello") // a folder: ⏎ opens it
	if m.focus != paneExplorer || !m.vis[m.exCur].open || m.vis[m.exCur].name != "hello" {
		t.Fatalf("after clicking hello: focus %d, %+v", m.focus, m.vis[m.exCur])
	}
	click(t, m, MouseLeft, "greet.go") // a file: ⏎ shows it
	if m.src.path != filepath.Join(root, "hello/greet.go") || m.focus != paneSource {
		t.Fatalf("after clicking greet.go: %s, focus %d", m.src.path, m.focus)
	}
	click(t, m, MouseRight, "▾ hello") // the right button: t
	if m.target.Name(root) != "hello/" || !m.vis[m.exCur].open {
		t.Errorf("right-click: target %q, open %v", m.target.Name(root), m.vis[m.exCur].open)
	}
	click(t, m, MouseLeft, "▾ hello") // closes it again
	if m.vis[m.exCur].open {
		t.Error("a second click did not close hello")
	}
	// A click on the pane's border or empty rows only focuses it.
	m.focus = paneSource
	x, y := find(t, m, "go.mod", 0)
	m.update(keyMsg(mouseAt(MouseLeft, x, y+2)))
	if m.focus != paneExplorer || m.vis[m.exCur].name != "hello" {
		t.Errorf("empty row: focus %d, selection %s", m.focus, m.vis[m.exCur].name)
	}
	m.update(keyMsg(mouseAt(MouseMiddle, x, y)))
	if m.vis[m.exCur].name == "go.mod" {
		t.Error("the middle button selected")
	}
}

func TestWheel(t *testing.T) {
	files := map[string]string{"long/main.go": "package main\n\nfunc main() {\n" + strings.Repeat("\tprintln()\n", 200) + "}\n"}
	for i := range 40 {
		files[fmt.Sprintf("long/f%02d.go", i)] = "package main\n"
	}
	root := workspace(t, files)
	m := mouseModel(t, root, nil)
	m.openFile(filepath.Join(root, "long/main.go"), 0)
	m.view()
	l := m.layout()

	// The source pane scrolls, and the cursor stays in view.
	m.update(keyMsg(mouseAt(MouseWheelDown, l.top.x+10, l.top.y+5)))
	if m.srcOff != wheelLines || m.srcCur != wheelLines {
		t.Errorf("source wheel: off %d cur %d", m.srcOff, m.srcCur)
	}
	for range 100 {
		m.update(keyMsg(mouseAt(MouseWheelDown, l.top.x+10, l.top.y+5)))
	}
	m.view()
	if last := len(m.src.lines) - 1; m.srcCur > last || m.srcOff+(l.top.h-2) < last {
		t.Errorf("source wheel to the end: off %d cur %d of %d", m.srcOff, m.srcCur, last+1)
	}
	m.update(keyMsg(mouseAt(MouseWheelUp, l.top.x+10, l.top.y+5)))
	m.view()
	if !strings.Contains(m.view().String(), fmt.Sprintf("%d ", m.srcCur+1)) {
		t.Errorf("the cursor line %d is not shown", m.srcCur+1)
	}

	// So does the explorer, under the pointer, whatever has the focus.
	press(m, "1", "g", "2") // the explorer's top row selected, the source focused
	m.update(keyMsg(mouseAt(MouseWheelDown, l.explorer.x+3, l.explorer.y+3)))
	if m.exOff != wheelLines || m.exCur < m.exOff || m.focus != paneSource {
		t.Errorf("explorer wheel: off %d cur %d focus %d", m.exOff, m.exCur, m.focus)
	}

	// The wheel over the header or the footer does nothing.
	before := *m
	m.update(keyMsg(mouseAt(MouseWheelDown, 5, 0)))
	m.update(keyMsg(mouseAt(MouseWheelDown, 5, m.h-1)))
	if m.exOff != before.exOff || m.srcOff != before.srcOff {
		t.Error("the wheel outside the panes scrolled")
	}
}

func TestClickBottom(t *testing.T) {
	root := workspace(t, testFiles)
	bad := filepath.Join(root, "bad/main.go")
	var ds []diag.Diagnostic
	for i := range 30 {
		ds = append(ds, diag.Diagnostic{Class: diag.Invalid, Pos: diag.Pos{File: bad, Line: 1 + i%5, Col: i + 1}, Message: fmt.Sprintf("problem %d", i)})
	}
	var calls []Request
	m := mouseModel(t, root, fakeRun(Result{Diags: ds, Exit: diag.ExitInvalid}, &calls))
	press(m, "c")
	waitDone(t, m)
	m.view()

	click(t, m, MouseLeft, "problem 3") // ⏎ on a diagnostic
	if m.diagCur != 3 || m.focus != paneSource || m.srcCur != 3 || m.src.path != bad {
		t.Fatalf("after clicking problem 3: diag %d, focus %d, line %d", m.diagCur, m.focus, m.srcCur+1)
	}
	l := m.layout()
	m.update(keyMsg(mouseAt(MouseWheelDown, 10, l.bottom.y+4)))
	if m.diagOff != wheelLines || m.diagCur < m.diagOff {
		t.Errorf("diagnostics wheel: off %d cur %d", m.diagOff, m.diagCur)
	}

	click(t, m, MouseLeft, " Output ")
	if m.tab != tabOutput || m.focus != paneBottom {
		t.Fatalf("Output tab: tab %d focus %d", m.tab, m.focus)
	}
	m.update(keyMsg(mouseAt(MouseWheelUp, 10, l.bottom.y+4)))
	if m.logOff != wheelLines {
		t.Errorf("output wheel: logOff %d", m.logOff)
	}
	click(t, m, MouseLeft, "↓ 3 more")
	if m.logOff != 0 {
		t.Errorf("↓ more: logOff %d", m.logOff)
	}
	click(t, m, MouseLeft, " Build ")
	if m.tab != tabBuild {
		t.Errorf("Build tab: %d", m.tab)
	}
	m.tab = tabOutput
	click(t, m, MouseLeft, "✗ check failed") // the status pill
	if m.tab != tabBuild || m.focus != paneBottom {
		t.Errorf("status pill: tab %d focus %d", m.tab, m.focus)
	}
}

func TestClickFooterAndHeader(t *testing.T) {
	root := workspace(t, testFiles)
	var calls []Request
	m := mouseModel(t, root, fakeRun(Result{}, &calls))
	m.focus = paneSource
	y := m.h - 1
	x, _ := find(t, m, "c check", y)
	m.update(keyMsg(mouseAt(MouseLeft, x+2, y))) // on the label: as c
	waitDone(t, m)
	if len(calls) != 1 || calls[0].Mode != Check {
		t.Fatalf("clicking c check: %v", calls)
	}
	x, _ = find(t, m, "tab focus", y)
	m.update(keyMsg(mouseAt(MouseLeft, x, y)))
	if m.focus != paneBottom {
		t.Errorf("clicking tab focus: focus %d", m.focus)
	}
	x, _ = find(t, m, "? help", y)
	m.update(keyMsg(mouseAt(MouseLeft, x, y)))
	if m.modal != modalHelp {
		t.Fatal("clicking ? help did not open the help")
	}
	m.view()
	m.update(keyMsg(mouseAt(MouseLeft, m.w/2, m.h/2))) // anywhere closes it
	if m.modal != modalNone {
		t.Error("a click did not close the help")
	}
	click(t, m, MouseLeft, "▸ bad/") // the target opens the picker
	if m.modal != modalProjects {
		t.Error("clicking the target did not open the picker")
	}
	press(m, KeyEsc)
	x, _ = find(t, m, "q quit", y)
	m.update(keyMsg(mouseAt(MouseLeft, x, y)))
	if !m.quit {
		t.Error("clicking q quit did not quit")
	}
}

func TestClickPicker(t *testing.T) {
	root := workspace(t, testFiles)
	m := mouseModel(t, root, nil)
	press(m, "p")
	click(t, m, MouseLeft, "nested/deep/x/")
	if m.modal != modalNone || m.target.Name(root) != "nested/deep/x/" {
		t.Fatalf("picker click: modal %d target %q", m.modal, m.target.Name(root))
	}
	press(m, "p")
	m.view()
	// Inside the dialog, a click on nothing does nothing; beside it, it
	// closes the picker; the panes below never get the click or the wheel.
	x, y := find(t, m, "Programs in the workspace", 0)
	m.update(keyMsg(mouseAt(MouseLeft, x, y+1)))
	if m.modal != modalProjects {
		t.Fatal("a click inside the picker closed it")
	}
	off := m.exOff
	m.update(keyMsg(mouseAt(MouseWheelDown, 3, 3)))
	if m.exOff != off || m.modal != modalProjects {
		t.Error("the wheel reached the explorer under the picker")
	}
	focus := m.focus
	m.update(keyMsg(mouseAt(MouseLeft, 3, 3)))
	if m.modal != modalNone || m.focus != focus || m.target.Name(root) != "nested/deep/x/" {
		t.Errorf("a click beside the picker: modal %d, focus %d", m.modal, m.focus)
	}
	press(m, "p")
	click(t, m, MouseLeft, "esc close")
	if m.modal != modalNone {
		t.Error("esc close did not close the picker")
	}
}

func TestClickOptions(t *testing.T) {
	root := workspace(t, testFiles)
	var calls []Request
	m := mouseModel(t, root, fakeRun(Result{}, &calls))
	press(m, "o")
	click(t, m, MouseLeft, "Optimization")
	if !m.opts.O0 || m.optCur != optO0 {
		t.Fatalf("Optimization click: %+v, row %d", m.opts, m.optCur)
	}
	click(t, m, MouseLeft, "-x: log as and ld") // the row's hint line belongs to it
	if !m.opts.Commands || m.optCur != optCommands {
		t.Errorf("-x hint click: %+v", m.opts)
	}
	click(t, m, MouseLeft, "bad/bad") // edits the output path
	if !m.editing || m.editPos != len("bad/bad") {
		t.Fatalf("output click: editing %v pos %d", m.editing, m.editPos)
	}
	x, y := find(t, m, "bad/bad", 0)
	m.update(keyMsg(mouseAt(MouseLeft, x+3, y))) // moves the cursor
	press(m, "X")
	if string(m.edit) != "badX/bad" {
		t.Errorf("edit after a click in the field: %q", string(m.edit))
	}
	click(t, m, MouseLeft, "Keep work dir") // applies the edit, as ⏎, and flips -work
	if m.editing || m.opts.Output != "badX/bad" || !m.opts.KeepWork {
		t.Errorf("click beside the field: editing %v, %+v", m.editing, m.opts)
	}
	click(t, m, MouseLeft, "b build")
	waitDone(t, m)
	if m.modal != modalNone || len(calls) != 1 || calls[0].Output != filepath.Join(root, "badX/bad") || !calls[0].Options.O0 {
		t.Errorf("b build click: modal %d, %+v", m.modal, calls)
	}
}

func TestMouseOff(t *testing.T) {
	root := workspace(t, testFiles)
	m := mouseModel(t, root, nil)
	press(m, "m")
	if m.mouseOn {
		t.Fatal("m did not turn the mouse off")
	}
	m.focus = paneSource
	click(t, m, MouseLeft, "▸ hello")
	if m.focus != paneSource {
		t.Error("a click acted with the mouse off")
	}
	press(m, "m")
	if !m.mouseOn {
		t.Error("m did not turn the mouse on")
	}
	m.mouseOK, m.mouseOn = false, false // a terminal without mouse reports
	press(m, "m")
	if m.mouseOn || !strings.Contains(m.note, "No mouse here") {
		t.Errorf("m without support: on %v, note %q", m.mouseOn, m.note)
	}
}

// scripted is the terminal of TestLoopMouseModes: each frame written to it
// sends the next event, as if the user acted after seeing it.
type scripted struct {
	out  bytes.Buffer
	m    *model
	next []any
}

func (w *scripted) Write(b []byte) (int, error) {
	w.out.Write(b)
	if len(w.next) > 0 {
		w.m.events <- w.next[0]
		w.next = w.next[1:]
	}
	return len(b), nil
}

// TestLoopMouseModes checks the sequences loop writes: mouse reports on
// with the first frame, off when m turns them off, and on again.
func TestLoopMouseModes(t *testing.T) {
	root := workspace(t, testFiles)
	m := newTestModel(t, root, nil)
	m.mouseOK, m.mouseOn = true, true
	w := &scripted{m: m, next: []any{keyMsg(runeKey('m')), keyMsg(runeKey('m')), keyMsg(runeKey('q'))}}
	if err := loop(m, w, Color256); err != nil {
		t.Fatal(err)
	}
	o := w.out.String()
	var seqs []string
	for {
		on, off := strings.Index(o, mouseOnSeq), strings.Index(o, mouseOffSeq)
		switch {
		case on < 0 && off < 0:
			if want := []string{"on", "off", "on"}; !reflect.DeepEqual(seqs, want) {
				t.Errorf("mouse modes %v, want %v", seqs, want)
			}
			if !strings.HasPrefix(leaveSeq, mouseOffSeq) {
				t.Error("leaving does not turn mouse reports off")
			}
			return
		case off < 0 || (on >= 0 && on < off):
			seqs, o = append(seqs, "on"), o[on+len(mouseOnSeq):]
		default:
			seqs, o = append(seqs, "off"), o[off+len(mouseOffSeq):]
		}
	}
}

// TestFooterNote checks that a long note is cut short instead of drawn
// over the key hints, which a click must still reach.
func TestFooterNote(t *testing.T) {
	root := workspace(t, testFiles)
	m := mouseModel(t, root, nil)
	m.notify(strings.Repeat("a very long note ", 10), stMuted)
	line := m.view().Line(m.h - 1)
	if !strings.Contains(line, "b build") || !strings.HasSuffix(strings.TrimSpace(line), "…") {
		t.Errorf("footer %q", line)
	}
}
