// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/version"
)

// keyCols is the width of the key column on the help screen.
const keyCols = 23

func helpLines() []string {
	return []string{
		"`KooperType " + version.String() + "`",
		"  N                    what's new in this version",
		"  A                    about: version and build",
		"",
		"`Moving`",
		"  ↑ ↓ ← → PgUp PgDn    scroll (also the mouse wheel)",
		"  Home / End           start / end of the file",
		"  g  or  Ctrl-G        go to a line",
		"",
		"`Searching`",
		"  /  or  Ctrl-F        find text (a capital matches case)",
		"  n / N  or  F3        next / previous match",
		"",
		"`Copying`",
		"  drag, double-click   select with the mouse",
		"  Shift+arrows         select with the keyboard",
		"  v / V                mark characters / whole lines",
		"  a  or  Ctrl-A        select everything",
		"  c  or  Ctrl-C        copy to the clipboard (also right-click)",
		"",
		"`Display`",
		"  Tab                  formatted view / file as it is",
		"  w                    wrap long lines",
		"  l                    line numbers",
		"  m                    black and white / colour",
		"  o  or  Backspace     open another file",
		"  r                    reload the file",
		"",
		"`File list`",
		"  type                 filter the list",
		"  ← or Backspace       up a folder",
		"  ~  /  .              home, root, hidden files",
		"",
		"  Esc                  quit, or back to the file list",
		"  q  or  F10           quit",
	}
}

// textWindow is a boxed, scrolling page of text: the help, What's new and
// About screens. Text between backquotes is highlighted. Any key it doesn't
// use closes it.
type textWindow struct {
	a     *App
	title string
	lines []string
	width int  // preferred width of the box
	keys  bool // the first keyCols columns of indented lines are keys
	top   int
	more  map[rune]func() // extra keys, such as N for What's new
}

func (a *App) showHelp() {
	t := &textWindow{a: a, title: "KooperType help", lines: helpLines(), width: 68, keys: true}
	t.more = map[rune]func(){
		'n': a.showWhatsNew, 'N': a.showWhatsNew,
		'a': a.showAbout, 'A': a.showAbout,
	}
	a.push(t)
}

func (a *App) showWhatsNew() {
	a.push(&textWindow{a: a, title: "What's new in KooperType " + version.Version, lines: version.WhatsNew(), width: 80})
}

func (a *App) showAbout() {
	a.push(&textWindow{a: a, title: "About KooperType", lines: version.Report(true), width: 78})
}

func (t *textWindow) rect() (x, y, w, h int) {
	w, h = min(t.width, t.a.w), min(len(t.lines)+2, t.a.h)
	return (t.a.w - w) / 2, (t.a.h - h) / 2, w, h
}

func (t *textWindow) draw() {
	x, y, w, h := t.rect()
	t.a.box(x, y, w, h, t.title)
	t.top = max(min(t.top, len(t.lines)-(h-2)), 0)
	for i := range h - 2 {
		s, ly := t.lines[t.top+i], y+1+i
		lx, end := x+2, x+w-2
		if t.keys && strings.HasPrefix(s, "  ") {
			r := []rune(s)
			n := min(keyCols, len(r))
			lx = t.a.put(lx, ly, fit(string(r[:n]), max(end-lx, 0)), styleTitle)
			s = string(r[n:])
		}
		hot := false
		for _, part := range splitTicks(s) {
			style := styleText
			if hot {
				style = styleTitle
			}
			lx = t.a.put(lx, ly, fit(part, max(end-lx, 0)), style)
			hot = !hot
		}
	}
	if len(t.lines) > h-2 && w >= 14 {
		t.a.put(x+w-10, y+h-1, " ↑↓ more ", styleTitle)
	}
}

func (t *textWindow) key(ev *tcell.EventKey) {
	_, _, _, h := t.rect()
	switch ev.Key() {
	case tcell.KeyDown:
		t.top++
	case tcell.KeyUp:
		t.top--
	case tcell.KeyPgDn:
		t.top += h - 2
	case tcell.KeyPgUp:
		t.top -= h - 2
	case tcell.KeyHome:
		t.top = 0
	case tcell.KeyEnd:
		t.top = len(t.lines)
	case tcell.KeyRune:
		if f := t.more[ev.Rune()]; f != nil {
			f()
			return
		}
		t.a.pop()
	default:
		t.a.pop()
	}
	t.top = max(t.top, 0)
}

func (t *textWindow) mouse(ev *tcell.EventMouse) {
	switch {
	case ev.Buttons()&tcell.WheelDown != 0:
		t.top++
	case ev.Buttons()&tcell.WheelUp != 0:
		t.top = max(t.top-1, 0)
	case t.a.pressed(ev, tcell.Button1):
		t.a.pop()
	}
}
