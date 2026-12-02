package ui

import (
	"github.com/gdamore/tcell/v2"

	"koopertype/internal/format"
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

// The names in the comments are KooperEdit's theme elements.
var (
	styleText     = st(white, blue)              // text, box, eof
	styleLineNum  = st(lightCyan, blue)          // linenumber
	styleLineCur  = st(white, blue).Bold(true)   // the current line's number
	styleSelected = st(white, green).Bold(true)  // block, menusel
	styleInput    = st(white, green).Bold(true)  // input
	styleBar      = st(black, cyan)              // status, menubar
	styleBarHot   = st(maroon, cyan)             // menuhot
	styleError    = st(white, maroon).Bold(true) // error
	styleTitle    = st(yellow, blue).Bold(true)  // boxtitle, helpkey
	styleMatch    = st(black, cyan)              // other search matches
	styleDim      = st(silver, blue)
)

var kindStyles = [format.NumKinds]tcell.Style{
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
