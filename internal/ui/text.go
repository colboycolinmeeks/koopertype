// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

const tabWidth = 4

// cluster is one user-visible character of a line.
type cluster struct {
	off, n int    // bytes in the line
	col, w int    // screen columns, counted from where the walk began
	text   string // what to draw, "" for a tab (draw w blanks)
}

func (c cluster) end() int { return c.off + c.n }

// walk calls fn for each character in s[from:to] until fn returns false, and
// returns the column reached.
func walk(s string, from, to int, fn func(cluster) bool) int {
	col := 0
	for i := from; i < to; {
		c := cluster{off: i, n: 1, col: col, w: 1}
		b := s[i]
		if b < utf8.RuneSelf && (i+1 >= to || s[i+1] < utf8.RuneSelf) {
			switch {
			case b == '\t':
				c.w = tabWidth - col%tabWidth
			case b < ' ' || b == 0x7f:
				c.text = "·"
			default:
				c.text = s[i : i+1]
			}
		} else {
			t, _, w, _ := uniseg.FirstGraphemeClusterInString(s[i:to], -1)
			c.n, c.w, c.text = len(t), w, t
			r, _ := utf8.DecodeRuneInString(t)
			switch {
			case t == "\t":
				c.w, c.text = tabWidth-col%tabWidth, ""
			case unicode.IsControl(r), r == utf8.RuneError, w <= 0, unicode.Is(unicode.Bidi_Control, r):
				// Never pass control characters on to the terminal.
				c.text, c.w = "·", 1
			}
		}
		if !fn(c) {
			return col
		}
		col += c.w
		i = c.end()
	}
	return col
}

// width is the number of columns s occupies.
func width(s string) int { return walk(s, 0, len(s), func(cluster) bool { return true }) }

// fit shortens s to w columns, marking the cut with an ellipsis.
func fit(s string, w int) string {
	if width(s) <= w {
		return s
	}
	end := 0
	walk(s, 0, len(s), func(c cluster) bool {
		if c.col+c.w > w-1 {
			return false
		}
		end = c.end()
		return true
	})
	if w < 1 {
		return ""
	}
	return s[:end] + "…"
}

// fitLeft is fit, but keeps the end of s.
func fitLeft(s string, w int) string {
	total := width(s)
	if total <= w {
		return s
	}
	if w < 1 {
		return ""
	}
	start := len(s)
	walk(s, 0, len(s), func(c cluster) bool {
		if total-c.col <= w-1 {
			start = c.off
			return false
		}
		return true
	})
	return "…" + s[start:]
}

// nextOff and prevOff step over one character of s.
func nextOff(s string, off int) int {
	end := len(s)
	walk(s, off, len(s), func(c cluster) bool {
		end = c.end()
		return false
	})
	return end
}

func prevOff(s string, off int) int {
	// Characters can't be found backwards reliably, so restart a little
	// earlier at a rune boundary.
	from := max(0, off-64)
	for from > 0 && !utf8.RuneStart(s[from]) {
		from--
	}
	prev := from
	walk(s, from, off, func(c cluster) bool {
		prev = c.off
		return true
	})
	return prev
}

func isWord(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// wordAt returns the word around off, or the single character there.
func wordAt(s string, off int) (start, end int) {
	start, end, inWord, done := off, off, false, false
	wordStart := 0
	walk(s, 0, len(s), func(c cluster) bool {
		w := isWord(s[c.off:c.end()])
		if w && !inWord {
			wordStart = c.off
		}
		inWord = w
		if done {
			if w {
				end = c.end()
			}
			return w
		}
		if off >= c.off && off < c.end() {
			start, end, done = c.off, c.end(), true
			if w {
				start = wordStart
			}
			return w
		}
		return true
	})
	return start, end
}
