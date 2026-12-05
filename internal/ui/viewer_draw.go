// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/colboycolinmeeks/koopertype/internal/format"
	"github.com/colboycolinmeeks/koopertype/internal/version"
)

func (v *viewer) draw() {
	v.clamp()
	v.a.fill(0, 0, v.a.w, v.a.h, styleText) // the file list may be underneath
	v.drawHeader()
	for y := range v.height() {
		if v.top+y >= v.numRows() {
			v.a.put(v.gutter(), y+1, fit("<*** End of File ***>", v.textWidth()), styleText)
			break
		}
		v.drawRow(y+1, v.rowAt(v.top+y))
	}
	v.drawFooter()
	if v.mark == markChars || v.mark == markLines {
		if x, y, ok := v.screenPos(v.caret); ok {
			v.a.scr.ShowCursor(x, y)
		}
	}
}

func (v *viewer) drawHeader() {
	name := v.file.Path
	if name == "" {
		name = v.file.Name
	}
	kind := v.fmt.Name
	if v.source && v.fmt != format.Plain {
		kind += " (as is)"
	}
	info := []string{kind, v.file.Encoding}
	if v.file.Binary {
		info[1] = "Binary"
	}
	if v.file.EOL != "" {
		info = append(info, v.file.EOL)
	}
	right := strings.Join(append(info, humanSize(v.file.Size)), "  ")
	if v.a.w < 60 {
		right = kind
	}
	name = fitLeft(name, v.a.w-width(right)-5)
	v.a.bar(0, strings.ReplaceAll(name, "`", "'"), right, styleBar, styleBarHot)
}

func (v *viewer) drawFooter() {
	y := v.a.h - 1
	if v.message != "" {
		style := styleBar
		if v.isErr {
			style = styleError
		}
		v.a.bar(y, fit(strings.ReplaceAll(v.message, "`", "'"), v.a.w-2), "", style, style)
		return
	}
	left := "`F1` Help  `/` Find  `g` Line  `c` Copy  `Tab` Raw  `o` Open  `Esc` Quit"
	switch {
	case v.mark == markChars || v.mark == markLines:
		left = "`MARK`  arrows extend  `c`/`Enter` copy  `v` cancel"
	case v.pending:
		left = "Formatting…"
	case v.source:
		left = strings.Replace(left, "Raw", "Formatted", 1)
	case v.greet:
		left = "KooperType " + version.Version + "  `F1` Help & what's new  `/` Find  `Esc` Quit"
	case v.fmt == format.Plain:
		left = strings.Replace(left, "  `Tab` Raw", "", 1)
	}
	last := min(v.top+v.height(), v.numRows())
	pct := 100
	if last < v.numRows() {
		pct = last * 100 / v.numRows()
	}
	n, total := v.rowAt(v.top).line+1, len(v.view.Lines)
	if v.view.SourceNumbers {
		n, total = v.view.SourceAt(n-1), len(v.file.Lines)
	}
	right := fmt.Sprintf("Line %d of %d  %d%%", n, total, pct)
	if v.left > 0 {
		right = fmt.Sprintf("Col %d  ", v.left+1) + right
	}
	if v.a.fromList() {
		left = strings.Replace(left, "`Esc` Quit", "`Esc` Back", 1)
	}
	// Drop hints, least useful first, until the rest fit.
	for _, hint := range []string{"`g` Line  ", "`o` Open  ", "`/` Find  ", "`c` Copy  ", " & what's new"} {
		if width(strings.ReplaceAll(left, "`", ""))+width(right)+4 > v.a.w {
			left = strings.Replace(left, hint, "", 1)
		}
	}
	v.a.bar(y, left, right, styleBar, styleBarHot)
}

// lineNumber is the number shown next to a line, or 0 for none.
func (v *viewer) lineNumber(line int) int {
	if !v.view.SourceNumbers {
		return line + 1
	}
	n := v.view.Lines[line].Src
	if line > 0 && v.view.Lines[line-1].Src == n {
		return 0
	}
	return n
}

