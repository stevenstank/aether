package tui

// Mouse support. The view records, as it draws each frame, the zones a
// click or the wheel acts on, so what the mouse hits is always what is on
// the screen. Each action is the keyboard's: a click on a row selects it
// and does what ⏎ does there, a click on a tab or a key hint does what its
// key does, and the wheel scrolls the list under it.

// Escape sequences that turn on reports of button presses and the wheel
// (mode 1000) in SGR's encoding (mode 1006), and off again. A terminal
// without 1006 sends X10's encoding, which parseMouse also decodes; one
// without mouse reports ignores them, and the keyboard works as before.
const (
	mouseOnSeq  = "\x1b[?1000h\x1b[?1006h"
	mouseOffSeq = "\x1b[?1006l\x1b[?1000l"
)

// wheelLines is how far one notch of the wheel scrolls.
const wheelLines = 3

// mouseSupported decides from the environment whether to ask for mouse
// reports: not when AETHER_TUI_MOUSE is 0 or off, nor on the Linux
// console, whose mouse is gpm's and not the terminal's.
func mouseSupported(getenv func(string) string) bool {
	switch getenv("AETHER_TUI_MOUSE") {
	case "0", "off", "false", "no":
		return false
	}
	return getenv("TERM") != "linux"
}

// A zone is a part of the screen that clicks, the wheel, or both act on.
// A nil handler lets the event through to the zones below.
type zone struct {
	r     rect
	click func(Mouse)
	wheel func(lines int) // lines > 0 scrolls down
}

func (r rect) contains(x, y int) bool {
	return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h
}

// on adds a zone above those added before it in this frame.
func (m *model) on(r rect, click func(Mouse), wheel func(int)) {
	m.zones = append(m.zones, zone{r, click, wheel})
}

func blockClick(Mouse) {}
func blockWheel(int)   {}

// mouse applies a mouse event to the topmost zone under it that handles it.
// The event loop applies every pending event before it draws, so if an
// earlier one changed the model, the zones are drawn again first: a zone
// never acts on a row that is gone.
func (m *model) mouse(e Mouse) {
	if !m.mouseOn {
		return
	}
	if m.stale {
		m.view()
	}
	for i := len(m.zones) - 1; i >= 0; i-- {
		z := m.zones[i]
		if !z.r.contains(e.X, e.Y) {
			continue
		}
		switch e.Button {
		case MouseWheelUp, MouseWheelDown:
			if z.wheel == nil {
				continue
			}
			d := wheelLines
			if e.Button == MouseWheelUp {
				d = -d
			}
			z.wheel(d)
			return
		case MouseLeft, MouseRight:
			if z.click == nil {
				continue
			}
			z.click(e)
			return
		}
		return // the middle button does nothing
	}
}

// scrollList scrolls a list of n rows, h in view from *off, by d rows, and
// keeps the selection *cur in view, as a pager does.
func scrollList(off, cur *int, n, h, d int) {
	if h <= 0 || n == 0 {
		return
	}
	*off = clamp(*off+d, 0, max(0, n-h))
	*cur = clamp(*cur, *off, min(n-1, *off+h-1))
}

// toggleMouse turns mouse reports off, so that the terminal selects text,
// or on again.
func (m *model) toggleMouse() {
	if !m.mouseOK {
		m.notify("No mouse here (AETHER_TUI_MOUSE or TERM)", stMuted)
		return
	}
	m.mouseOn = !m.mouseOn
	if m.mouseOn {
		m.notify("Mouse on · m: off, to select text", stMuted)
	} else {
		m.notify("Mouse off · the terminal selects text", stMuted)
	}
}
