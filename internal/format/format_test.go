// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package format

import (
	"strings"
	"testing"

	"github.com/rivo/uniseg"

	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

func render(id, text string, width int) *View {
	return ByID(id).Render(textfile.Parse([]byte(text)), width)
}

func textOf(v *View) string {
	var s []string
	for _, l := range v.Lines {
		s = append(s, l.Text)
	}
	return strings.Join(s, "\n")
}

// kindOf is the kind of the first occurrence of sub in the view.
func kindOf(t *testing.T, v *View, sub string) Kind {
	t.Helper()
	for _, l := range v.Lines {
		i := strings.Index(l.Text, sub)
		if i < 0 {
			continue
		}
		for _, s := range l.Spans {
			if i < s.Len {
				return s.Kind
			}
			i -= s.Len
		}
		return Text
	}
	t.Fatalf("%q not in view:\n%s", sub, textOf(v))
	return Text
}

// checkSpans makes sure no line has spans running past its end.
func checkSpans(t *testing.T, v *View) {
	t.Helper()
	for i, l := range v.Lines {
		n := 0
		for _, s := range l.Spans {
			n += s.Len
		}
		if n > len(l.Text) {
			t.Errorf("line %d: spans cover %d of %d bytes: %q", i, n, len(l.Text), l.Text)
		}
	}
}

func TestForName(t *testing.T) {
	for name, want := range map[string]string{
		"a.md": "md", "A.JSON": "json", "x.mjs": "js", "x.tsx": "ts", "x.txt": "txt",
		"Makefile": "txt", "x.unknown": "txt", "x.": "txt", ".json": "json",
	} {
		if got := ForName(name).ID; got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
}

func TestSwitchesAreUnique(t *testing.T) {
	seen := map[string]bool{"h": true, "help": true, "v": true, "version": true}
	for _, f := range Formats {
		for _, n := range append([]string{f.ID}, f.Aliases...) {
			if seen[n] {
				t.Errorf("-%s is used twice", n)
			}
			seen[n] = true
		}
	}
}

func TestJSON(t *testing.T) {
	v := render("json", "{\"b\":1.50,\n \"a\":[true,\"x y\"],\"n\":12345678901234567890}", 80)
	want := `{
  "b": 1.50,
  "a": [
    true,
    "x y"
  ],
  "n": 12345678901234567890
}`
	if got := textOf(v); got != want {
		t.Errorf("got:\n%s", got)
	}
	var src []int
	for _, l := range v.Lines {
		src = append(src, l.Src)
	}
	for i, n := range []int{1, 1, 2, 2, 2, 2, 2, 2} {
		if src[i] != n {
			t.Errorf("source lines %v", src)
			break
		}
	}
	for sub, k := range map[string]Kind{`"b"`: Key, "1.50": Number, "true": Literal, `"x y"`: String, "[": Punct} {
		if got := kindOf(t, v, sub); got != k {
			t.Errorf("%s: kind %d, want %d", sub, got, k)
		}
	}
	checkSpans(t, v)
}

func TestJSONOddities(t *testing.T) {
	tests := []struct{ name, in, out, note string }{
		{"lines", "{\"a\":1}\n{\"a\":2}\n", "{\n  \"a\": 1\n}\n{\n  \"a\": 2\n}", ""},
		{"comments", "{\n  // hi\n  \"a\": 1\n}", "{\n  // hi\n  \"a\": 1\n}", "line 2"},
		{"cut short", "[1,\n2", "[1,\n2", "ends unexpectedly"},
		{"bad second value", "{\"a\":1}\n{oops}", "{\"a\":1}\n{oops}", "line 2"},
		{"empty", "", "", ""},
		{"scalar", " 42 ", "42", ""},
		{"nasty", "\"abc\\", "\"abc\\", "ends unexpectedly"},
	}
	for _, tt := range tests {
		v := render("json", tt.in, 80)
		if got := textOf(v); got != tt.out {
			t.Errorf("%s: got %q", tt.name, got)
		}
		if (tt.note == "") != (v.Note == "") || !strings.Contains(v.Note, tt.note) {
			t.Errorf("%s: note %q", tt.name, v.Note)
		}
		checkSpans(t, v)
	}
}

func TestCode(t *testing.T) {
	js := "// note\nconst x = `a\n${b}`;\n\n\treturn 42\n"
	v := render("js", js, 80)
	if got := textOf(v); got != strings.TrimSuffix(js, "\n") {
		t.Errorf("text changed: %q", got)
	}
	for sub, k := range map[string]Kind{"note": Comment, "const": Keyword, "42": Number} {
		if got := kindOf(t, v, sub); got != k {
			t.Errorf("%s: kind %d, want %d", sub, got, k)
		}
	}
	checkSpans(t, v)

	v = render("ts", "interface A { readonly n: number }", 80)
	if kindOf(t, v, "interface") != Keyword || kindOf(t, v, "number") != Type {
		t.Errorf("TypeScript not coloured: %v", v.Lines[0].Spans)
	}
}

func TestCodeKeepsText(t *testing.T) {
	for _, s := range []string{"", "\n", "\n\n\n", "x", "é = '😀'\n\n", "a\rb", "`unfinished", "/* unfinished", "\x1b[31m"} {
		v := render("ts", s, 80)
		if got, want := textOf(v), strings.Join(textfile.Parse([]byte(s)).Lines, "\n"); got != want {
			t.Errorf("%q became %q", s, got)
		}
		checkSpans(t, v)
	}
}

const sampleMD = `# Title

Some **bold** and *thin* words with ` + "`code`" + ` and [a link](http://x.org) &amp; \*stars\*
on two lines.

- one
- two
  1. deep

> quoted

` + "```js\nconst a = 1\n\nlet b\n```" + `

| A | B |
|---|--:|
| x | 1 |

- [x] done
`

func TestMarkdown(t *testing.T) {
	v := render("md", sampleMD, 80)
	got := textOf(v)
	for _, want := range []string{
		"Title\n═════\n", "a link (http://x.org) & *stars*", "• one\n• two\n  1. deep\n", "┃ quoted",
		"│ const a = 1\n│ \n│ let b", "│ A │ B │\n├───┼───┤\n│ x │ 1 │", "☑ done",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%q not in:\n%s", want, got)
		}
	}
	for sub, k := range map[string]Kind{
		"Title": Heading1, "bold": Bold, "thin": Italic, "code": Code, "a link": Link, "const": Keyword, "let": Keyword,
	} {
		if got := kindOf(t, v, sub); got != k {
			t.Errorf("%s: kind %d, want %d", sub, got, k)
		}
	}
	checkSpans(t, v)

	// Line numbers are those of the source.
	src := strings.Split(sampleMD, "\n")
	for _, l := range v.Lines {
		for _, word := range []string{"Title", "• one", "quoted", "const a", "let b", "done"} {
			if strings.Contains(l.Text, word) {
				key := strings.TrimPrefix(word, "• ")
				if l.Src == 0 || !strings.Contains(src[l.Src-1], key) {
					t.Errorf("%q says it is line %d", l.Text, l.Src)
				}
			}
		}
	}
}

func TestMarkdownFits(t *testing.T) {
	long := sampleMD + "\n" + strings.Repeat("word ", 60) + "\n\n- " + strings.Repeat("x", 200) + "\n\n" +
		"| " + strings.Repeat("col ", 30) + "| " + strings.Repeat("b ", 40) + "|\n|---|---|\n| " + strings.Repeat("y", 90) + " | z |\n"
	for _, w := range []int{20, 31, 60, 100} {
		for _, l := range render("md", long, w).Lines {
			if n := uniseg.StringWidth(l.Text); n > w && !strings.HasPrefix(l.Text, "│ c") {
				t.Errorf("width %d: line is %d wide: %q", w, n, l.Text)
			}
		}
	}
}

func TestMarkdownFrontMatter(t *testing.T) {
	v := render("md", "---\ntitle: x\n---\n# Hi\n", 80)
	if kindOf(t, v, "title: x") != Dim || kindOf(t, v, "Hi") != Heading1 {
		t.Errorf("got:\n%s", textOf(v))
	}
	if n := v.Lines[v.FindSource(4)].Text; n != "Hi" {
		t.Errorf("line 4 is %q", n)
	}
}

func TestMarkdownNeverFails(t *testing.T) {
	for _, s := range []string{"", "\n\n", "```", "- ", "> ", "|a|\n|-|", "#", "---", "---\nx", "<div", "[a]: b", "![", "- - - x", "1. > # `"} {
		v := render("md", s, 40)
		if v.Note != "" || len(v.Lines) == 0 {
			t.Errorf("%q: note %q, %d lines", s, v.Note, len(v.Lines))
		}
		checkSpans(t, v)
	}
}

func TestBinaryStaysPlain(t *testing.T) {
	if v := render("json", "\x00\x01", 80); v.Note == "" {
		t.Error("binary file formatted")
	}
}

func BenchmarkJSON(b *testing.B) {
	f := textfile.Parse([]byte("[" + strings.Repeat(`{"id":1,"name":"x","ok":true},`, 10000) + "0]"))
	for b.Loop() {
		ByID("json").Render(f, 80)
	}
}

func BenchmarkTypeScript(b *testing.B) {
	f := textfile.Parse([]byte(strings.Repeat("export const add = (a: number, b: number) => a + b; // sum\n", 1000)))
	for b.Loop() {
		ByID("ts").Render(f, 80)
	}
}
