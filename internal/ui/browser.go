// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/textfile"
	"github.com/colboycolinmeeks/koopertype/internal/version"
)

type entry struct {
	name string
	dir  bool
	size int64
	mod  time.Time
}

// browser lets the user walk the folders and pick a file.
type browser struct {
	a      *App
	dir    string
	all    []entry
	list   []entry // all, narrowed by filter
	sel    int
	top    int
	filter string
	hidden bool
	err    string
}

func newBrowser(a *App, dir string) *browser {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	b := &browser{a: a}
	b.load(dir, "")
	return b
}

// load shows dir with the named entry selected. If dir can't be read the
// browser stays where it is.
func (b *browser) load(dir, name string) {
	items, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			err = fmt.Errorf("%s: permission denied", dir)
		}
		b.err = err.Error()
		if b.dir != "" {
			return
		}
	}
	b.dir, b.filter = dir, ""
	b.all = b.all[:0]
	if filepath.Dir(dir) != dir {
		b.all = append(b.all, entry{name: "..", dir: true})
	}
	for _, it := range items {
		if !b.hidden && strings.HasPrefix(it.Name(), ".") {
			continue
		}
		e := entry{name: it.Name(), dir: it.IsDir()}
		// Stat rather than Info, so that links to folders count as folders.
		if st, err := os.Stat(filepath.Join(dir, it.Name())); err == nil {
			e.dir, e.size, e.mod = st.IsDir(), st.Size(), st.ModTime()
		}
		b.all = append(b.all, e)
	}
	slices.SortStableFunc(b.all, func(x, y entry) int {
		if x.dir != y.dir {
			if x.dir {
				return -1
			}
			return 1
		}
		if (x.name == "..") != (y.name == "..") {
			if x.name == ".." {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(strings.ToLower(x.name), strings.ToLower(y.name)), cmp.Compare(x.name, y.name))
	})
	b.narrow()
	if len(b.list) > 1 && b.list[0].name == ".." {
		b.sel = 1
	}
	for i, e := range b.list {
		if e.name == name {
			b.sel = i
		}
	}
}

// refresh reads the folder again, keeping the filter and the selection.
func (b *browser) refresh() {
	filter, name := b.filter, ""
	if b.sel < len(b.list) {
		name = b.list[b.sel].name
	}
	b.load(b.dir, name)
	if filter == "" {
		return
	}
	b.filter = filter
	b.narrow()
	for i, e := range b.list {
		if e.name == name {
			b.sel = i
		}
	}
}

func (b *browser) narrow() {
	b.list, b.sel, b.top = b.list[:0], 0, 0
	f := strings.ToLower(b.filter)
	for _, e := range b.all {
		if f == "" || e.name != ".." && strings.Contains(strings.ToLower(e.name), f) {
			b.list = append(b.list, e)
		}
	}
	// Prefer a name that starts with what was typed.
	if f != "" {
		for i, e := range b.list {
			if strings.HasPrefix(strings.ToLower(e.name), f) {
				b.sel = i
				break
			}
		}
	}
}

func (b *browser) parent() { b.load(filepath.Dir(b.dir), filepath.Base(b.dir)) }

func (b *browser) open() {
	if b.sel >= len(b.list) {
		return
	}
	e := b.list[b.sel]
	path := filepath.Join(b.dir, e.name)
	switch {
	case e.name == "..":
		b.parent()
	case e.dir:
		b.load(path, "")
	default:
		f, err := textfile.Load(path)
		if err != nil {
			b.err = err.Error()
			return
		}
		b.a.Show(f, 0)
	}
}

// rect is the frame of the window.
func (b *browser) rect() (x, y, w, h int) {
	w, h = min(b.a.w-2, 100), b.a.h-2
	return (b.a.w - w) / 2, 1, w, h
}

// rows is how many entries fit: the window less its border, the path at the
// top and the hints at the bottom.
func (b *browser) rows() int {
	_, _, _, h := b.rect()
	return max(h-4, 1)
}

