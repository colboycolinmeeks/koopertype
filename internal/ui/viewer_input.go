// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/format"
	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

func (v *viewer) key(ev *tcell.EventKey) {
	v.message, v.greet = "", false
	k := ev.Key()
	marking := v.mark == markChars || v.mark == markLines
	if marking && v.moveCaret(k) {
		return
	}
	if ev.Modifiers()&tcell.ModShift != 0 && k != tcell.KeyRune {
		if v.mark == markNone {
			v.startMark(markShift)
		}
		if v.moveCaret(k) {
			return
		}
	}
	switch k {
	case tcell.KeyEscape:
		// Back to where the user came from: the file list, or the shell.
		if v.a.fromList() {
			v.a.backToList()
			return
		}
		v.a.quit = true
	case tcell.KeyF10:
		v.a.quit = true
	case tcell.KeyUp:
		v.top--
	case tcell.KeyDown:
		v.top++
	case tcell.KeyLeft:
		v.left -= 8
	case tcell.KeyRight:
		if v.rows == nil {
			v.left += 8
		}
	case tcell.KeyPgUp, tcell.KeyCtrlB:
		v.top -= v.height()
	case tcell.KeyPgDn:
		v.top += v.height()
	case tcell.KeyHome:
		v.top, v.left = 0, 0
	case tcell.KeyEnd:
		v.top = v.numRows()
	case tcell.KeyEnter:
		if marking {
			v.copySelection()
		} else {
			v.top++
		}
	case tcell.KeyCtrlC:
		v.copySelection()
	case tcell.KeyCtrlA:
		v.selectAll()
	case tcell.KeyCtrlF, tcell.KeyF7:
		v.askSearch()
	case tcell.KeyCtrlG:
		v.askLine()
	case tcell.KeyF3:
		v.find(true)
	case tcell.KeyTab, tcell.KeyF2:
		v.toggleSource()
	case tcell.KeyF1:
		v.a.showHelp()
	case tcell.KeyF5:
		v.reload()
	case tcell.KeyBackspace, tcell.KeyBackspace2, tcell.KeyCtrlO:
		v.browse()
	case tcell.KeyRune:
		v.typed(ev.Rune())
	}
	v.clamp()
}

func (v *viewer) typed(r rune) {
	switch r {
	case 'q', 'Q':
		v.a.quit = true
	case ' ':
		v.top += v.height()
	case 'b':
		v.top -= v.height()
	case 'c', 'y':
		v.copySelection()
	case 'a':
		v.selectAll()
	case 'v', 'V':
		m := markChars
		if r == 'V' {
			m = markLines
		}
		if v.mark == m {
			v.mark = markNone
		} else if v.mark == markNone {
			v.startMark(m)
		} else {
			v.mark = m // keep what is selected already
		}
	case '/':
		v.askSearch()
	case 'n':
		v.find(true)
	case 'N':
		v.find(false)
	case 'g', ':':
		v.askLine()
	case 'w':
		v.wrap = !v.wrap
		v.relayout()
		v.say("Wrap %s", onOff(v.wrap))
	case 'l':
		v.nums = !v.nums
		v.resized()
		v.say("Line numbers %s", onOff(v.nums))
	case 'o':
		v.browse()
	case 'r':
		v.reload()
	case 'm':
		v.a.SetMono(!v.a.mono)
		v.say("Black and white %s", onOff(v.a.mono))
	case '?', 'h':
		v.a.showHelp()
	}
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func (v *viewer) selectAll() {
	last := len(v.view.Lines) - 1
	v.anchor, v.caret, v.mark = pos{}, pos{last, len(v.view.Lines[last].Text)}, markShift
	v.say("Everything selected: press c to copy")
}

func (v *viewer) toggleSource() {
	if v.fmt == format.Plain {
		v.say("Plain text has no other view")
		return
	}
	v.source = !v.source
	v.render()
}

func (v *viewer) browse() {
	if v.a.fromList() {
		v.a.backToList()
		return
	}
	dir := "."
	if v.file.Path != "" {
		dir = filepath.Dir(v.file.Path)
	}
	b := newBrowser(v.a, dir)
	for i, e := range b.list {
		if e.name == v.file.Name {
			b.sel = i
		}
	}
	v.a.push(b)
}

func (v *viewer) reload() {
	if v.file.Path == "" {
		v.fail("This text did not come from a file")
		return
	}
	f, err := textfile.Load(v.file.Path)
	if err != nil {
		v.fail("%v", err)
		return
	}
	v.file = f
	v.say("Reloaded")
	v.render()
}

func (v *viewer) askLine() {
	v.a.ask("Go to line:", "", func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			v.fail("Not a line number: %s", s)
			return
		}
		v.gotoLine(n)
		v.clamp()
	})
}

// gotoLine shows line n, by the numbers on screen, at the top.
func (v *viewer) gotoLine(n int) {
	line := min(n-1, len(v.view.Lines)-1)
	if v.view.SourceNumbers {
		line = v.view.FindSource(n)
	}
	v.caret = pos{max(line, 0), 0}
	v.top, v.left = v.rowOf(v.caret), 0
}

func (v *viewer) mouse(ev *tcell.EventMouse) {
	x, y := ev.Position()
	b := ev.Buttons()
	switch {
	case b&tcell.WheelUp != 0:
		v.top -= 3
	case b&tcell.WheelDown != 0:
		v.top += 3
	case b&tcell.WheelLeft != 0:
		v.left -= 4
	case b&tcell.WheelRight != 0:
		if v.rows == nil {
			v.left += 4
		}
	case v.a.pressed(ev, tcell.Button2):
		v.message = ""
		v.copySelection()
	case v.a.pressed(ev, tcell.Button1):
		if y < 1 || y > v.height() {
			return
		}
		v.message = ""
		p := v.posAt(x, y)
		v.anchor, v.caret, v.mark = p, p, markShift
		switch {
		case v.a.click.n == 2:
			s, e := wordAt(v.view.Lines[p.line].Text, p.off)
			v.anchor.off, v.caret.off = s, e
		case v.a.click.n >= 3:
			v.anchor.off, v.caret.off = 0, len(v.view.Lines[p.line].Text)
		default:
			v.dragging = true
		}
	case b&tcell.Button1 != 0 && v.dragging:
		// Dragging past the top or bottom scrolls.
		if y < 1 {
			v.top--
		} else if y > v.height() {
			v.top++
		}
		v.clamp()
		v.caret = v.posAt(x, y)
	case b == tcell.ButtonNone && v.dragging:
		v.dragging = false
		if v.anchor == v.caret {
			v.mark = markNone
		}
	}
	v.clamp()
}
