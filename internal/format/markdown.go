// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package format

import (
	"fmt"
	"strings"

	"github.com/rivo/uniseg"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

// maxMarkdownWidth keeps paragraphs readable on very wide terminals.
const maxMarkdownWidth = 100

func renderMarkdown(f *textfile.File, width int) *View {
	body, front := splitFrontMatter(f.Text)
	m := &mdRenderer{
		src:    []byte(body),
		lines:  lineOffsets(body),
		offset: strings.Count(f.Text[:len(f.Text)-len(body)], "\n"),
		width:  min(max(width, 20), maxMarkdownWidth),
	}
	for i, s := range front {
		l := Line{Src: i + 1}
		l.add(s, Dim)
		m.out = append(m.out, l)
	}
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	root := md.Parser().Parse(text.NewReader(m.src))
	if len(front) > 0 && root.HasChildren() {
		m.out = append(m.out, Line{})
	}
	m.blocks(root, &prefix{}, false)
	if len(m.out) == 0 {
		return PlainView(f)
	}
	return &View{Lines: m.out, SourceNumbers: true}
}

// splitFrontMatter separates a leading "---" metadata block from the text.
func splitFrontMatter(s string) (body string, front []string) {
	if !strings.HasPrefix(s, "---\n") {
		return s, nil
	}
	pos := 4
	for pos < len(s) {
		line, _, _ := strings.Cut(s[pos:], "\n")
		next := min(pos+len(line)+1, len(s))
		if line == "---" || line == "..." {
			return s[next:], textfile.SplitLines(s[:next])
		}
		if strings.TrimSpace(line) == "" {
			break // a rule followed by a paragraph, not metadata
		}
		pos = next
	}
	return s, nil
}

// piece is a run of inline text.
type piece struct {
	text string
	kind Kind
	src  int
	br   bool // forced line break (text is empty)
}

// prefix is what goes in front of the lines of a block: list markers, quote
// bars and indentation. The first line may differ from the rest.
type prefix struct {
	first, rest []piece
	used        bool
}

func (p *prefix) take() []piece {
	if p.used {
		return p.rest
	}
	p.used = true
	return p.first
}

// nest returns a prefix for a block inside p.
func (p *prefix) nest(first, rest piece) *prefix {
	return &prefix{
		first: append(append([]piece(nil), p.take()...), first),
		rest:  append(append([]piece(nil), p.rest...), rest),
	}
}

func (p *prefix) width() int { return piecesWidth(p.rest) }

type mdRenderer struct {
	src    []byte
	lines  offsets
	offset int // source lines before src (front matter)
	width  int
	out    []Line
}

func (m *mdRenderer) lineAt(pos int) int {
	if pos < 0 {
		return 0
	}
	return m.lines.line(pos) + m.offset
}

func (m *mdRenderer) emit(p *prefix, pieces []piece, src int) {
	l := Line{Src: src}
	for _, x := range p.take() {
		l.add(x.text, x.kind)
	}
	for _, x := range pieces {
		l.add(x.text, x.kind)
	}
	m.out = append(m.out, l)
}

func (m *mdRenderer) blank(p *prefix) {
	l := Line{}
	for _, x := range p.take() {
		l.add(x.text, x.kind)
	}
	trimmed := strings.TrimRight(l.Text, " ")
	for cut := len(l.Text) - len(trimmed); cut > 0; {
		last := &l.Spans[len(l.Spans)-1]
		n := min(cut, last.Len)
		if last.Len -= n; last.Len == 0 {
			l.Spans = l.Spans[:len(l.Spans)-1]
		}
		cut -= n
	}
	l.Text = trimmed
	m.out = append(m.out, l)
}

func (m *mdRenderer) blocks(parent ast.Node, p *prefix, tight bool) {
	first := true
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		if n.Kind() == ast.KindLinkReferenceDefinition {
			continue
		}
		if !first && !tight {
			m.blank(p)
		}
		first = false
		m.block(n, p)
	}
}

