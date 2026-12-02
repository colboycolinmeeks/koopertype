package ui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
)

// prompt is a boxed one-line question.
type prompt struct {
	a      *App
	label  string
	text   []rune
	fresh  bool // typing replaces the suggested text
	accept func(string)
}

func (a *App) ask(label, text string, accept func(string)) {
	a.push(&prompt{a: a, label: label, text: []rune(text), fresh: text != "", accept: accept})
}

func (p *prompt) draw() {
	w := min(p.a.w-4, 76)
	if w < 20 {
		w = p.a.w
	}
	x, y := (p.a.w-w)/2, 2
	if y+3 > p.a.h {
		y = 0
	}
	p.a.box(x, y, w, 3, p.label)
	p.a.fill(x+2, y+1, w-4, 1, styleInput)
	end := p.a.put(x+2, y+1, fitLeft(string(p.text), w-5), styleInput)
	p.a.scr.ShowCursor(end, y+1)
}

func (p *prompt) key(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		p.a.pop()
	case tcell.KeyEnter:
		p.a.pop()
		p.accept(string(p.text))
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(p.text) > 0 {
			p.text = p.text[:len(p.text)-1]
		}
	case tcell.KeyCtrlU:
		p.text = nil
	case tcell.KeyRune:
		if p.fresh {
			p.text = nil
		}
		p.text = append(p.text, ev.Rune())
	}
	p.fresh = false
}

func (p *prompt) mouse(ev *tcell.EventMouse) {
	if p.a.pressed(ev, tcell.Button1) {
		p.a.pop()
	}
}

const helpText = "" +
	"`Moving`\n" +
	"  ↑ ↓ ← → PgUp PgDn    scroll (also the mouse wheel)\n" +
	"  Home / End           start / end of the file\n" +
	"  g  or  Ctrl-G        go to a line\n" +
	"\n" +
	"`Searching`\n" +
	"  /  or  Ctrl-F        find text (a capital matches case)\n" +
	"  n / N  or  F3        next / previous match\n" +
	"\n" +
	"`Copying`\n" +
	"  drag, double-click   select with the mouse\n" +
	"  Shift+arrows         select with the keyboard\n" +
	"  v / V                mark characters / whole lines\n" +
	"  a  or  Ctrl-A        select everything\n" +
	"  c  or  Ctrl-C        copy to the clipboard (also right-click)\n" +
	"\n" +
	"`Display`\n" +
	"  Tab                  formatted view / file as it is\n" +
	"  w                    wrap long lines\n" +
	"  l                    line numbers\n" +
	"  o  or  Backspace     open another file\n" +
	"  r                    reload the file\n" +
	"\n" +
	"  Esc                  quit, or back to the file list\n" +
	"  q  or  F10           quit"

// help is the list of keys.
type help struct {
	a   *App
	top int
}

func (h *help) lines() []string { return strings.Split(helpText, "\n") }

func (h *help) draw() {
	lines := h.lines()
	bw, bh := min(68, h.a.w), min(len(lines)+2, h.a.h)
	x, y := (h.a.w-bw)/2, (h.a.h-bh)/2
	h.a.box(x, y, bw, bh, "KooperType help")
	h.top = max(min(h.top, len(lines)-(bh-2)), 0)
	for i := range bh - 2 {
		s := lines[h.top+i]
		switch {
		case strings.HasPrefix(s, "`"):
			h.a.put(x+2, y+1+i, strings.Trim(s, "`"), styleTitle)
		case strings.HasPrefix(s, "  "):
			// The keys are the first 23 columns.
			r := []rune(s)
			n := min(23, len(r))
			end := h.a.put(x+2, y+1+i, fit(string(r[:n]), bw-4), styleTitle)
			h.a.put(end, y+1+i, fit(string(r[n:]), x+bw-2-end), styleText)
		}
	}
}

func (h *help) key(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyDown:
		h.top++
	case tcell.KeyUp:
		h.top--
	default:
		h.a.pop()
	}
}

func (h *help) mouse(ev *tcell.EventMouse) {
	switch {
	case ev.Buttons()&tcell.WheelDown != 0:
		h.top++
	case ev.Buttons()&tcell.WheelUp != 0:
		h.top--
	case h.a.pressed(ev, tcell.Button1):
		h.a.pop()
	}
}
