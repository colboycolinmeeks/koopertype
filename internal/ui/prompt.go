// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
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