func (m *mdRenderer) block(n ast.Node, p *prefix) {
	src := m.lineAt(n.Pos())
	switch n := n.(type) {
	case *ast.Heading:
		m.heading(n, p, src)
	case *ast.ThematicBreak:
		m.emit(p, []piece{{text: strings.Repeat("─", max(m.width-p.width(), 3)), kind: Rule}}, src)
	case *ast.FencedCodeBlock:
		m.codeBlock(n, p, string(n.Language(m.src)), src)
	case *ast.CodeBlock:
		m.codeBlock(n, p, "", src)
	case *ast.HTMLBlock:
		for i := range n.Lines().Len() {
			s := n.Lines().At(i)
			m.emit(p, []piece{{text: strings.TrimRight(string(s.Value(m.src)), "\n"), kind: Dim}}, m.lineAt(s.Start))
		}
		if n.HasClosure() {
			s := n.ClosureLine
			m.emit(p, []piece{{text: strings.TrimRight(string(s.Value(m.src)), "\n"), kind: Dim}}, m.lineAt(s.Start))
		}
	case *ast.Blockquote:
		bar := piece{text: "┃ ", kind: Quote}
		m.blocks(n, p.nest(bar, bar), false)
	case *ast.List:
		m.list(n, p)
	case *east.Table:
		m.table(n, p)
	default:
		if n.Type() == ast.TypeBlock && n.HasChildren() && n.FirstChild().Type() == ast.TypeBlock {
			m.blocks(n, p, false)
			return
		}
		m.flow(m.inline(n, Text, nil), p, src)
	}
}

func (m *mdRenderer) heading(n *ast.Heading, p *prefix, src int) {
	kind := Heading3
	switch n.Level {
	case 1:
		kind = Heading1
	case 2:
		kind = Heading2
	}
	pieces := m.inline(n, kind, nil)
	if n.Level > 2 {
		pieces = append([]piece{{text: strings.Repeat("#", n.Level) + " ", kind: Dim, src: src}}, pieces...)
	}
	start := len(m.out)
	m.flow(pieces, p, src)
	if n.Level > 2 {
		return
	}
	w := 1
	for _, l := range m.out[start:] {
		w = max(w, uniseg.StringWidth(l.Text)-p.width())
	}
	m.emit(p, []piece{{text: strings.Repeat([]string{"═", "─"}[n.Level-1], w), kind: kind}}, 0)
}

func (m *mdRenderer) codeBlock(n ast.Node, p *prefix, lang string, src int) {
	var sb strings.Builder
	segs := n.Lines()
	var nums []int
	for i := range segs.Len() {
		s := segs.At(i)
		sb.Write(s.Value(m.src))
		nums = append(nums, m.lineAt(s.Start))
	}
	if segs.Len() == 0 {
		m.emit(p, []piece{{text: "│ ", kind: Dim}}, src)
		return
	}
	code := strings.TrimSuffix(sb.String(), "\n")
	var spans []Span
	if lang != "" && len(code) < maxCode {
		spans = codeSpans(lang, code)
	}
	if spans == nil {
		spans = []Span{{len(code), Code}}
	}
	for i, l := range strings.Split(code, "\n") {
		num := src
		if i < len(nums) {
			num = nums[i]
		}
		pieces := []piece{{text: "│ ", kind: Dim}}
		pos, left := 0, len(l)
		for left > 0 && len(spans) > 0 {
			k := min(left, spans[0].Len)
			pieces = append(pieces, piece{text: l[pos : pos+k], kind: spans[0].Kind})
			pos, left = pos+k, left-k
			spans = eat(spans, k)
		}
		spans = eat(spans, 1) // the newline
		m.emit(p, pieces, num)
	}
}

// eat drops n bytes from the front of spans.
func eat(spans []Span, n int) []Span {
	for n > 0 && len(spans) > 0 {
		k := min(n, spans[0].Len)
		n -= k
		if k == spans[0].Len {
			spans = spans[1:]
		} else {
			spans = append([]Span{{spans[0].Len - k, spans[0].Kind}}, spans[1:]...)
		}
	}
	return spans
}

func (m *mdRenderer) list(n *ast.List, p *prefix) {
	num := n.Start
	last := fmt.Sprintf("%d. ", n.Start+n.ChildCount()-1)
	bullets := []string{"• ", "◦ ", "▪ "}
	depth := 0
	for a := n.Parent(); a != nil; a = a.Parent() {
		if a.Kind() == ast.KindList {
			depth++
		}
	}
	first := true
	for it := n.FirstChild(); it != nil; it = it.NextSibling() {
		if !first && !n.IsTight {
			m.blank(p)
		}
		first = false
		marker := bullets[depth%len(bullets)]
		w := 2
		if n.IsOrdered() {
			w = len(last)
			marker = fmt.Sprintf("%*s", w, fmt.Sprintf("%d%c ", num, n.Marker))
			num++
		}
		child := p.nest(piece{text: marker, kind: Bullet}, piece{text: strings.Repeat(" ", w)})
		start := len(m.out)
		m.blocks(it, child, n.IsTight)
		if len(m.out) == start {
			m.emit(child, nil, m.lineAt(it.Pos()))
		}
	}
}

