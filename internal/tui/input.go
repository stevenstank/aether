package tui

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// KeyCode names a key that is not a printable character.
type KeyCode int

const (
	KeyRune KeyCode = iota // a printable character, in Key.Rune
	KeyEnter
	KeyEsc
	KeyTab
	KeyBacktab
	KeyBackspace
	KeyDelete
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyHome
	KeyEnd
	KeyPgUp
	KeyPgDn
	KeyCtrl  // a control key, Ctrl and the letter in Key.Rune
	KeyMouse // a mouse event, in Key.Mouse
)

// A Key is one key press, or one mouse event.
type Key struct {
	Code  KeyCode
	Rune  rune
	Mouse Mouse
}

// MouseButton is what a mouse event did.
type MouseButton int

const (
	MouseLeft MouseButton = iota
	MouseMiddle
	MouseRight
	MouseWheelUp
	MouseWheelDown
	MouseOther // a release, a motion, or another button: dropped
)

// A Mouse is a press of a button or a turn of the wheel at a cell, with
// X and Y from 0.
type Mouse struct {
	Button MouseButton
	X, Y   int
}

// mouseButton decodes the button code of xterm's mouse reports. Releases
// and motions carry no action: the TUI acts when a button goes down.
func mouseButton(code int, release bool) MouseButton {
	if release || code&32 != 0 { // 32: motion
		return MouseOther
	}
	switch code &^ (4 | 8 | 16) { // shift, alt, ctrl
	case 0:
		return MouseLeft
	case 1:
		return MouseMiddle
	case 2:
		return MouseRight
	case 64:
		return MouseWheelUp
	case 65:
		return MouseWheelDown
	}
	return MouseOther
}

// mouseKey returns the key of a mouse report, or the zero Key, which is
// dropped, for one without an action.
func mouseKey(code, x, y int, release bool) Key {
	b := mouseButton(code, release)
	if b == MouseOther {
		return Key{}
	}
	return Key{Code: KeyMouse, Mouse: Mouse{Button: b, X: x - 1, Y: y - 1}}
}

func runeKey(r rune) Key { return Key{Code: KeyRune, Rune: r} }

// csiFinal are the keys of the sequences ESC [ X and ESC O X.
var csiFinal = map[byte]KeyCode{
	'A': KeyUp, 'B': KeyDown, 'C': KeyRight, 'D': KeyLeft,
	'H': KeyHome, 'F': KeyEnd, 'Z': KeyBacktab,
}

// csiTilde are the keys of the sequences ESC [ N ~.
var csiTilde = map[string]KeyCode{
	"1": KeyHome, "7": KeyHome, "4": KeyEnd, "8": KeyEnd,
	"3": KeyDelete, "5": KeyPgUp, "6": KeyPgDn,
}

// parseKeys decodes the bytes of one read from the terminal. The terminal
// sends an escape sequence in one write, so an ESC that ends the input, or
// that no known sequence follows, is the Esc key. Unknown sequences are
// dropped whole.
func parseKeys(b []byte) []Key {
	var keys []Key
	for len(b) > 0 {
		c := b[0]
		switch {
		case c == 0x1b:
			k, n := parseEscape(b)
			if k.Code != KeyRune || k.Rune != 0 {
				keys = append(keys, k)
			}
			b = b[n:]
			continue
		case c == '\r' || c == '\n':
			keys = append(keys, Key{Code: KeyEnter})
		case c == '\t':
			keys = append(keys, Key{Code: KeyTab})
		case c == 0x7f || c == 0x08:
			keys = append(keys, Key{Code: KeyBackspace})
		case c < 0x20:
			keys = append(keys, Key{Code: KeyCtrl, Rune: rune('a' + c - 1)})
		default:
			r, n := utf8.DecodeRune(b)
			if r != utf8.RuneError || n > 1 {
				keys = append(keys, runeKey(r))
			}
			b = b[n:]
			continue
		}
		b = b[1:]
	}
	return keys
}

// parseEscape decodes the sequence at the start of b, which begins with ESC,
// and returns its key and length. The zero Key means the sequence is unknown.
func parseEscape(b []byte) (Key, int) {
	if len(b) == 1 || (b[1] != '[' && b[1] != 'O') {
		return Key{Code: KeyEsc}, 1
	}
	// CSI: parameter bytes 0x30-0x3f, then a final byte 0x40-0x7e.
	i := 2
	for i < len(b) && b[i] >= 0x30 && b[i] <= 0x3f {
		i++
	}
	if i == len(b) {
		return Key{Code: KeyEsc}, 1
	}
	final, params := b[i], string(b[2:i])
	n := i + 1
	if b[1] == '[' && (final == 'M' || final == 'm') {
		return parseMouse(b, params, final, n)
	}
	if final == '~' {
		if semi := strings.IndexByte(params, ';'); semi >= 0 {
			params = params[:semi]
		}
		if code, ok := csiTilde[params]; ok {
			return Key{Code: code}, n
		}
		return Key{}, n
	}
	if code, ok := csiFinal[final]; ok {
		return Key{Code: code}, n
	}
	return Key{}, n
}

// parseMouse decodes a mouse report: SGR's ESC [ < b ; x ; y M (press) or
// m (release), which mode 1006 selects, or, from a terminal without it,
// X10's ESC [ M and three bytes, each a value plus 32. A report that does
// not decode is dropped whole.
func parseMouse(b []byte, params string, final byte, n int) (Key, int) {
	if params == "" && final == 'M' { // X10
		if len(b) < n+3 {
			return Key{}, len(b)
		}
		c, x, y := int(b[n])-32, int(b[n+1])-32, int(b[n+2])-32
		if c < 0 || x < 1 || y < 1 {
			return Key{}, n + 3
		}
		return mouseKey(c, x, y, c&3 == 3 && c < 64), n + 3
	}
	f := strings.Split(strings.TrimPrefix(params, "<"), ";")
	if !strings.HasPrefix(params, "<") || len(f) != 3 {
		return Key{}, n
	}
	var v [3]int
	for i, s := range f {
		x, err := strconv.Atoi(s)
		if err != nil || x < 0 {
			return Key{}, n
		}
		v[i] = x
	}
	if v[1] < 1 || v[2] < 1 {
		return Key{}, n
	}
	return mouseKey(v[0], v[1], v[2], final == 'm'), n
}
