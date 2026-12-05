// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package format

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

// renderJSON pretty-prints JSON, including files with several values in a row
// (JSON Lines). Files that don't parse, such as JSON with comments, are shown
// with their own layout but still in colour.
func renderJSON(f *textfile.File, _ int) *View {
	if strings.TrimSpace(f.Text) == "" {
		return PlainView(f)
	}
	out, err := indentJSON(f.Text)
	if err != nil {
		v := &View{Lines: paint(f.Text, jsonSpans(f.Text))}
		v.Note = "Not strict JSON, layout unchanged: " + err.Error()
		return v
	}
	lines := paint(out, jsonSpans(out))
	mapJSONLines(f.Text, out, lines)
	return &View{Lines: lines}
}

// indentJSON re-indents every value in text. Key order and the spelling of
// numbers and strings are left alone.
func indentJSON(text string) (string, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	var out bytes.Buffer
	for {
		var raw json.RawMessage
		err := dec.Decode(&raw)
		if errors.Is(err, io.EOF) {
			return out.String(), nil
		}
		if err == nil {
			err = json.Indent(&out, raw, "", "  ")
		}
		if err != nil {
			var se *json.SyntaxError
			if errors.As(err, &se) {
				pos := min(max(int(se.Offset)-1, 0), len(text))
				return "", fmt.Errorf("line %d: %v", lineOffsets(text).line(pos), err)
			}
			if errors.Is(err, io.ErrUnexpectedEOF) {
				return "", errors.New("the file ends unexpectedly")
			}
			return "", err
		}
		out.WriteByte('\n')
	}
}

// mapJSONLines records which source line each formatted line came from. The
// two texts differ only in white space, so they can be walked side by side.
func mapJSONLines(src, out string, lines []Line) {
	blank := func(c byte) bool { return c == ' ' || c == '\n' || c == '\t' || c == '\r' }
	line, si, oi := 1, 0, 0
	for i := range lines {
		lines[i].Src = 0
		end := oi + len(lines[i].Text)
		for ; oi < end; oi++ {
			if blank(out[oi]) {
				continue
			}
			for si < len(src) && blank(src[si]) {
				if src[si] == '\n' {
					line++
				}
				si++
			}
			if lines[i].Src == 0 {
				lines[i].Src = line
			}
			si++
		}
		oi = end + 1
	}
}

// jsonSpans colours JSON text. It never fails: comments are recognised and
// anything that makes no sense is marked as an error.
func jsonSpans(s string) []Span {
	var out []Span
	add := func(n int, k Kind) {
		if n <= 0 {
			return
		}
		if l := len(out); l > 0 && out[l-1].Kind == k {
			out[l-1].Len += n
			return
		}
		out = append(out, Span{n, k})
	}
	for i := 0; i < len(s); {
		c := s[i]
		start := i
		switch {
		case c == '"':
			i++
			for i < len(s) && s[i] != '"' && s[i] != '\n' {
				if s[i] == '\\' && i+1 < len(s) && s[i+1] != '\n' {
					i++
				}
				i++
			}
			if i < len(s) && s[i] == '"' {
				i++
			}
			kind := String
			j := i
			for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n') {
				j++
			}
			if j < len(s) && s[j] == ':' {
				kind = Key
			}
			add(i-start, kind)
		case c == '/' && strings.HasPrefix(s[i:], "//"):
			for i < len(s) && s[i] != '\n' {
				i++
			}
			add(i-start, Comment)
		case c == '/' && strings.HasPrefix(s[i:], "/*"):
			if e := strings.Index(s[i+2:], "*/"); e >= 0 {
				i += e + 4
			} else {
				i = len(s)
			}
			add(i-start, Comment)
		case strings.IndexByte("{}[],:", c) >= 0:
			i++
			add(1, Punct)
		case c == '-' || c >= '0' && c <= '9':
			for i < len(s) && strings.IndexByte("+-.0123456789eE", s[i]) >= 0 {
				i++
			}
			add(i-start, Number)
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
			add(1, Text)
		default:
			for i < len(s) && strings.IndexByte("{}[],:\" \t\r\n/", s[i]) < 0 {
				i++
			}
			if i == start {
				i++
			}
			switch s[start:i] {
			case "true", "false", "null":
				add(i-start, Literal)
			default:
				add(i-start, Error)
			}
		}
	}
	return out
}
