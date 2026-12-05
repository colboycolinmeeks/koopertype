// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package ui is the terminal interface: the file viewer, the file browser and
// the dialogs on top of them.
package ui

import (
	"os"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/clip"
	"github.com/colboycolinmeeks/koopertype/internal/format"
	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

// layer is something on screen that takes input. The topmost one gets it.
type layer interface {
	draw()
	key(ev *tcell.EventKey)
	mouse(ev *tcell.EventMouse)
}

// App owns the screen.
type App struct {
	scr    tcell.Screen
	w, h   int
	layers []layer
	viewer *viewer
	force  *format.Format // set by a switch such as -json
	mono   bool           // black and white instead of colours
	quit   bool
	copyTo func(string) bool
	lastB  tcell.ButtonMask
	click  struct {
		at   time.Time
		x, y int
		n    int
	}
}

// New returns an App drawing on scr, which must be initialised.
func New(scr tcell.Screen, force *format.Format) *App {
	a := &App{scr: scr, force: force, copyTo: clip.Copy}
	a.w, a.h = scr.Size()
	// Without colours (NO_COLOR, or a monochrome terminal) the colour theme
	// would lose the selection and the bars, so use black and white.
	a.SetMono(scr.Colors() < 8 || os.Getenv("NO_COLOR") != "")
	scr.EnableMouse(tcell.MouseButtonEvents | tcell.MouseDragEvents)
	return a
}

// SetMono switches between black and white and the usual colours.
func (a *App) SetMono(on bool) {
	a.mono = on
	if on {
		useMono()
	} else {
		useColour()
	}
	a.scr.SetStyle(styleText)
}

// Show displays a file, starting at the given line if it is above zero. If the
// program started with the file list, that stays underneath to go back to.
func (a *App) Show(f *textfile.File, line int) {
	if a.viewer != nil {
		a.viewer.closed = true
	}
	first := a.viewer == nil && len(a.layers) == 0
	a.viewer = newViewer(a, f, line)
	// Opened from the command line, the viewer is the opening screen: show
	// the version until the first key.
	a.viewer.greet = first
	if a.fromList() {
		a.layers = []layer{a.layers[0], a.viewer}
	} else {
		a.layers = []layer{a.viewer}
	}
}

// fromList reports whether the program started with the file list rather than
// with a file.
func (a *App) fromList() bool {
	if len(a.layers) == 0 {
		return false
	}
	_, ok := a.layers[0].(*browser)
	return ok
}

// backToList closes the file being viewed and returns to the list it was
// picked from.
func (a *App) backToList() {
	a.viewer.closed = true
	a.viewer = nil
	a.layers = a.layers[:1]
	a.layers[0].(*browser).refresh()
}

// Browse opens the file browser.
func (a *App) Browse(dir string) { a.push(newBrowser(a, dir)) }

// Run handles input until the user quits.
func (a *App) Run() {
	for !a.quit {
		a.draw()
		ev := a.scr.PollEvent()
		if ev == nil {
			return
		}
		a.handle(ev)
	}
}

func (a *App) handle(ev tcell.Event) {
	if len(a.layers) == 0 {
		a.quit = true
		return
	}
	top := a.layers[len(a.layers)-1]
	switch ev := ev.(type) {
	case *tcell.EventResize:
		a.w, a.h = ev.Size()
		a.scr.Sync()
		if a.viewer != nil {
			a.viewer.resized()
		}
	case *tcell.EventInterrupt:
		if r, ok := ev.Data().(rendered); ok {
			r.v.accept(r)
		}
	case *tcell.EventKey:
		top.key(ev)
	case *tcell.EventMouse:
		a.countClicks(ev)
		top.mouse(ev)
		a.lastB = ev.Buttons()
	}
}

// pressed reports whether a button has just gone down (rather than being held
// during a drag).
func (a *App) pressed(ev *tcell.EventMouse, b tcell.ButtonMask) bool {
	return ev.Buttons()&b != 0 && a.lastB&b == 0
}

func (a *App) countClicks(ev *tcell.EventMouse) {
	if !a.pressed(ev, tcell.Button1) {
		return
	}
	x, y := ev.Position()
	if x == a.click.x && y == a.click.y && ev.When().Sub(a.click.at) < 400*time.Millisecond {
		a.click.n++
	} else {
		a.click.n = 1
	}
	a.click.x, a.click.y, a.click.at = x, y, ev.When()
}

func (a *App) push(l layer) { a.layers = append(a.layers, l) }

// pop closes the top layer. Closing the last one quits.
func (a *App) pop() {
	a.layers = a.layers[:len(a.layers)-1]
	if len(a.layers) == 0 {
		a.quit = true
	}
}

func (a *App) draw() {
	a.scr.HideCursor()
	a.scr.SetCursorStyle(tcell.CursorStyleSteadyUnderline, cursorWhite)
	a.fill(0, 0, a.w, a.h, styleText)
	for _, l := range a.layers {
		l.draw()
	}
	a.scr.Show()
}

// copyText puts text on the clipboard, through the terminal if need be.
func (a *App) copyText(s string) {
	if !a.copyTo(s) {
		a.scr.SetClipboard([]byte(s))
	}
}

func (a *App) fill(x, y, w, h int, style tcell.Style) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			a.scr.SetContent(i, j, ' ', nil, style)
		}
	}
}

// cell draws one character cluster.
func (a *App) cell(x, y int, c cluster, style tcell.Style) {
	if c.text == "" {
		for i := range c.w {
			a.scr.SetContent(x+i, y, ' ', nil, style)
		}
		return
	}
	a.scr.Put(x, y, c.text, style)
}

// put draws s and returns the column after it.
func (a *App) put(x, y int, s string, style tcell.Style) int {
	return x + walk(s, 0, len(s), func(c cluster) bool {
		a.cell(x+c.col, y, c, style)
		return true
	})
}

// box draws a frame with a title and clears its inside.
func (a *App) box(x, y, w, h int, title string) {
	a.fill(x, y, w, h, styleText)
	for i := x + 1; i < x+w-1; i++ {
		a.scr.SetContent(i, y, '═', nil, styleText)
		a.scr.SetContent(i, y+h-1, '═', nil, styleText)
	}
	for j := y + 1; j < y+h-1; j++ {
		a.scr.SetContent(x, j, '║', nil, styleText)
		a.scr.SetContent(x+w-1, j, '║', nil, styleText)
	}
	a.scr.SetContent(x, y, '╔', nil, styleText)
	a.scr.SetContent(x+w-1, y, '╗', nil, styleText)
	a.scr.SetContent(x, y+h-1, '╚', nil, styleText)
	a.scr.SetContent(x+w-1, y+h-1, '╝', nil, styleText)
	if title != "" {
		a.put(x+2, y, " "+fit(title, w-6)+" ", styleTitle)
	}
}

// bar draws a full-width bar with text at both ends. Text between backquotes
// is highlighted.
func (a *App) bar(y int, left, right string, style, hot tcell.Style) {
	a.fill(0, y, a.w, 1, style)
	x, on := 1, false
	for _, part := range splitTicks(left) {
		s := style
		if on {
			s = hot
		}
		x = a.put(x, y, part, s)
		on = !on
	}
	if right != "" {
		right = fitLeft(right, a.w-2)
		rx := a.w - width(right) - 1
		if x >= rx { // the right side wins
			a.fill(max(rx-1, 0), y, a.w-max(rx-1, 0), 1, style)
		}
		a.put(rx, y, right, style)
	}
}

func splitTicks(s string) []string {
	var out []string
	start := 0
	for i := range len(s) {
		if s[i] == '`' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
