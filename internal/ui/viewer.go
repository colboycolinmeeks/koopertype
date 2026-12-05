// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/format"
	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

// pos is a place in the view: a line and a byte offset in it.
type pos struct{ line, off int }

func (p pos) before(q pos) bool {
	return p.line < q.line || p.line == q.line && p.off < q.off
}

// row is one screen row: a line, or part of one when wrapping.
type row struct{ line, start, end int }

type markMode int

const (
	markNone  markMode = iota
	markShift          // selecting with Shift+arrows or the mouse
	markChars          // v
	markLines          // V
)

// viewer shows one file.
type viewer struct {
	a      *App
	file   *textfile.File
	fmt    *format.Format
	source bool // show the file as it is, unformatted
	view   *format.View
	rows   []row // only when wrapping; otherwise rows are lines

	top, left int // first row and column on screen
	wrap      bool
	nums      bool

	mark          markMode
	anchor, caret pos
	dragging      bool

	query string // last search
	match *regexp.Regexp

	message string
	greet   bool // show the version in the footer until the first key
	isErr   bool

	gen     int // number of the latest render asked for
	width   int // text width it was rendered for
	pending bool
	closed  bool
	goTo    int // source line to show once rendered, 0 for none
}

// rendered is the result of a background render.
type rendered struct {
	v    *viewer
	gen  int
	view *format.View
}

// renderWait is how long to wait for a file to be formatted before showing it
// unformatted in the meantime.
const renderWait = 150 * time.Millisecond

func newViewer(a *App, f *textfile.File, line int) *viewer {
	v := &viewer{a: a, file: f, fmt: a.force, nums: true}
	if v.fmt == nil {
		v.fmt = format.ForName(f.Name)
	}
	v.goTo = line
	v.view = format.PlainView(f)
	v.render()
	return v
}

// render formats the file, in the background if it takes long.
func (v *viewer) render() {
	v.gen++
	gen, f, file := v.gen, v.fmt, v.file
	v.width = v.textWidth()
	w := v.width
	if v.source || f == format.Plain {
		v.accept(rendered{v, gen, format.PlainView(file)})
		return
	}
	done := make(chan *format.View, 1)
	go func() { done <- f.Render(file, w) }()
	select {
	case view := <-done:
		v.accept(rendered{v, gen, view})
	case <-time.After(renderWait):
		v.pending = true
		scr := v.a.scr
		go func() {
			r := rendered{v, gen, <-done}
			// The queue may be full for a moment while the user is scrolling.
			for scr.PostEvent(tcell.NewEventInterrupt(r)) != nil {
				time.Sleep(20 * time.Millisecond)
			}
		}()
	}
}

// accept switches to a newly rendered view, keeping the place in the file.
func (v *viewer) accept(r rendered) {
	if v.closed || r.gen != v.gen {
		return
	}
	src, atTop := v.view.SourceAt(v.rowAt(v.top).line), v.top == 0
	v.pending = false
	// Colours arriving late mustn't lose what the user has selected already.
	if !sameText(v.view, r.view) {
		v.clearSelection()
	}
	v.view = r.view
	v.layout()
	switch {
	case v.goTo > 0:
		v.gotoLine(v.goTo)
		v.goTo = 0
	case atTop:
		v.top = 0
	default:
		v.top = v.rowOf(pos{v.view.FindSource(src), 0})
	}
	if r.view.Note != "" && !v.source {
		v.say("%s", r.view.Note)
	}
	v.clamp()
}

func sameText(a, b *format.View) bool {
	return slices.EqualFunc(a.Lines, b.Lines, func(x, y format.Line) bool { return x.Text == y.Text })
}

func (v *viewer) resized() {
	if v.fmt.Reflow && !v.source && v.textWidth() != v.width {
		v.render()
		return
	}
	v.relayout()
}

// relayout recomputes the rows, keeping the line at the top where it is.
func (v *viewer) relayout() {
	r := v.rowAt(v.top)
	v.layout()
	v.top = v.rowOf(pos{r.line, r.start})
	v.clamp()
}

func (v *viewer) layout() {
	v.rows = nil
	if !v.wrap {
		return
	}
	v.left = 0
	w := max(v.textWidth(), 1)
	for i := range v.view.Lines {
		s := v.view.Lines[i].Text
		if len(s)*tabWidth <= w { // can't be too wide
			v.rows = append(v.rows, row{i, 0, len(s)})
			continue
		}
		for start := 0; ; {
			end, space := len(s), -1
			walk(s, start, len(s), func(c cluster) bool {
				if c.col+c.w > w {
					end = c.off
					return false
				}
				if t := s[c.off]; t == ' ' || t == '\t' {
					space = c.end()
				}
				return true
			})
			if end < len(s) && space > start {
				end = space
			}
			if end <= start {
				end = nextOff(s, start)
			}
			v.rows = append(v.rows, row{i, start, end})
			if end >= len(s) {
				break
			}
			start = end
		}
	}
}

func (v *viewer) numRows() int {
	if v.rows != nil {
		return len(v.rows)
	}
	return len(v.view.Lines)
}

func (v *viewer) rowAt(i int) row {
	i = max(min(i, v.numRows()-1), 0)
	if v.rows != nil {
		return v.rows[i]
	}
	return row{i, 0, len(v.view.Lines[i].Text)}
}

// rowOf finds the row showing p.
func (v *viewer) rowOf(p pos) int {
	if v.rows == nil {
		return p.line
	}
	i := sort.Search(len(v.rows), func(i int) bool {
		r := v.rows[i]
		return r.line > p.line || r.line == p.line && r.start > p.off
	})
	return max(i-1, 0)
}

func (v *viewer) height() int { return max(v.a.h-2, 1) }

// gutter is the width of the line number column.
func (v *viewer) gutter() int {
	if !v.nums {
		return 0
	}
	n := len(v.view.Lines)
	if v.view.SourceNumbers {
		n = len(v.file.Lines)
	}
	// Formatting may change the number of lines a little; sizing for both
	// keeps the gutter, and so the text width, from jumping about.
	return max(len(strconv.Itoa(n)), len(strconv.Itoa(len(v.file.Lines))), 3) + 1
}

func (v *viewer) textWidth() int { return max(v.a.w-v.gutter(), 1) }

func (v *viewer) clamp() {
	// The end of file marker takes a row of its own.
	v.top = max(min(v.top, v.numRows()+1-v.height()), 0)
	if v.left > 0 {
		widest := 0
		for i := v.top; i < min(v.top+v.height(), v.numRows()); i++ {
			r := v.rowAt(i)
			widest = max(widest, walk(v.view.Lines[r.line].Text, r.start, r.end, func(cluster) bool { return true }))
		}
		v.left = max(min(v.left, widest-v.textWidth()+1), 0)
	}
	v.left = max(v.left, 0)
}

func (v *viewer) say(f string, args ...any) { v.message, v.isErr = fmt.Sprintf(f, args...), false }
func (v *viewer) fail(f string, args ...any) {
	v.message, v.isErr = fmt.Sprintf(f, args...), true
}
