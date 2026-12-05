// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package format turns text files into styled lines ready for display.
//
// To support another kind of file, add a Format to the list in this file. Its
// ID and aliases become command line switches (-json, -js, ...) and its
// extensions are picked up automatically.
package format

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

// Kind says what a piece of text is; the UI decides how that looks.
type Kind uint8

const (
	Text Kind = iota
	Keyword
	Type
	Function
	Key // object keys, properties, attributes
	String
	Escape
	Number
	Literal // true, false, null
	Comment
	Operator
	Punct
	Error
	Heading1
	Heading2
	Heading3
	Bold
	Italic
	BoldItalic
	Strike
	Code
	Link
	Dim
	Bullet
	Quote
	Rule
	NumKinds
)

// Span gives the kind of the next Len bytes of a line.
type Span struct {
	Len  int
	Kind Kind
}

// Line is one line of a view. Text not covered by Spans has kind Text.
type Line struct {
	Text  string
	Spans []Span
	Src   int // line number in the source file, 0 if it has none
}

// add appends text of the given kind to the line.
func (l *Line) add(text string, k Kind) {
	if text == "" {
		return
	}
	l.Text += text
	if n := len(l.Spans); n > 0 && l.Spans[n-1].Kind == k {
		l.Spans[n-1].Len += len(text)
		return
	}
	l.Spans = append(l.Spans, Span{len(text), k})
}

// View is a rendered file.
type View struct {
	Lines []Line
	// SourceNumbers means line numbers shown are those of the source file
	// (Line.Src) rather than positions in this view.
	SourceNumbers bool
	// Note is a remark for the user, such as why formatting failed.
	Note string
}

// Format describes one kind of file.
type Format struct {
	ID      string   // switch name: "json" is forced with -json
	Name    string   // display name
	Aliases []string // further switch names
	Exts    []string // file extensions, without the dot
	// Reflow is set when the output depends on the window width.
	Reflow bool
	render func(f *textfile.File, width int) *View
}

// Formats is the registry of known formats. Plain text comes first.
var Formats = []*Format{
	{ID: "txt", Name: "Text", Aliases: []string{"text", "plain"}, Exts: []string{"txt", "text", "log"}, render: renderPlain},
	{ID: "md", Name: "Markdown", Aliases: []string{"markdown"}, Exts: []string{"md", "markdown", "mdown", "mkd"}, Reflow: true, render: renderMarkdown},
	{ID: "json", Name: "JSON", Exts: []string{"json", "jsonc", "jsonl", "ndjson", "geojson", "webmanifest"}, render: renderJSON},
	{ID: "js", Name: "JavaScript", Aliases: []string{"javascript"}, Exts: []string{"js", "mjs", "cjs", "jsx"}, render: code("javascript")},
	{ID: "ts", Name: "TypeScript", Aliases: []string{"typescript"}, Exts: []string{"ts", "mts", "cts", "tsx"}, render: code("typescript")},
}

// Plain is the format used for anything not recognised.
var Plain = Formats[0]

// ByID finds a format by its switch name.
func ByID(id string) *Format {
	id = strings.ToLower(id)
	for _, f := range Formats {
		if f.ID == id {
			return f
		}
		for _, a := range f.Aliases {
			if a == id {
				return f
			}
		}
	}
	return nil
}

// ForName picks the format for a file name from its extension.
func ForName(name string) *Format {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if ext != "" {
		for _, f := range Formats {
			for _, e := range f.Exts {
				if e == ext {
					return f
				}
			}
		}
	}
	return Plain
}

// Render formats a file for a window of the given width.
func (f *Format) Render(file *textfile.File, width int) (v *View) {
	// The parsers get fed arbitrary files; a bug in one must not stop the
	// user from reading the text.
	defer func() {
		if r := recover(); r != nil {
			v = PlainView(file)
			v.Note = fmt.Sprintf("Cannot format as %s: %v", f.Name, r)
		}
	}()
	if f != Plain && file.Binary {
		v = PlainView(file)
		v.Note = "Binary file, shown unformatted"
		return v
	}
	return f.render(file, width)
}

// PlainView is the file exactly as it is.
func PlainView(file *textfile.File) *View {
	v := &View{Lines: make([]Line, len(file.Lines))}
	for i, s := range file.Lines {
		v.Lines[i] = Line{Text: s, Src: i + 1}
	}
	return v
}

func renderPlain(file *textfile.File, _ int) *View { return PlainView(file) }

// FindSource returns the index of the line showing source line n, or the
// closest one before it.
func (v *View) FindSource(n int) int {
	best, bestSrc := 0, -1
	for i, l := range v.Lines {
		if l.Src == n {
			return i
		}
		if l.Src != 0 && l.Src < n && l.Src > bestSrc {
			best, bestSrc = i, l.Src
		}
	}
	return best
}

// SourceAt returns the source line shown at or just before line i.
func (v *View) SourceAt(i int) int {
	for i = min(i, len(v.Lines)-1); i >= 0; i-- {
		if v.Lines[i].Src > 0 {
			return v.Lines[i].Src
		}
	}
	return 1
}

// offsets are the byte positions at which each line of a text starts.
type offsets []int

func lineOffsets(text string) offsets {
	o := offsets{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			o = append(o, i+1)
		}
	}
	return o
}

// line returns the 1-based number of the line holding byte position pos.
func (o offsets) line(pos int) int {
	return sort.Search(len(o), func(i int) bool { return o[i] > pos })
}

// paint splits text into lines, given spans that run over the whole of it.
func paint(text string, spans []Span) []Line {
	parts := textfile.SplitLines(text)
	lines := make([]Line, len(parts))
	si, left := 0, 0
	if len(spans) > 0 {
		left = spans[0].Len
	}
	advance := func(n int, emit func(Span)) {
		for n > 0 && si < len(spans) {
			k := min(n, left)
			if k > 0 && emit != nil {
				emit(Span{k, spans[si].Kind})
			}
			n -= k
			left -= k
			if left == 0 {
				if si++; si < len(spans) {
					left = spans[si].Len
				}
			}
		}
	}
	for i, s := range parts {
		l := &lines[i]
		l.Text, l.Src = s, i+1
		advance(len(s), func(sp Span) { l.Spans = append(l.Spans, sp) })
		advance(1, nil) // the newline
	}
	return lines
}