func (v *viewer) drawRow(y int, r row) {
	g := v.gutter()
	if g > 0 {
		s := ""
		if n := v.lineNumber(r.line); n > 0 && r.start == 0 {
			s = strconv.Itoa(n)
		}
		style := styleLineNum
		if (v.mark == markChars || v.mark == markLines) && r.line == v.caret.line {
			style = styleLineCur
		}
		v.a.put(0, y, fmt.Sprintf("%*s ", g-1, s), style)
	}
	line := &v.view.Lines[r.line]
	from, to, selected := v.selection()
	var matches [][]int
	if v.match != nil && len(line.Text) < 1<<16 {
		matches = v.match.FindAllStringIndex(line.Text, -1)
	}
	si, spanEnd := 0, 0
	if len(line.Spans) > 0 {
		spanEnd = line.Spans[0].Len
	}
	walk(line.Text, r.start, r.end, func(c cluster) bool {
		x := c.col - v.left
		if x >= v.a.w-g {
			return false
		}
		for si < len(line.Spans) && c.off >= spanEnd {
			if si++; si < len(line.Spans) {
				spanEnd += line.Spans[si].Len
			}
		}
		if x+c.w <= 0 {
			return true
		}
		kind := format.Text
		if si < len(line.Spans) {
			kind = line.Spans[si].Kind
		}
		style := kindStyles[kind]
		for len(matches) > 0 && matches[0][1] <= c.off {
			matches = matches[1:]
		}
		if len(matches) > 0 && c.off >= matches[0][0] {
			style = styleMatch
		}
		if p := (pos{r.line, c.off}); selected && !p.before(from) && p.before(to) {
			style = styleSelected
		}
		if x < 0 || x+c.w > v.a.w-g { // cut in half by the edge
			for i := max(x, 0); i < min(x+c.w, v.a.w-g); i++ {
				v.a.scr.SetContent(g+i, y, ' ', nil, style)
			}
			return true
		}
		v.a.cell(g+x, y, c, style)
		return true
	})
	// Show that the line end is part of the selection too.
	if p := (pos{r.line, r.end}); selected && r.end == len(line.Text) && !p.before(from) && p.before(to) {
		x := walk(line.Text, r.start, r.end, func(cluster) bool { return true }) - v.left
		if x >= 0 && x < v.a.w-g {
			v.a.scr.SetContent(g+x, y, ' ', nil, styleSelected)
		}
	}
}

// screenPos is where p is drawn.
func (v *viewer) screenPos(p pos) (x, y int, ok bool) {
	i := v.rowOf(p)
	r := v.rowAt(i)
	col := walk(v.view.Lines[r.line].Text, r.start, min(p.off, r.end), func(cluster) bool { return true })
	x, y = v.gutter()+col-v.left, i-v.top+1
	return x, y, x >= v.gutter() && x < v.a.w && y >= 1 && y <= v.height()
}

// posAt is the place in the view at column x, row y of the screen.
func (v *viewer) posAt(x, y int) pos {
	i := v.top + max(min(y-1, v.height()-1), 0)
	if i >= v.numRows() {
		last := len(v.view.Lines) - 1
		return pos{last, len(v.view.Lines[last].Text)}
	}
	return v.posInRow(i, x-v.gutter()+v.left)
}

func (v *viewer) posInRow(i, col int) pos {
	r := v.rowAt(i)
	s := v.view.Lines[r.line].Text
	p := pos{r.line, r.end}
	walk(s, r.start, r.end, func(c cluster) bool {
		if col < c.col+c.w {
			p.off = c.off
			return false
		}
		return true
	})
	// The end of a wrapped row is the start of the next one.
	if p.off == r.end && r.end < len(s) && r.end > r.start {
		p.off = prevOff(s, r.end)
	}
	return p
}
