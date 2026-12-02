# KooperType (`kt`)

A text file viewer for the terminal, in the spirit of the DOS-era `t.com`, with
the white-on-blue look of KooperEdit. It shows line numbers, formats Markdown
and JSON, colours JavaScript and TypeScript, and copies to the clipboard. It
never changes the files it shows.

```
make                  # builds ./bin/kt
make deploy           # copies it to ~/git/bin
kt                    # pick a file from a list
kt notes.md           # view a file
kt ~/projects         # pick a file from that folder
kt -json data.txt     # treat a file as JSON
kt +120 main.ts       # start at line 120
git diff | kt -       # view standard input
```

**Esc** goes back to where you came from. A file named on the command line
closes the program; a file picked from the list (`kt` or `kt FOLDER`) goes back
to the list, where Esc quits. In a dialog, Esc just closes the dialog. `q` or
F10 in the viewer always quits. **F1** lists the keys.

## File types

| Switch | Extensions | What you see |
|---|---|---|
| `-md`, `-markdown` | md markdown mdown mkd | Headings, lists, tables, quotes, coloured code blocks |
| `-json` | json jsonc jsonl ndjson geojson webmanifest | Re-indented and coloured. Key order and numbers are kept as written |
| `-js`, `-javascript` | js mjs cjs jsx | Coloured as JavaScript; layout unchanged |
| `-ts`, `-typescript` | ts mts cts tsx | Coloured as TypeScript; layout unchanged |
| `-txt`, `-text`, `-plain` | everything else | The text as it is |

- A switch overrides the extension and can come before or after the file name.
  It also applies to files picked from the list.
- **Tab** switches between the formatted view and the file as it is.
- JSON that doesn't parse (comments, mistakes) keeps its own layout and colour,
  and the message at the bottom says which line is at fault.
- In Markdown the line numbers are those of the source file. Formatted JSON is
  numbered as displayed.
- UTF-8, UTF-16 and 8-bit files, and LF, CRLF and CR line ends, all work.
- Files up to 512 MB open; JavaScript and TypeScript colouring stops at 1 MB.

## Keys

| | |
|---|---|
| `↑` `↓` `←` `→` `PgUp` `PgDn` `Home` `End`, wheel | Scroll |
| `g`, `Ctrl-G` | Go to line |
| `/`, `Ctrl-F`, `F7` | Find. Case only matters if you type a capital |
| `n` / `N`, `F3` | Next / previous match |
| drag, double-click, triple-click | Select characters, a word, a line |
| `Shift`+arrows | Select with the keyboard |
| `v` / `V` | Mark characters / whole lines, for terminals that keep `Shift`+arrows |
| `a`, `Ctrl-A` | Select everything |
| `c`, `Ctrl-C`, right-click | Copy the selection |
| `Tab`, `F2` | Formatted view / file as it is |
| `w` / `l` | Wrap long lines / line numbers |
| `o`, `Backspace` | Open another file |
| `r`, `F5` | Reload |
| `Esc` | Back to the file list, or quit if you named a file |
| `q`, `F10` | Quit |

In the file list, type to filter, `←` or `Backspace` goes up, `~` goes home,
`/` goes to the root and `.` shows hidden files.

Copying uses `pbcopy`, `wl-copy`, `xclip`, `xsel` or `clip.exe`. Over SSH, or if
none is there, it asks the terminal (OSC 52).

## Adding a file type

Add an entry to `Formats` in `internal/format/format.go`. Its ID becomes a
switch and its extensions are recognised. For a language Chroma knows that is
all it takes:

```go
{ID: "py", Name: "Python", Aliases: []string{"python"}, Exts: []string{"py"}, render: code("python")},
```

## Layout

```
cmd/kt              command line
internal/textfile   loading, encodings, line ends
internal/format     file types: plain, Markdown, JSON, code
internal/ui         viewer, file list, dialogs, colours
internal/clip       clipboard
```

`make help` lists the build targets; `make check` runs everything CI should.
