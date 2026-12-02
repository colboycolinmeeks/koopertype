package ui

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v2"

	"koopertype/internal/format"
	"koopertype/internal/textfile"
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

// ------------------------------------------------------------- drawing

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
	for _, hint := range []string{"`g` Line  ", "`o` Open  ", "`/` Find  ", "`c` Copy  "} {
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

// ----------------------------------------------------------- selection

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

// ----------------------------------------------------------------- input

func (v *viewer) key(ev *tcell.EventKey) {
	v.message = ""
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
		v.a.push(&help{a: v.a})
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
	case '?', 'h':
		v.a.push(&help{a: v.a})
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

// -------------------------------------------------------------- searching

func (v *viewer) askSearch() {
	v.a.ask("Find:", v.query, func(s string) {
		if s == "" {
			v.query, v.match = "", nil
			return
		}
		v.setQuery(s)
		// Start from what is on screen.
		v.caret = pos{v.rowAt(v.top).line, v.rowAt(v.top).start}
		v.mark = markNone
		v.find(true)
	})
}

func (v *viewer) setQuery(s string) {
	expr := regexp.QuoteMeta(s)
	if !strings.ContainsFunc(s, unicode.IsUpper) {
		expr = "(?i)" + expr
	}
	v.query = s
	// Compilation can only fail for invalid UTF-8, which can't be typed.
	v.match, _ = regexp.Compile(expr)
}

// find selects the next or previous match, going round at the end.
func (v *viewer) find(forward bool) {
	if v.match == nil {
		v.askSearch()
		return
	}
	lines := v.view.Lines
	at := v.caret
	from, to, selected := v.selection()
	switch {
	case selected && forward:
		at = to
	case selected:
		at = from
	}
	at.line = min(at.line, len(lines)-1)
	at.off = min(at.off, len(lines[at.line].Text))
	for i := range len(lines) + 1 {
		n := (at.line + i) % len(lines)
		if !forward {
			n = (at.line - i + 2*len(lines)) % len(lines)
		}
		s := lines[n].Text
		var m []int
		switch {
		case forward && i == 0:
			if m = v.match.FindStringIndex(s[at.off:]); m != nil {
				m = []int{m[0] + at.off, m[1] + at.off}
			}
		case forward:
			m = v.match.FindStringIndex(s)
		default:
			for _, x := range v.match.FindAllStringIndex(s, -1) {
				if i > 0 || x[1] <= at.off {
					m = x
				}
			}
		}
		if m == nil {
			continue
		}
		v.anchor, v.caret, v.mark = pos{n, m[0]}, pos{n, m[1]}, markShift
		if i := v.rowOf(v.anchor); i < v.top || i >= v.top+v.height() {
			v.top = i - v.height()/3
		}
		v.clamp()
		v.reveal(v.caret)
		v.reveal(v.anchor)
		wrapped := forward && n < at.line || !forward && n > at.line || i == len(lines)
		if wrapped {
			v.say("Search went round the end of the file")
		}
		return
	}
	v.fail("Not found: %s", v.query)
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
