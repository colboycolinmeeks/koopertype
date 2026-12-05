// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/format"
	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

// tester drives an App on a simulated screen.
type tester struct {
	*testing.T
	a      *App
	scr    tcell.SimulationScreen
	copied string
	now    time.Time
}

func start(t *testing.T, force string) *tester {
	t.Helper()
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(scr.Fini)
	scr.SetSize(80, 24)
	x := &tester{T: t, scr: scr, a: New(scr, format.ByID(force)), now: time.Now()}
	x.a.copyTo = func(s string) bool { x.copied = s; return true }
	return x
}

func view(t *testing.T, name, text string) *tester {
	t.Helper()
	x := start(t, "")
	x.show(name, text)
	return x
}

func (x *tester) show(name, text string) {
	f := textfile.Parse([]byte(text))
	f.Name = name
	x.a.Show(f, 0)
	x.a.draw()
}

func (x *tester) keys(keys ...any) {
	for _, k := range keys {
		switch k := k.(type) {
		case string:
			for _, r := range k {
				x.a.handle(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
			}
		case tcell.Key:
			x.a.handle(tcell.NewEventKey(k, 0, tcell.ModNone))
		}
	}
	x.a.draw()
}

func (x *tester) shift(keys ...tcell.Key) {
	for _, k := range keys {
		x.a.handle(tcell.NewEventKey(k, 0, tcell.ModShift))
	}
	x.a.draw()
}

func (x *tester) mouse(mx, my int, b tcell.ButtonMask) {
	x.a.handle(tcell.NewEventMouse(mx, my, b, tcell.ModNone))
	x.a.draw()
}

func (x *tester) row(y int) string {
	cells, w, _ := x.scr.GetContents()
	var sb strings.Builder
	for _, c := range cells[y*w : (y+1)*w] {
		sb.WriteString(string(c.Runes))
	}
	return strings.TrimRight(sb.String(), " ")
}

func (x *tester) screen() string {
	var s []string
	for y := range 24 {
		s = append(s, x.row(y))
	}
	return strings.Join(s, "\n")
}

func (x *tester) wantRow(y int, want string) {
	x.Helper()
	if got := x.row(y); got != want {
		x.Errorf("row %d is %q, want %q", y, got, want)
	}
}

func (x *tester) wantOnScreen(want string) {
	x.Helper()
	if !strings.Contains(x.screen(), want) {
		x.Errorf("%q is not on screen:\n%s", want, x.screen())
	}
}

func (x *tester) wantCopied(want string) {
	x.Helper()
	if x.copied != want {
		x.Errorf("copied %q, want %q", x.copied, want)
	}
}

func numbered(n int) string {
	var sb strings.Builder
	for i := range n {
		fmt.Fprintf(&sb, "line number %d\n", i+1)
	}
	return sb.String()
}

func TestViewText(t *testing.T) {
	x := view(t, "a.txt", "hello\n\tworld\n")
	x.wantRow(1, "  1 hello")
	x.wantRow(2, "  2     world")
	x.wantRow(3, "    <*** End of File ***>")
	x.wantOnScreen("Line 1 of 2")
}

func TestEscQuits(t *testing.T) {
	x := view(t, "a.txt", "hello")
	x.keys("v", tcell.KeyRight, tcell.KeyEscape) // even while marking
	if !x.a.quit {
		t.Error("Esc did not quit the viewer")
	}
	x = start(t, "")
	x.a.Browse(t.TempDir())
	x.keys(tcell.KeyEscape)
	if !x.a.quit {
		t.Error("Esc did not quit the file list")
	}
}

func TestEscClosesDialogs(t *testing.T) {
	for _, open := range []any{"/", "g", "?", "o", tcell.KeyF1} {
		x := view(t, "a.txt", "hello")
		x.keys(open)
		if len(x.a.layers) != 2 {
			t.Errorf("%v opened nothing", open)
		}
		x.keys(tcell.KeyEscape)
		if x.a.quit || len(x.a.layers) != 1 {
			t.Errorf("%v: Esc should return to the file", open)
		}
	}
}

func TestScroll(t *testing.T) {
	x := view(t, "a.txt", numbered(100))
	x.keys(tcell.KeyDown)
	x.wantRow(1, "  2 line number 2")
	x.keys(tcell.KeyPgDn)
	x.wantRow(1, " 24 line number 24")
	x.keys(tcell.KeyEnd)
	x.wantRow(21, "100 line number 100")
	x.wantRow(22, "    <*** End of File ***>")
	x.keys(tcell.KeyHome, tcell.KeyUp)
	x.wantRow(1, "  1 line number 1")
	x.mouse(5, 5, tcell.WheelDown)
	x.wantRow(1, "  4 line number 4")
}

func TestSideways(t *testing.T) {
	x := view(t, "a.txt", strings.Repeat("0123456789", 20)+"END")
	x.keys(tcell.KeyRight)
	if !strings.HasPrefix(x.row(1), "  1 8901") {
		t.Errorf("got %q", x.row(1))
	}
	for range 40 {
		x.keys(tcell.KeyRight)
	}
	x.wantOnScreen("END")
}

func TestGotoLine(t *testing.T) {
	x := view(t, "a.txt", numbered(100))
	x.keys("g", "50", tcell.KeyEnter)
	x.wantRow(1, " 50 line number 50")
	x.keys("g", "x", tcell.KeyEnter)
	x.wantOnScreen("Not a line number: x")
	x.keys("g", "9999", tcell.KeyEnter)
	x.wantOnScreen("line number 100")
}

func TestFind(t *testing.T) {
	x := view(t, "a.txt", numbered(100)+"Grande FIN é\n")
	x.keys("/", "number 7", tcell.KeyEnter, "c")
	x.wantCopied("number 7")
	if x.a.viewer.anchor.line != 6 {
		t.Errorf("found on line %d", x.a.viewer.anchor.line+1)
	}
	x.keys("n")
	if x.a.viewer.anchor.line != 69 {
		t.Errorf("next is on line %d", x.a.viewer.anchor.line+1)
	}
	x.wantOnScreen("line number 70")
	x.keys("N")
	if x.a.viewer.anchor.line != 6 {
		t.Errorf("previous is on line %d", x.a.viewer.anchor.line+1)
	}
	x.keys("N")
	x.wantOnScreen("went round")
	x.keys("/", "fin É", tcell.KeyEnter) // a capital makes case matter
	x.wantOnScreen("Not found")
	x.keys("/", "fin é", tcell.KeyEnter, "c")
	x.wantCopied("FIN é")
}

func TestFindTwoOnOneLine(t *testing.T) {
	x := view(t, "a.txt", "ab ab\n")
	x.keys("/", "ab", tcell.KeyEnter)
	for i, want := range []int{0, 3, 0} {
		if got := x.a.viewer.anchor.off; got != want {
			t.Errorf("match %d at %d, want %d", i, got, want)
		}
		x.keys("n")
	}
}

func TestCopyWithMouse(t *testing.T) {
	x := view(t, "a.txt", "first line\n\tsecond\n日本語 text\n")
	x.mouse(10, 1, tcell.Button1)
	x.mouse(9, 2, tcell.Button1)
	x.mouse(9, 2, tcell.ButtonNone)
	x.keys("c")
	x.wantCopied("line\n\ts") // tabs stay tabs
	x.wantOnScreen("Copied 2 lines")

	x.mouse(6, 3, tcell.Button1)
	x.mouse(8, 3, tcell.Button1)
	x.mouse(8, 3, tcell.ButtonNone)
	x.mouse(8, 3, tcell.Button2)
	x.wantCopied("本")
}

func TestDoubleClick(t *testing.T) {
	x := view(t, "a.txt", "one two_2 three\n")
	for range 2 {
		x.mouse(10, 1, tcell.Button1)
		x.mouse(10, 1, tcell.ButtonNone)
	}
	x.keys(tcell.KeyCtrlC)
	x.wantCopied("two_2")
	x.mouse(10, 1, tcell.Button1)
	x.mouse(10, 1, tcell.ButtonNone)
	x.keys("c")
	x.wantCopied("one two_2 three")
}

func TestDragScrolls(t *testing.T) {
	x := view(t, "a.txt", numbered(100))
	x.mouse(4, 1, tcell.Button1)
	for range 10 {
		x.mouse(4, 23, tcell.Button1)
	}
	if x.a.viewer.top != 10 {
		t.Errorf("top is %d", x.a.viewer.top)
	}
}

func TestCopyWithKeyboard(t *testing.T) {
	x := view(t, "a.txt", "abc\ndef\nghi\n")
	x.keys("c")
	x.wantOnScreen("Nothing selected")
	x.shift(tcell.KeyRight, tcell.KeyRight, tcell.KeyDown)
	x.keys("c")
	x.wantCopied("abc\nde")
	x.keys("a", "c")
	x.wantCopied("abc\ndef\nghi")

	x = view(t, "a.txt", "abc\ndef\nghi\n")
	x.keys("v", tcell.KeyDown, tcell.KeyEnd, tcell.KeyEnter)
	x.wantCopied("abc\ndef")

	x = view(t, "a.txt", "abc\ndef\nghi\n")
	x.keys("V", tcell.KeyDown, "c")
	x.wantCopied("abc\ndef\n")
}

func TestCopyFallsBackToTerminal(t *testing.T) {
	x := view(t, "a.txt", "abc\n")
	x.a.copyTo = func(string) bool { return false }
	x.keys("a", "c")
	if got := string(x.scr.GetClipboardData()); got != "abc" {
		t.Errorf("terminal clipboard has %q", got)
	}
}

func TestWrap(t *testing.T) {
	x := view(t, "a.txt", strings.Repeat("word ", 40)+"\nnext\n")
	x.keys("w")
	x.wantOnScreen("  2 next")
	for _, r := range x.a.viewer.rows {
		if r.end-r.start > 76 {
			t.Errorf("row %v is too wide", r)
		}
	}
	x.keys("a", "c")
	x.wantCopied(strings.Repeat("word ", 40) + "\nnext")
	x.keys("w")
	x.wantRow(2, "  2 next")
}

func TestWrapCoversEverything(t *testing.T) {
	x := view(t, "a.txt", strings.Repeat("日本\tx ", 60)+"\n\n"+strings.Repeat("y", 500)+"\n")
	x.keys("w")
	line, off := 0, 0
	for _, r := range x.a.viewer.rows {
		if r.line != line {
			if off != len(x.a.viewer.view.Lines[line].Text) {
				t.Fatalf("line %d ends at %d", line, off)
			}
			line, off = r.line, 0
		}
		if r.start != off {
			t.Fatalf("row %v should start at %d", r, off)
		}
		off = r.end
	}
}

func TestFormatsAndToggle(t *testing.T) {
	x := view(t, "a.json", `{"a":1}`)
	x.wantRow(2, `  2   "a": 1`)
	x.keys(tcell.KeyTab)
	x.wantRow(1, `  1 {"a":1}`)
	x.keys(tcell.KeyTab)
	x.wantRow(2, `  2   "a": 1`)

	x = view(t, "a.md", "# Hi\n\nthere\n")
	x.wantRow(1, "  1 Hi")
	x.wantRow(4, "  3 there")
}

func TestForcedFormat(t *testing.T) {
	x := start(t, "json")
	x.show("data.txt", "[1]")
	x.wantRow(2, "  2   1")
}

func TestToggleKeepsPlace(t *testing.T) {
	x := view(t, "a.md", strings.Repeat("- item\n", 50)+"\n# Here\n"+strings.Repeat("\ntext\n", 50))
	x.keys("g", "52", tcell.KeyEnter)
	x.wantRow(1, " 52 Here")
	x.keys(tcell.KeyTab)
	x.wantRow(1, " 52 # Here")
	x.keys(tcell.KeyTab)
	x.wantRow(1, " 52 Here")
}

func TestLineNumbersOff(t *testing.T) {
	x := view(t, "a.txt", "hello")
	x.keys("l")
	x.wantRow(1, "hello")
}

func TestControlCharactersAreHarmless(t *testing.T) {
	x := view(t, "a.txt", "a\x1b[31mb\u009bc‮d\n")
	x.wantRow(1, "  1 a·[31mb·c·d")
}

func TestResize(t *testing.T) {
	x := view(t, "a.md", strings.Repeat("word ", 60))
	n := len(x.a.viewer.view.Lines)
	for _, size := range [][2]int{{40, 10}, {1, 1}, {5, 3}, {120, 40}} {
		x.scr.SetSize(size[0], size[1])
		x.a.handle(tcell.NewEventResize(size[0], size[1]))
		x.a.draw()
		for _, k := range []any{"?", "o", "/", "g"} { // dialogs must cope too
			x.keys(k, tcell.KeyEscape)
		}
	}
	if got := len(x.a.viewer.view.Lines); got >= n {
		t.Errorf("not reflowed: %d lines, was %d", got, n)
	}
}

func TestLateRenderIsIgnored(t *testing.T) {
	x := view(t, "a.json", `[1]`)
	old := x.a.viewer
	x.show("b.txt", "second file")
	x.a.handle(tcell.NewEventInterrupt(rendered{old, old.gen, &format.View{Lines: []format.Line{{Text: "stale"}}}}))
	x.a.draw()
	x.wantRow(1, "  1 second file")
}

func TestLateColoursKeepSelection(t *testing.T) {
	x := view(t, "a.js", "let a\nlet b\n")
	v := x.a.viewer
	x.keys("v", tcell.KeyDown)
	lines := []format.Line{{Text: "let a", Src: 1}, {Text: "let b", Src: 2}}
	x.a.handle(tcell.NewEventInterrupt(rendered{v, v.gen, &format.View{Lines: lines}}))
	x.keys("c")
	x.wantCopied("let a\n")
	x.keys("a")
	x.a.handle(tcell.NewEventInterrupt(rendered{v, v.gen, &format.View{Lines: lines[:1]}}))
	if v.mark != markNone {
		t.Error("selection kept although the text changed")
	}
}

func browseDir(t *testing.T) string {
	dir := t.TempDir()
	for _, d := range []string{"zoo", "Alpha"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range map[string]string{
		"b.txt": "file b", "a.json": "[1]", ".secret": "x", "zoo/in.txt": "inside",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func names(b *browser) string {
	var s []string
	for _, e := range b.list {
		s = append(s, e.name)
	}
	return strings.Join(s, " ")
}

func TestBrowser(t *testing.T) {
	x := start(t, "")
	x.a.Browse(browseDir(t))
	x.a.draw()
	b := x.a.layers[0].(*browser)
	if got := names(b); got != ".. Alpha zoo a.json b.txt" {
		t.Errorf("list is %q", got)
	}
	x.keys(".")
	if got := names(b); got != ".. Alpha zoo .secret a.json b.txt" {
		t.Errorf("with hidden files: %q", got)
	}
	x.keys(".", tcell.KeyHome, tcell.KeyDown, tcell.KeyDown, tcell.KeyEnter)
	if got := names(b); got != ".. in.txt" {
		t.Errorf("in zoo: %q", got)
	}
	x.keys(tcell.KeyBackspace2)
	if b.list[b.sel].name != "zoo" {
		t.Errorf("going up should select zoo, not %s", b.list[b.sel].name)
	}
	x.keys("txt")
	if got := names(b); got != "b.txt" {
		t.Errorf("filtered: %q", got)
	}
	x.keys(tcell.KeyEnter)
	x.wantRow(1, "  1 file b")

	// Nothing of the list shows around a short file.
	if s := x.screen(); strings.Contains(s, "Select File") || strings.Contains(s, "║") {
		t.Errorf("list shows through:\n%s", s)
	}
	x.wantOnScreen("Esc Back")
}

// A file picked from the list goes back to the list.
func TestEscReturnsToList(t *testing.T) {
	for _, back := range []any{tcell.KeyEscape, "o", tcell.KeyBackspace2} {
		x := start(t, "")
		x.a.Browse(browseDir(t))
		b := x.a.layers[0].(*browser)
		for _, pick := range []string{"b.txt", "a.json"} {
			for b.filter != "" {
				x.keys(tcell.KeyBackspace2)
			}
			x.keys(pick[:2], tcell.KeyEnter)
			if x.a.viewer == nil || x.a.viewer.file.Name != pick {
				t.Fatalf("%v: %s was not opened", back, pick)
			}
			x.keys(back)
			if x.a.quit || len(x.a.layers) != 1 || x.a.viewer != nil {
				t.Fatalf("%v: not back in the list", back)
			}
			x.wantOnScreen("Select File")
			if b.list[b.sel].name != pick || b.filter != pick[:2] {
				t.Errorf("%v: selected %s, filter %q", back, b.list[b.sel].name, b.filter)
			}
		}
		x.scr.SetSize(60, 20) // no viewer to resize
		x.a.handle(tcell.NewEventResize(60, 20))
		x.keys(tcell.KeyEscape)
		if !x.a.quit {
			t.Errorf("%v: Esc in the list should quit", back)
		}
	}
}

// In a file picked from the list, Esc still closes dialogs first.
func TestEscInDialogOverListedFile(t *testing.T) {
	x := start(t, "")
	x.a.Browse(browseDir(t))
	x.keys("b", tcell.KeyEnter, "/", tcell.KeyEscape)
	if x.a.viewer == nil {
		t.Fatal("Esc in the dialog closed the file too")
	}
	x.keys("q")
	if !x.a.quit {
		t.Error("q should quit outright")
	}
}

// A file named on the command line closes the program, even after opening
// another one from it.
func TestEscQuitsNamedFile(t *testing.T) {
	dir := browseDir(t)
	x := start(t, "")
	f, err := textfile.Load(filepath.Join(dir, "b.txt"))
	if err != nil {
		t.Fatal(err)
	}
	x.a.Show(f, 0)
	x.a.draw()
	x.wantOnScreen("Esc Quit")

	// o lists the folder with the same file selected, and Esc comes back.
	x.keys("o")
	b := x.a.layers[1].(*browser)
	if b.list[b.sel].name != "b.txt" {
		t.Errorf("selected %s", b.list[b.sel].name)
	}
	x.keys(tcell.KeyEscape)
	if x.a.quit {
		t.Fatal("Esc in the list should return to the file")
	}
	x.keys("o", tcell.KeyUp, tcell.KeyEnter)
	x.wantRow(2, "  2   1")
	x.keys(tcell.KeyEscape)
	if !x.a.quit {
		t.Error("Esc should quit")
	}
}

func TestBrowserMouse(t *testing.T) {
	x := start(t, "")
	x.a.Browse(browseDir(t))
	x.a.draw()
	for y := range 24 {
		if strings.Contains(x.row(y), "b.txt") {
			for range 2 {
				x.mouse(10, y, tcell.Button1)
				x.mouse(10, y, tcell.ButtonNone)
			}
			break
		}
	}
	x.wantRow(1, "  1 file b")
}

func TestBrowserUnreadable(t *testing.T) {
	x := start(t, "")
	dir := browseDir(t)
	x.a.Browse(dir)
	b := x.a.layers[0].(*browser)
	b.load(filepath.Join(dir, "gone"), "")
	if b.err == "" || b.dir == "" || !strings.HasPrefix(names(b), "..") {
		t.Errorf("err %q, dir %q, list %q", b.err, b.dir, names(b))
	}
	x.a.draw()
	x.wantOnScreen("gone")
}

func TestTextHelpers(t *testing.T) {
	s := "aé日👩‍👩‍👧\tz"
	var offs []int
	for o := 0; o < len(s); o = nextOff(s, o) {
		offs = append(offs, o)
	}
	for i := len(offs) - 1; i > 0; i-- {
		if got := prevOff(s, offs[i]); got != offs[i-1] {
			t.Errorf("before %d is %d, want %d", offs[i], got, offs[i-1])
		}
	}
	for _, tt := range [][2]string{{fit("hello", 5), "hello"}, {fit("hello", 4), "hel…"}, {fit("日本語", 4), "日…"},
		{fitLeft("hello", 3), "…lo"}, {fit("x", 0), ""}, {fitLeft("x", -1), ""}} {
		if tt[0] != tt[1] {
			t.Errorf("got %q, want %q", tt[0], tt[1])
		}
	}
}