func (b *browser) draw() {
	x, y, w, h := b.rect()
	b.a.box(x, y, w, h, "Select File")
	b.a.put(x+2, y+1, fitLeft(b.dir, w-4), styleTitle)
	rows := b.rows()
	b.sel = max(min(b.sel, len(b.list)-1), 0)
	b.top = max(min(b.top, b.sel), b.sel-rows+1, 0)
	for i := range rows {
		n := b.top + i
		if n >= len(b.list) {
			break
		}
		e := b.list[n]
		ry, style := y+2+i, styleText
		if n == b.sel {
			style = styleSelected
			b.a.fill(x+1, ry, w-2, 1, style)
		}
		name, info := e.name, ""
		if e.dir {
			name += string(filepath.Separator)
		}
		if w >= 60 && e.name != ".." {
			size, mod := humanSize(e.size), ""
			if e.dir {
				size = "<DIR>"
			}
			if !e.mod.IsZero() {
				mod = e.mod.Format("2006-01-02 15:04")
			}
			info = fmt.Sprintf("%10s  %16s", size, mod)
		}
		b.a.put(x+2, ry, fit(name, w-5-len(info)), style)
		b.a.put(x+w-2-len(info), ry, info, style)
	}
	if len(b.list) == 0 {
		b.a.put(x+2, y+2, "Nothing matches", styleDim)
	}
	esc := "quit"
	if len(b.a.layers) > 1 {
		esc = "back"
	}
	hints := "`Enter` open  `←` up  `~` home  `/` root  `.` hidden  type to filter  `Esc` " + esc
	if b.filter != "" {
		hints = "`Filter:` " + strings.ReplaceAll(b.filter, "`", "'") + fmt.Sprintf("_   (%d found)", len(b.list))
	}
	hx, hot := x+2, false
	for _, part := range splitTicks(hints) {
		style := styleText
		if hot {
			style = styleTitle
		}
		hx = b.a.put(hx, y+h-2, fit(part, max(x+w-2-hx, 0)), style)
		hot = !hot
	}
	b.drawVersion(x, y+h-1, w)
	if b.err != "" {
		b.a.bar(0, fitLeft(strings.ReplaceAll(b.err, "`", "'"), b.a.w-2), "", styleError, styleError)
	}
}

// drawVersion puts the version and where to find what's new on the bottom
// border of the window, as much of it as fits.
func (b *browser) drawVersion(x, y, w int) {
	for _, s := range []string{
		" KooperType " + version.String() + " · `F1` help & what's new ",
		" KooperType " + version.Version + " · `F1` help & what's new ",
		" KooperType " + version.Version + " ",
	} {
		if n := width(strings.ReplaceAll(s, "`", "")); n <= w-4 {
			vx, hot := x+(w-n)/2, false
			for _, part := range splitTicks(s) {
				style := styleText
				if hot {
					style = styleTitle
				}
				vx = b.a.put(vx, y, part, style)
				hot = !hot
			}
			return
		}
	}
}

func (b *browser) key(ev *tcell.EventKey) {
	b.err = ""
	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		b.a.pop()
	case tcell.KeyEnter:
		b.open()
	case tcell.KeyRight:
		if b.sel < len(b.list) && b.list[b.sel].dir && b.list[b.sel].name != ".." {
			b.open()
		}
	case tcell.KeyLeft:
		b.parent()
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if b.filter == "" {
			b.parent()
			return
		}
		_, n := utf8.DecodeLastRuneInString(b.filter)
		b.filter = b.filter[:len(b.filter)-n]
		b.narrow()
	case tcell.KeyUp:
		b.sel--
	case tcell.KeyDown:
		b.sel++
	case tcell.KeyPgUp:
		b.sel -= b.rows()
	case tcell.KeyPgDn:
		b.sel += b.rows()
	case tcell.KeyHome:
		b.sel = 0
	case tcell.KeyEnd:
		b.sel = len(b.list) - 1
	case tcell.KeyF1:
		b.a.showHelp()
	case tcell.KeyRune:
		b.typed(ev.Rune())
	}
	b.sel = max(min(b.sel, len(b.list)-1), 0)
}

func (b *browser) typed(r rune) {
	if b.filter == "" {
		switch r {
		case '.':
			b.hidden = !b.hidden
			name := ""
			if b.sel < len(b.list) {
				name = b.list[b.sel].name
			}
			b.load(b.dir, name)
			return
		case '~':
			if h, err := os.UserHomeDir(); err == nil {
				b.load(h, "")
			}
			return
		case '/', '\\':
			b.load(filepath.VolumeName(b.dir)+string(filepath.Separator), "")
			return
		}
	}
	b.filter += string(r)
	b.narrow()
}

func (b *browser) mouse(ev *tcell.EventMouse) {
	switch {
	case ev.Buttons()&tcell.WheelUp != 0:
		b.sel = max(b.sel-3, 0)
	case ev.Buttons()&tcell.WheelDown != 0:
		b.sel = min(b.sel+3, max(len(b.list)-1, 0))
	case b.a.pressed(ev, tcell.Button1):
		x, y, w, _ := b.rect()
		mx, my := ev.Position()
		n := b.top + my - y - 2
		if mx <= x || mx >= x+w-1 || my <= y+1 || my > y+1+b.rows() || n >= len(b.list) {
			return
		}
		b.err = ""
		again := n == b.sel && b.a.click.n == 2
		b.sel = n
		if again {
			b.open()
		}
	}
}

func humanSize(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1fK", float64(n)/(1<<10))
	case n < 1<<30:
		return fmt.Sprintf("%.1fM", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%.1fG", float64(n)/(1<<30))
}
