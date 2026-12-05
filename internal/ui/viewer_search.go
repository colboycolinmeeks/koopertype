// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"regexp"
	"strings"
	"unicode"
)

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
