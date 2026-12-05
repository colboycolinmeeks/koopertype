// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
)

// selection returns the selected range, in order.
func (v *viewer) selection() (from, to pos, ok bool) {
	if v.mark == markNone {
		return
	}
	from, to = v.anchor, v.caret
	if to.before(from) {
		from, to = to, from
	}
	if v.mark == markLines {
		// Includes the last line's end.
		return pos{from.line, 0}, pos{to.line, len(v.view.Lines[to.line].Text) + 1}, true
	}
	return from, to, from != to
}

func (v *viewer) clearSelection() { v.mark, v.dragging = markNone, false }

func (v *viewer) selectedText() string {
	from, to, ok := v.selection()
	if !ok {
		return ""
	}
	var sb strings.Builder
	for i := from.line; i <= to.line; i++ {
		s := v.view.Lines[i].Text
		a, b := 0, len(s)
		if i == from.line {
			a = from.off
		}
		if i == to.line {
			b = to.off
		}
		sb.WriteString(s[min(a, len(s)):min(b, len(s))])
		if b > len(s) || i < to.line {
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

func (v *viewer) copySelection() {
	s := v.selectedText()
	if s == "" {
		v.fail("Nothing selected: drag, Shift+arrows or v to select, a for everything")
		return
	}
	v.a.copyText(s)
	if n := strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1; n > 1 {
		v.say("Copied %d lines to the clipboard", n)
	} else {
		v.say("Copied %d characters to the clipboard", len([]rune(s)))
	}
	if v.mark == markChars || v.mark == markLines {
		v.mark = markNone
	}
}

// startMark begins a selection at the caret, or at the top of the screen when
// the caret is somewhere else.
func (v *viewer) startMark(m markMode) {
	if !v.validCaret() {
		v.caret = v.posAt(v.gutter(), 1)
	}
	v.anchor, v.mark = v.caret, m
}

func (v *viewer) validCaret() bool {
	if v.caret.line >= len(v.view.Lines) || v.caret.off > len(v.view.Lines[v.caret.line].Text) {
		return false
	}
	_, _, ok := v.screenPos(v.caret)
	return ok
}

// moveCaret moves the selection end for a movement key.
func (v *viewer) moveCaret(k tcell.Key) bool {
	p := v.caret
	s := v.view.Lines[p.line].Text
	i := v.rowOf(p)
	r := v.rowAt(i)
	col := walk(s, r.start, p.off, func(cluster) bool { return true })
	vertical := func(n int) { p = v.posInRow(max(min(i+n, v.numRows()-1), 0), col) }
	switch k {
	case tcell.KeyLeft:
		if p.off > 0 {
			p.off = prevOff(s, p.off)
		} else if p.line > 0 {
			p.line--
			p.off = len(v.view.Lines[p.line].Text)
		}
	case tcell.KeyRight:
		if p.off < len(s) {
			p.off = nextOff(s, p.off)
		} else if p.line < len(v.view.Lines)-1 {
			p = pos{p.line + 1, 0}
		}
	case tcell.KeyUp:
		vertical(-1)
	case tcell.KeyDown:
		vertical(1)
	case tcell.KeyPgUp:
		vertical(-v.height())
	case tcell.KeyPgDn:
		vertical(v.height())
	case tcell.KeyHome:
		p.off = 0
	case tcell.KeyEnd:
		p.off = len(s)
	default:
		return false
	}
	v.caret = p
	v.reveal(p)
	return true
}

// reveal scrolls as little as possible to show p.
func (v *viewer) reveal(p pos) {
	i := v.rowOf(p)
	v.top = max(min(v.top, i), i-v.height()+1)
	r := v.rowAt(i)
	col := walk(v.view.Lines[r.line].Text, r.start, min(p.off, r.end), func(cluster) bool { return true })
	if col < v.left {
		v.left = col
	} else if col >= v.left+v.textWidth() {
		v.left = col - v.textWidth() + 1
	}
	if v.rows != nil {
		v.left = 0
	}
}
