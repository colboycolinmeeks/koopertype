// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/format"
)

// Colours come from the fixed part of the 256-colour palette, which terminal
// colour schemes don't remap. They match KooperEdit: white on blue.
const (
	black     = tcell.ColorValid + 16
	blue      = tcell.ColorValid + 21
	green     = tcell.ColorValid + 28
	cyan      = tcell.ColorValid + 30
	maroon    = tcell.ColorValid + 88
	lightCyan = tcell.ColorValid + 123
	yellow    = tcell.ColorValid + 227
	white     = tcell.ColorValid + 231
	silver    = tcell.ColorValid + 250

	// KooperEdit doesn't colour syntax, so these are extra: pale enough to
	// read easily on its blue.
	mint     = tcell.ColorValid + 120
	lavender = tcell.ColorValid + 183
	orange   = tcell.ColorValid + 215
	pink     = tcell.ColorValid + 218
)

// The cursor is an RGB colour as in KooperEdit: it isn't a palette slot, so
// colour schemes don't affect it.
var cursorWhite = tcell.NewRGBColor(0xFF, 0xFF, 0xFF)

func st(fg, bg tcell.Color) tcell.Style {
	return tcell.StyleDefault.Foreground(fg).Background(bg)
}

// The styles in use, set by useColour or useMono. The names in the comments
// are KooperEdit's theme elements.
var (
	styleText     tcell.Style // text, box, eof
	styleLineNum  tcell.Style // linenumber
	styleLineCur  tcell.Style // the current line's number
	styleSelected tcell.Style // block, menusel
	styleInput    tcell.Style // input
	styleBar      tcell.Style // status, menubar
	styleBarHot   tcell.Style // menuhot
	styleError    tcell.Style // error
	styleTitle    tcell.Style // boxtitle, helpkey
	styleMatch    tcell.Style // other search matches
	styleDim      tcell.Style
	kindStyles    [format.NumKinds]tcell.Style
)

func init() { useColour() }

// useColour selects the KooperEdit look: white on blue.
func useColour() {
	styleText = st(white, blue)
	styleLineNum = st(lightCyan, blue)
	styleLineCur = st(white, blue).Bold(true)
	styleSelected = st(white, green).Bold(true)
	styleInput = st(white, green).Bold(true)
	styleBar = st(black, cyan)
	styleBarHot = st(maroon, cyan)
	styleError = st(white, maroon).Bold(true)
	styleTitle = st(yellow, blue).Bold(true)
	styleMatch = st(black, cyan)
	styleDim = st(silver, blue)
	kindStyles = [format.NumKinds]tcell.Style{
		format.Text:       styleText,
		format.Keyword:    st(yellow, blue).Bold(true),
		format.Type:       st(lightCyan, blue),
		format.Function:   st(lavender, blue),
		format.Key:        st(lightCyan, blue),
		format.String:     st(mint, blue),
		format.Escape:     st(orange, blue),
		format.Number:     st(pink, blue),
		format.Literal:    st(orange, blue).Bold(true),
		format.Comment:    st(silver, blue).Italic(true),
		format.Operator:   st(yellow, blue),
		format.Punct:      st(white, blue),
		format.Error:      st(white, maroon),
		format.Heading1:   st(yellow, blue).Bold(true),
		format.Heading2:   st(lightCyan, blue).Bold(true),
		format.Heading3:   st(mint, blue).Bold(true),
		format.Bold:       st(white, blue).Bold(true),
		format.Italic:     st(white, blue).Italic(true),
		format.BoldItalic: st(white, blue).Bold(true).Italic(true),
		format.Strike:     st(silver, blue).StrikeThrough(true),
		format.Code:       st(orange, blue),
		format.Link:       st(lightCyan, blue).Underline(true),
		format.Dim:        st(silver, blue),
		format.Bullet:     st(yellow, blue).Bold(true),
		format.Quote:      st(mint, blue),
		format.Rule:       st(silver, blue),
	}
}

// useMono selects black and white: white on black, with bold, italic,
// underline, dim and reverse video in place of colours. Everything still
// shows when the terminal has no colours at all (or NO_COLOR is set), since
// it never depends on a colour to be seen.
func useMono() {
	plain := st(white, black)
	inverse := plain.Reverse(true)
	styleText = plain
	styleLineNum = plain.Dim(true)
	styleLineCur = plain.Bold(true)
	styleSelected = inverse.Bold(true)
	styleInput = inverse.Bold(true)
	styleBar = inverse
	styleBarHot = inverse.Bold(true).Underline(true)
	styleError = inverse.Bold(true).Underline(true)
	styleTitle = plain.Bold(true)
	styleMatch = plain.Underline(true).Bold(true)
	styleDim = plain.Dim(true)
	kindStyles = [format.NumKinds]tcell.Style{
		format.Text:       plain,
		format.Keyword:    plain.Bold(true),
		format.Type:       plain,
		format.Function:   plain,
		format.Key:        plain.Bold(true),
		format.String:     plain.Italic(true),
		format.Escape:     plain.Bold(true).Italic(true),
		format.Number:     plain,
		format.Literal:    plain.Bold(true),
		format.Comment:    plain.Dim(true).Italic(true),
		format.Operator:   plain,
		format.Punct:      plain,
		format.Error:      inverse,
		format.Heading1:   plain.Bold(true).Underline(true),
		format.Heading2:   plain.Bold(true),
		format.Heading3:   plain.Bold(true).Italic(true),
		format.Bold:       plain.Bold(true),
		format.Italic:     plain.Italic(true),
		format.BoldItalic: plain.Bold(true).Italic(true),
		format.Strike:     plain.StrikeThrough(true),
		format.Code:       plain.Bold(true),
		format.Link:       plain.Underline(true),
		format.Dim:        plain.Dim(true),
		format.Bullet:     plain.Bold(true),
		format.Quote:      plain.Italic(true),
		format.Rule:       plain.Dim(true),
	}
}