// inline collects the text inside n.
func (m *mdRenderer) inline(n ast.Node, kind Kind, out []piece) []piece {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Text:
			v := c.Segment.Value(m.src)
			if !c.IsRaw() {
				v = util.UnescapePunctuations(util.ResolveEntityNames(util.ResolveNumericReferences(v)))
			}
			line := m.lineAt(c.Segment.Start)
			out = append(out, piece{text: string(v), kind: kind, src: line})
			if c.HardLineBreak() {
				out = append(out, piece{br: true})
			} else if c.SoftLineBreak() {
				out = append(out, piece{text: " ", kind: kind, src: line})
			}
		case *ast.String:
			out = append(out, piece{text: string(c.Value), kind: kind})
		case *ast.CodeSpan:
			for t := c.FirstChild(); t != nil; t = t.NextSibling() {
				if t, ok := t.(*ast.Text); ok {
					s := strings.ReplaceAll(string(t.Segment.Value(m.src)), "\n", " ")
					out = append(out, piece{text: s, kind: Code, src: m.lineAt(t.Segment.Start)})
				}
			}
		case *ast.Emphasis:
			k := Italic
			if c.Level > 1 {
				k = Bold
			}
			switch {
			case kind == Text:
			case kind == Italic && k == Bold, kind == Bold && k == Italic, kind == BoldItalic:
				k = BoldItalic
			case kind != k:
				k = kind // headings, links and so on keep their look
			}
			out = m.inline(c, k, out)
		case *east.Strikethrough:
			out = m.inline(c, Strike, out)
		case *ast.Link:
			start := len(out)
			out = m.inline(c, Link, out)
			out = appendURL(out, start, string(c.Destination))
		case *ast.Image:
			start := len(out)
			out = append(out, piece{text: "[image: ", kind: Dim})
			out = m.inline(c, Link, out)
			out = append(out, piece{text: "]", kind: Dim})
			out = appendURL(out, start, string(c.Destination))
		case *ast.AutoLink:
			out = append(out, piece{text: string(c.URL(m.src)), kind: Link})
		case *ast.RawHTML:
			for i := range c.Segments.Len() {
				s := c.Segments.At(i)
				v := string(s.Value(m.src))
				if strings.HasPrefix(v, "<br") {
					out = append(out, piece{br: true})
				} else {
					out = append(out, piece{text: v, kind: Dim, src: m.lineAt(s.Start)})
				}
			}
		case *east.TaskCheckBox:
			s := "☐ "
			if c.IsChecked {
				s = "☑ "
			}
			out = append(out, piece{text: s, kind: Bullet})
		default:
			out = m.inline(c, kind, out)
		}
	}
	return out
}

// appendURL shows where a link goes, unless its text already says so.
func appendURL(out []piece, start int, url string) []piece {
	var label strings.Builder
	for _, x := range out[start:] {
		label.WriteString(x.text)
	}
	if url == "" || url == label.String() || url == "mailto:"+label.String() || strings.HasPrefix(url, "#") {
		return out
	}
	return append(out, piece{text: " (" + url + ")", kind: Dim})
}

// flow word-wraps pieces and emits them with the prefix p.
func (m *mdRenderer) flow(pieces []piece, p *prefix, src int) {
	for _, l := range wrapPieces(pieces, max(m.width-p.width(), 10)) {
		n := 0
		for _, x := range l {
			if x.src > 0 {
				n = x.src
				break
			}
		}
		if n == 0 {
			n, src = src, 0
		}
		m.emit(p, l, n)
	}
}

func piecesWidth(ps []piece) int {
	w := 0
	for _, x := range ps {
		w += uniseg.StringWidth(x.text)
	}
	return w
}

