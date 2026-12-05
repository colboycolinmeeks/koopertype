// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/version"
)

// The file list is the opening screen of `kt`: it shows the version and
// where to find what's new.
func TestFileListShowsVersion(t *testing.T) {
	x := start(t, "")
	x.a.Browse(browseDir(t))
	x.a.draw()
	x.wantOnScreen("KooperType " + version.String())
	x.wantOnScreen("F1 help & what's new")
}

// A file named on the command line is the opening screen: the version is in
// the footer until the first key.
func TestViewerGreets(t *testing.T) {
	x := view(t, "a.txt", "hello\n")
	x.wantOnScreen("KooperType " + version.Version)
	x.wantOnScreen("F1 Help & what's new")
	x.wantOnScreen("Line 1 of 1")
	x.keys(tcell.KeyDown)
	if x.row(23) == "" || strings.Contains(x.screen(), "KooperType "+version.Version) {
		t.Errorf("greeting still shown after a key:\n%s", x.screen())
	}
}

func TestHelpWhatsNewAndAbout(t *testing.T) {
	x := view(t, "a.txt", "hello\n")
	x.keys(tcell.KeyF1)
	x.wantOnScreen("KooperType help")
	x.wantOnScreen("KooperType " + version.String())

	x.keys("N")
	x.wantOnScreen("What's new in KooperType " + version.Version)
	x.wantOnScreen("Version " + version.Version + " — " + version.ReleaseName())
	x.keys(tcell.KeyEnd, tcell.KeyPgUp, tcell.KeyHome) // scrolling keeps it open
	x.wantOnScreen("What's new in KooperType")

	x.keys(tcell.KeyEscape) // back to the help
	x.wantOnScreen("KooperType help")
	x.keys("a")
	x.wantOnScreen("About KooperType")
	x.wantOnScreen("Platform:")
	x.keys(tcell.KeyEscape, tcell.KeyEscape)
	if len(x.a.layers) != 1 || x.a.quit {
		t.Fatalf("expected only the viewer, have %d layers", len(x.a.layers))
	}
}

// Every release note fits the What's new window on an 80-column terminal.
func TestWhatsNewFits(t *testing.T) {
	for _, l := range version.WhatsNew() {
		if n := width(l); n > 76 {
			t.Errorf("%d columns: %q", n, l)
		}
	}
}

// Black and white never relies on a colour: the selection and the bars are
// in reverse video, so they still show when the terminal has no colours.
func TestBlackAndWhite(t *testing.T) {
	t.Setenv("NO_COLOR", "") // start in colour whatever the developer's shell says
	x := view(t, "a.md", "# Title\nsome text\n")
	t.Cleanup(useColour)
	x.keys("m")
	x.wantOnScreen("Black and white on")
	if !x.a.mono {
		t.Fatal("m did not switch to black and white")
	}
	cell := func(cx, cy int) tcell.Style {
		_, st, _ := x.scr.Get(cx, cy)
		return st
	}
	reverse := func(s tcell.Style) bool { _, _, a := s.Decompose(); return a&tcell.AttrReverse != 0 }
	if !reverse(cell(10, 0)) {
		t.Errorf("header bar isn't inverse in black and white")
	}
	if _, bg, _ := cell(10, 5).Decompose(); bg != black {
		t.Errorf("text background %v, want black", bg)
	}
	x.keys("a") // select everything
	if !reverse(cell(4, 1)) {
		t.Errorf("selection isn't in reverse video")
	}
	x.keys(tcell.KeyF1, tcell.KeyEnd)
	x.wantOnScreen("black and white / colour")
	x.keys(tcell.KeyEscape, "m")
	x.wantOnScreen("Black and white off")
	if _, bg, _ := cell(10, 5).Decompose(); bg != blue {
		t.Errorf("colour theme not restored: background %v", bg)
	}
}

// With no colours to use, kt starts in black and white by itself.
func TestNoColourStartsMono(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Cleanup(useColour)
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatal(err)
	}
	defer scr.Fini()
	if a := New(scr, nil); !a.mono {
		t.Error("not black and white on a screen without colours")
	}
}