// wrapPieces breaks pieces into lines at spaces. Words that are too long for a
// line on their own are cut.
func wrapPieces(pieces []piece, width int) [][]piece {
	var lines [][]piece
	var line, word []piece
	var space piece
	lineW, wordW := 0, 0

	endLine := func() {
		lines = append(lines, line)
		line, lineW, space = nil, 0, piece{}
	}
	endWord := func() {
		if len(word) == 0 {
			return
		}
		if len(line) > 0 && space.text != "" {
			if lineW+1+wordW > width {
				endLine()
			} else {
				line = append(line, space)
				lineW++
			}
		}
		for _, x := range word {
			w := uniseg.StringWidth(x.text)
			for lineW+w > width {
				head, rest := cutWidth(x.text, width-lineW)
				if head == "" && len(line) == 0 { // not even one character fits
					break
				}
				if head != "" {
					line = append(line, piece{text: head, kind: x.kind, src: x.src})
				}
				endLine()
				x.text = rest
				w = uniseg.StringWidth(rest)
			}
			if x.text != "" {
				line = append(line, x)
				lineW += w
			}
		}
		word, wordW, space = nil, 0, piece{}
	}
	for _, x := range pieces {
		if x.br {
			endWord()
			endLine()
			continue
		}
		s := x.text
		for s != "" {
			i := strings.IndexAny(s, " \t\n")
			if i != 0 {
				if i < 0 {
					i = len(s)
				}
				word = append(word, piece{text: s[:i], kind: x.kind, src: x.src})
				wordW += uniseg.StringWidth(s[:i])
				s = s[i:]
				continue
			}
			endWord()
			space = piece{text: " ", kind: x.kind}
			if x.kind != Code && x.kind != Link && x.kind != Strike {
				space.kind = Text
			}
			s = s[1:]
		}
	}
	endWord()
	if len(line) > 0 || len(lines) == 0 {
		endLine()
	}
	return lines
}

// cutWidth splits s so that the first part is at most width columns wide.
func cutWidth(s string, width int) (head, rest string) {
	used, pos, state := 0, 0, -1
	for t := s; t != ""; {
		c, after, w, st := uniseg.FirstGraphemeClusterInString(t, state)
		if used+w > width {
			break
		}
		used, pos, t, state = used+w, pos+len(c), after, st
	}
	return s[:pos], s[pos:]
}

func (m *mdRenderer) table(n *east.Table, p *prefix) {
	type row struct {
		cells [][]piece
		src   int
		head  bool
	}
	var rows []row
	cols := len(n.Alignments)
	for r := n.FirstChild(); r != nil; r = r.NextSibling() {
		_, head := r.(*east.TableHeader)
		cells := make([][]piece, 0, cols)
		kind, src := Text, 0
		if head {
			kind = Bold
		}
		for c := r.FirstChild(); c != nil; c = c.NextSibling() {
			ps := m.inline(c, kind, nil)
			for _, x := range ps {
				if src == 0 {
					src = x.src
				}
			}
			cells = append(cells, ps)
		}
		for len(cells) < cols {
			cells = append(cells, nil)
		}
		rows = append(rows, row{cells[:cols], src, head})
	}
	if cols == 0 {
		return
	}
	widths := make([]int, cols)
	for _, r := range rows {
		for i, c := range r.cells {
			for _, l := range wrapPieces(c, 1<<20) {
				widths[i] = max(widths[i], piecesWidth(l), 1)
			}
		}
	}
	shrink(widths, m.width-p.width()-3*cols-1)

	rule := func(l, mid, r string, src int) {
		parts := make([]string, cols)
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2)
		}
		m.emit(p, []piece{{text: l + strings.Join(parts, mid) + r, kind: Rule}}, src)
	}
	rule("┌", "┬", "┐", 0)
	for _, r := range rows {
		cells := make([][][]piece, cols)
		height := 1
		for i, c := range r.cells {
			cells[i] = wrapPieces(c, widths[i])
			height = max(height, len(cells[i]))
		}
		for y := range height {
			line := []piece{{text: "│", kind: Rule}}
			for i := range cols {
				var c []piece
				if y < len(cells[i]) {
					c = cells[i][y]
				}
				pad := max(widths[i]-piecesWidth(c), 0)
				left := 0
				switch n.Alignments[i] {
				case east.AlignRight:
					left = pad
				case east.AlignCenter:
					left = pad / 2
				}
				line = append(line, piece{text: strings.Repeat(" ", left+1)})
				line = append(line, c...)
				line = append(line, piece{text: strings.Repeat(" ", pad-left+1)}, piece{text: "│", kind: Rule})
			}
			src := 0
			if y == 0 {
				src = r.src
			}
			m.emit(p, line, src)
		}
		if r.head {
			src := 0
			if r.src > 0 {
				src = r.src + 1
			}
			rule("├", "┼", "┤", src)
		}
	}
	rule("└", "┴", "┘", 0)
}

// shrink reduces the widest columns until the total fits, if it can.
func shrink(widths []int, total int) {
	for {
		sum, widest := 0, 0
		for i, w := range widths {
			sum += w
			if w > widths[widest] {
				widest = i
			}
		}
		if sum <= total || widths[widest] <= 4 {
			return
		}
		widths[widest]--
	}
}
